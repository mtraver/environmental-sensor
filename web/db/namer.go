package db

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/maypok86/otter/v2"
)

type namer interface {
	Name(ctx context.Context, id string) (string, error)
}

// CachedNamer caches device names. Devices are edited by another process, so
// entries expire in order to pick up changes.
type CachedNamer struct {
	cache *otter.Cache[string, string]
	load  otter.LoaderFunc[string, string]
}

func NewCachedNamer(source namer, ttl time.Duration) (*CachedNamer, error) {
	cache, err := otter.New(&otter.Options[string, string]{
		MaximumSize:      1_000,
		ExpiryCalculator: otter.ExpiryWriting[string, string](ttl),
	})
	if err != nil {
		return nil, err
	}

	load := func(ctx context.Context, id string) (string, error) {
		name, err := source.Name(ctx, id)
		if errors.Is(err, ErrDeviceNotFound) {
			// Cache the miss so that unnamed devices aren't looked up every time.
			return "", nil
		}

		return name, err
	}

	return &CachedNamer{cache: cache, load: load}, nil
}

// Name returns the name of the device, or the empty string if it has none.
func (n *CachedNamer) Name(ctx context.Context, id string) (string, error) {
	return n.cache.Get(ctx, id, n.load)
}

// DisplayNames returns a name to display for each device ID, falling back to the
// ID itself for devices that have no name or whose name can't be looked up. The
// returned map is complete even if an error is also returned.
func (n *CachedNamer) DisplayNames(ctx context.Context, ids []string) (map[string]string, error) {
	names := make(map[string]string, len(ids))
	var errs []error
	for _, id := range ids {
		name, err := n.Name(ctx, id)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to get name of device %q: %w", id, err))
		}
		names[id] = cmp.Or(name, id)
	}

	return names, errors.Join(errs...)
}
