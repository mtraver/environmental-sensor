package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/mtraver/environmental-sensor/web/db"
)

type fakeStore struct {
	calls []string
}

func (f *fakeStore) Create(_ context.Context, d db.Device) error {
	f.calls = append(f.calls, cmdCreate+" "+d.ID+" "+d.Name)
	return nil
}

func (f *fakeStore) Rename(_ context.Context, id, name string) error {
	f.calls = append(f.calls, cmdRename+" "+id+" "+name)
	return nil
}

func (f *fakeStore) Delete(_ context.Context, id string) error {
	f.calls = append(f.calls, cmdDelete+" "+id)
	return nil
}

func (f *fakeStore) List(context.Context) ([]db.Device, error) {
	f.calls = append(f.calls, cmdList)
	return []db.Device{{ID: "id1", Name: "kitchen"}, {ID: "id2", Name: "office"}}, nil
}

func TestRun(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		wantCalls []string
		wantOut   string
		wantErr   error
	}{
		{
			name:      "create",
			args:      []string{cmdCreate, "kitchen"},
			wantCalls: []string{cmdCreate + " new-id kitchen"},
			wantOut:   "new-id\n",
		},
		{
			name:    "create_blank_name",
			args:    []string{cmdCreate, " "},
			wantErr: errUsage,
		},
		{
			name:      "rename",
			args:      []string{cmdRename, "id1", "gym"},
			wantCalls: []string{cmdRename + " id1 gym"},
		},
		{
			name:    "rename_blank_id",
			args:    []string{cmdRename, " ", "gym"},
			wantErr: errUsage,
		},
		{
			name:    "rename_blank_name",
			args:    []string{cmdRename, "id1", " "},
			wantErr: errUsage,
		},
		{
			name:      "delete",
			args:      []string{cmdDelete, "id2"},
			wantCalls: []string{cmdDelete + " id2"},
		},
		{
			name:    "delete_blank_id",
			args:    []string{cmdDelete, " "},
			wantErr: errUsage,
		},
		{
			name:      "list",
			args:      []string{cmdList},
			wantCalls: []string{cmdList},
			wantOut:   "id1\tkitchen\nid2\toffice\n",
		},
		{
			name:    "no_args",
			wantErr: errUsage,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{}
			var out strings.Builder

			err := run(context.Background(), store, func() string { return "new-id" }, &out, tc.args)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("got error %v, want %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.wantCalls, store.calls); diff != "" {
				t.Errorf("unexpected calls (-want +got):\n%s", diff)
			}
			if got := out.String(); got != tc.wantOut {
				t.Errorf("got output %q, want %q", got, tc.wantOut)
			}
		})
	}
}
