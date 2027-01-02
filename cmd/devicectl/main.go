// Binary devicectl manages the mapping from device ID to device name.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"uuid"

	"github.com/mtraver/environmental-sensor/web/db"
	"github.com/mtraver/envtools"
)

const gcpProjectEnvVar = "GOOGLE_CLOUD_PROJECT"

const (
	cmdCreate = "create"
	cmdRename = "rename"
	cmdDelete = "delete"
	cmdList   = "list"
)

const usage = `usage:
  devicectl ` + cmdCreate + ` NAME
  devicectl ` + cmdRename + ` ID NAME
  devicectl ` + cmdDelete + ` ID
  devicectl ` + cmdList + `

The env var ` + gcpProjectEnvVar + ` must be set.`

var errUsage = errors.New(usage)

type deviceStore interface {
	Create(ctx context.Context, d db.Device) error
	Rename(ctx context.Context, id, name string) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]db.Device, error)
}

func run(ctx context.Context, store deviceStore, newID func() string, out io.Writer, args []string) error {
	if len(args) == 0 {
		return errUsage
	}

	switch cmd, args := args[0], args[1:]; {
	case cmd == cmdCreate && len(args) == 1:
		name := strings.TrimSpace(args[0])
		if name == "" {
			return errUsage
		}

		d := db.Device{ID: newID(), Name: name}
		if err := store.Create(ctx, d); err != nil {
			return err
		}

		fmt.Fprintln(out, d.ID)
	case cmd == cmdRename && len(args) == 2:
		id := strings.TrimSpace(args[0])
		name := strings.TrimSpace(args[1])
		if id == "" || name == "" {
			return errUsage
		}

		return store.Rename(ctx, id, name)
	case cmd == cmdDelete && len(args) == 1:
		id := strings.TrimSpace(args[0])
		if id == "" {
			return errUsage
		}

		return store.Delete(ctx, id)
	case cmd == cmdList && len(args) == 0:
		devices, err := store.List(ctx)
		if err != nil {
			return err
		}

		for _, d := range devices {
			fmt.Fprintf(out, "%s\t%s\n", d.ID, d.Name)
		}
	default:
		return errUsage
	}

	return nil
}

func main() {
	log.SetFlags(0)
	ctx := context.Background()

	store, err := db.NewDeviceStore(ctx, envtools.MustGetenv(gcpProjectEnvVar))
	if err != nil {
		log.Fatalf("Failed to make device store: %v", err)
	}

	if err := run(ctx, store, func() string { return uuid.New().String() }, os.Stdout, os.Args[1:]); err != nil {
		if errors.Is(err, errUsage) {
			log.Println(err)
			os.Exit(2)
		}

		log.Fatal(err)
	}
}
