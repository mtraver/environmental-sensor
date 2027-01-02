package graph

import (
	"context"
	"errors"
	"testing"
)

type fakeNamer struct {
	name string
	err  error
}

func (f fakeNamer) Name(context.Context, string) (string, error) {
	return f.name, f.err
}

func TestDeviceName(t *testing.T) {
	cases := []struct {
		name  string
		namer fakeNamer
		want  string
	}{
		{
			name:  "named",
			namer: fakeNamer{name: "kitchen"},
			want:  "kitchen",
		},
		{
			name:  "unnamed",
			namer: fakeNamer{},
			want:  "id1",
		},
		{
			name:  "error",
			namer: fakeNamer{err: errors.New("get failed")},
			want:  "id1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &Resolver{Namer: tc.namer}
			if got := r.deviceName(context.Background(), "id1"); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
