package main

import (
	"context"
	"html/template"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/mtraver/gaelog"

	"github.com/mtraver/environmental-sensor/database"
	"github.com/mtraver/environmental-sensor/measurement"
)

type deviceDisplayNamer interface {
	DisplayNames(ctx context.Context, ids []string) (map[string]string, error)
}

// uploadzHandler renders a page displaying data about delayed data uploads from devices.
type uploadzHandler struct {
	// Display delayed uploads up to this duration old.
	DelayedUploadsDur time.Duration
	Database          database.Database
	DisplayNamer      deviceDisplayNamer
	Template          *template.Template
}

func (h uploadzHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	endTime := time.Now().UTC()
	startTime := endTime.Add(-h.DelayedUploadsDur)

	measurements, err := h.Database.DelayedSince(ctx, startTime)
	if err != nil {
		gaelog.Errorf(ctx, "Error fetching data: %v", err)
	}

	total := 0
	for _, m := range measurements {
		total += len(m)
	}

	names, nameErr := h.DisplayNamer.DisplayNames(ctx, slices.Collect(maps.Keys(measurements)))
	if nameErr != nil {
		gaelog.Errorf(ctx, "Error fetching device names: %v", nameErr)
	}

	data := struct {
		DelayedUploadsDur   time.Duration
		DelayedMeasurements map[string][]measurement.StorableMeasurement
		DelayedTotal        int
		DeviceNames         map[string]string
		Error               error
	}{
		DelayedUploadsDur:   h.DelayedUploadsDur,
		DelayedMeasurements: measurements,
		DelayedTotal:        total,
		DeviceNames:         names,
		Error:               err,
	}

	if err := h.Template.ExecuteTemplate(w, "uploadz", data); err != nil {
		gaelog.Errorf(ctx, "Could not execute template: %v", err)
	}
}
