package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"cloud.google.com/go/compute/metadata"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/mtraver/environmental-sensor/graph"
	"github.com/mtraver/environmental-sensor/util"
	"github.com/mtraver/environmental-sensor/web/db"
	"github.com/mtraver/envtools"
	"github.com/mtraver/gaelog"
)

const (
	datastoreKind = "measurement"

	// deviceNameTTL is how long device names are cached.
	deviceNameTTL = 10 * time.Minute

	// A comma-separated string of device IDs to ignore. Incoming measurements
	// will be checked for a device ID matching any of the strings specified in
	// this env var.
	ignoredDevicesEnvVar = "IGNORED_DEVICES"

	// A comma-separated string of Pub/Sub "source" attributes to ignore. Incoming
	// Pub/Sub messages will be checked for a "source" attribute matching any of
	// the strings specified in this env var.
	ignoredSourcesEnvVar = "IGNORED_SOURCES"

	// awsRoleARNEnvVar is the name of the env var that should contain the ARN of the
	// AWS role that we'll assume and use to authenticate with AWS IoT to fetch the
	// list of devices.
	awsRoleARNEnvVar = "AWS_ROLE_ARN"

	awsRegionEnvVar = "AWS_REGION"

	// influxDBEnabledEnvVar turns on publishing measurements to InfluxDB.
	influxDBEnabledEnvVar = "INFLUXDB_ENABLED"

	// debugServeClientEnvVar controls whether the client is served from the Go web server
	// along with the backend. This is used for local development.
	debugServeClientEnvVar = "DEBUG_SERVE_CLIENT"

	// debugGraphQLPlaygroundEnvVar controls whether we serve the GraphQL playground.
	debugGraphQLPlaygroundEnvVar = "DEBUG_GQL_PLAYGROUND"
	graphQLPlaygroundURL         = "/debug/graphql"
)

func main() {
	// Get the project ID from the metadata service if possible, and fall back to
	// the env var otherwise. The first check is called "OnGCE" but it will return
	// true when running on Cloud Run as well.
	onGCE := metadata.OnGCE()
	var projectID string
	if onGCE {
		var err error
		projectID, err = metadata.ProjectID()
		if err != nil {
			log.Fatalf("Failed to get project ID from metadata service: %v", err)
		}
		log.Printf("Got project ID from metadata service: %q", projectID)
	} else {
		log.Printf("Not on Google Cloud infra, falling back to env var for project ID")
		projectID = envtools.MustGetenv("GOOGLE_CLOUD_PROJECT")
	}

	roleARN := os.Getenv(awsRoleARNEnvVar)
	if roleARN == "" && onGCE {
		log.Printf("On GCE and $%s is not set. Fetching devices will probably fail.", awsRoleARNEnvVar)
	}

	ignoredDevices := stringListToSet(os.Getenv(ignoredDevicesEnvVar))
	if len(ignoredDevices) > 0 {
		log.Printf("%s is set to %q. Will ignore devices with IDs: %v",
			ignoredDevicesEnvVar, os.Getenv(ignoredDevicesEnvVar), slices.Collect(maps.Keys(ignoredDevices)))
	}

	ignoredSources := stringListToSet(os.Getenv(ignoredSourcesEnvVar))
	if len(ignoredSources) > 0 {
		log.Printf("%s is set to %q. Will ignore messages with \"source\" attribute equal to any of these strings: %v",
			ignoredSourcesEnvVar, os.Getenv(ignoredSourcesEnvVar), slices.Collect(maps.Keys(ignoredSources)))
	}

	// The path to the templates is relative to go.mod, as that's how they are placed in the Docker image.
	templates := template.Must(template.New("index.html").Option("missingkey=error").ParseGlob("web/templates/*"))

	database, err := db.NewDatastoreDB(projectID, datastoreKind)
	if err != nil {
		log.Fatalf("Failed to make datastore DB: %v", err)
	}

	deviceStore, err := db.NewDeviceStore(context.Background(), projectID)
	if err != nil {
		log.Fatalf("Failed to make device store: %v", err)
	}

	namer, err := db.NewCachedNamer(deviceStore, deviceNameTTL)
	if err != nil {
		log.Fatalf("Failed to make device namer: %v", err)
	}

	var influxDB *db.InfluxDB
	if envtools.IsTruthy(influxDBEnabledEnvVar) {
		influxDB = db.NewInfluxDB(envtools.MustGetenv("INFLUXDB_SERVER"), envtools.MustGetenv("INFLUXDB_TOKEN"), envtools.MustGetenv("INFLUXDB_ORG"), envtools.MustGetenv("INFLUXDB_BUCKET"))
	}

	mux := http.NewServeMux()

	if envtools.IsTruthy(debugServeClientEnvVar) {
		log.Printf("Serving client because %s is set", debugServeClientEnvVar)

		// Disable caching so that clients don't try to use an old version
		// which will request old resources that may or may not still exist.
		mux.Handle("/", noCache(http.FileServer(http.Dir("client/build/client/"))))
	} else {
		mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("content-type", "text/plain")
			fmt.Fprintln(w, "OK")
		})
	}

	gqlHandler := graphQLHandler(&graph.Resolver{
		Database:       database,
		Namer:          namer,
		AWSRegion:      envtools.MustGetenv(awsRegionEnvVar),
		AWSRoleARN:     roleARN,
		IgnoredDevices: ignoredDevices,
	})
	mux.Handle("/query", gqlHandler)
	if envtools.IsTruthy(debugGraphQLPlaygroundEnvVar) {
		log.Printf("Serving GraphQL playground at %s because %s is set", graphQLPlaygroundURL, debugGraphQLPlaygroundEnvVar)
		mux.Handle(graphQLPlaygroundURL, playground.Handler("GraphQL playground", "/query"))
	}

	mux.Handle("/debug/uploadz", uploadzHandler{
		DelayedUploadsDur: 48 * time.Hour,
		Database:          database,
		DisplayNamer:      namer,
		Template:          templates,
	})

	mux.Handle("/debug/cachez", cachezHandler{
		Database: database,
		Template: templates,
	})

	mux.Handle("/push-handlers/telemetry", pushHandler{
		PubSubToken:    envtools.MustGetenv("PUBSUB_VERIFICATION_TOKEN"),
		PubSubAudience: envtools.MustGetenv("PUBSUB_AUDIENCE"),
		Database:       database,
		InfluxDB:       influxDB,
		IgnoredDevices: ignoredDevices,
		IgnoredSources: ignoredSources,
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
		log.Printf("Defaulting to port %s", port)
	}

	log.Printf("Listening on port %s", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), gaelog.Wrap(stripTrailingSlash(mux))))
}

func noCache(h http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		h.ServeHTTP(w, r)
	}
}

func stripTrailingSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && strings.HasSuffix(r.URL.Path, "/") {
			r.URL.Path = strings.TrimSuffix(r.URL.Path, "/")
		}
		next.ServeHTTP(w, r)
	})
}

func stringListToSet(s string) map[string]struct{} {
	items := util.FilterInPlace(strings.Split(s, ","), func(v string) bool {
		return v != ""
	})

	return util.SliceToSet(items)
}
