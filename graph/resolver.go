package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

import (
	"cmp"
	"context"

	"github.com/mtraver/environmental-sensor/database"
	"github.com/mtraver/gaelog"
)

// Namer provides device names.
type Namer interface {
	// Name returns the name of the device, or the empty string if it has none.
	Name(ctx context.Context, id string) (string, error)
}

type Resolver struct {
	Database       database.Database
	Namer          Namer
	AWSRegion      string
	AWSRoleARN     string
	IgnoredDevices map[string]struct{}
}

// deviceName returns the name of the device, falling back to its ID. A failure
// to look up the name is only logged because the ID can be shown in its place.
func (r *Resolver) deviceName(ctx context.Context, id string) string {
	name, err := r.Namer.Name(ctx, id)
	if err != nil {
		gaelog.Errorf(ctx, "Failed to get name of device %q: %v", id, err)
	}
	return cmp.Or(name, id)
}
