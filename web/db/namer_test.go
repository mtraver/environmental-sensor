package db

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeNamer struct {
	name  string
	err   error
	calls int
}

func (f *fakeNamer) Name(context.Context, string) (string, error) {
	f.calls++
	return f.name, f.err
}

func TestCachedNamer(t *testing.T) {
	numQueries := 2
	errGet := errors.New("get failed")

	cases := []struct {
		name            string
		source          fakeNamer
		wantName        string
		wantErr         error
		wantSourceCalls int
	}{
		{
			name:     "found",
			source:   fakeNamer{name: "kitchen"},
			wantName: "kitchen",
			// Hits are obviously cached, so subsequent calls will use the cache.
			wantSourceCalls: 1,
		},
		{
			name:   "not_found",
			source: fakeNamer{err: ErrDeviceNotFound},
			// Misses are cached, so subsequent calls will use the cache.
			wantSourceCalls: 1,
		},
		{
			name:    "error_not_cached",
			source:  fakeNamer{err: errGet},
			wantErr: errGet,
			// An error does not result in anything being cached, so all calls hit the underlying store.
			wantSourceCalls: numQueries,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n, err := NewCachedNamer(&tc.source, time.Minute)
			if err != nil {
				t.Fatal(err)
			}

			// Get the device's name multiple times to test caching.
			for range numQueries {
				got, err := n.Name(context.Background(), "id1")
				if got != tc.wantName || !errors.Is(err, tc.wantErr) {
					t.Errorf("got (%q, %v), want (%q, %v)", got, err, tc.wantName, tc.wantErr)
				}
			}

			if tc.source.calls != tc.wantSourceCalls {
				t.Errorf("got %d source calls, want %d", tc.source.calls, tc.wantSourceCalls)
			}
		})
	}
}
