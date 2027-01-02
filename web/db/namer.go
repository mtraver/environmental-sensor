package db

import (
	"context"
	"errors"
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
