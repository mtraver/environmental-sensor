package db

import (
	"context"
	"errors"
	"fmt"

	"cloud.google.com/go/datastore"
)

const deviceKind = "device"

// ErrDeviceNotFound is returned when there's no device with the given ID.
var ErrDeviceNotFound = errors.New("db: device not found")

// Device maps a device ID to its human-readable name.
type Device struct {
	ID   string `datastore:"-"`
	Name string `datastore:"name"`
}

// DeviceStore reads and writes devices in Datastore.
type DeviceStore struct {
	client *datastore.Client
}

func NewDeviceStore(ctx context.Context, projectID string) (*DeviceStore, error) {
	client, err := datastore.NewClient(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return &DeviceStore{client: client}, nil
}

// Create adds a new device. It fails if a device with the same ID already exists.
func (s *DeviceStore) Create(ctx context.Context, d Device) error {
	key := datastore.NameKey(deviceKind, d.ID, nil)
	_, err := s.client.Mutate(ctx, datastore.NewInsert(key, &d))
	return err
}

// Rename changes the name of an existing device.
func (s *DeviceStore) Rename(ctx context.Context, id, name string) error {
	key := datastore.NameKey(deviceKind, id, nil)
	_, err := s.client.RunInTransaction(ctx, func(tx *datastore.Transaction) error {
		var d Device
		if err := tx.Get(key, &d); errors.Is(err, datastore.ErrNoSuchEntity) {
			return fmt.Errorf("%w: %q", ErrDeviceNotFound, id)
		} else if err != nil {
			return err
		}

		d.Name = name
		_, err := tx.Put(key, &d)
		return err
	})

	return err
}

func (s *DeviceStore) Delete(ctx context.Context, id string) error {
	key := datastore.NameKey(deviceKind, id, nil)
	_, err := s.client.RunInTransaction(ctx, func(tx *datastore.Transaction) error {
		var d Device
		if err := tx.Get(key, &d); errors.Is(err, datastore.ErrNoSuchEntity) {
			return fmt.Errorf("%w: %q", ErrDeviceNotFound, id)
		} else if err != nil {
			return err
		}

		return tx.Delete(key)
	})

	return err
}

// Name returns the name of the device with the given ID.
func (s *DeviceStore) Name(ctx context.Context, id string) (string, error) {
	var d Device
	err := s.client.Get(ctx, datastore.NameKey(deviceKind, id, nil), &d)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return "", fmt.Errorf("%w: %q", ErrDeviceNotFound, id)
	}
	if err != nil {
		return "", err
	}

	return d.Name, nil
}

// List returns all devices, ordered by name.
func (s *DeviceStore) List(ctx context.Context) ([]Device, error) {
	var devices []Device
	keys, err := s.client.GetAll(ctx, datastore.NewQuery(deviceKind).Order("name"), &devices)
	if err != nil {
		return nil, err
	}

	for i, k := range keys {
		devices[i].ID = k.Name
	}

	return devices, nil
}
