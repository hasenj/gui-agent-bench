package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Store manages offline local JSON persistence for a Trip.
type Store struct {
	path string
}

// NewStore creates a Store backed by path. If path is empty, DefaultStoragePath is used.
func NewStore(path string) *Store {
	if path == "" {
		path = DefaultStoragePath()
	}
	return &Store{path: path}
}

// DefaultStoragePath returns the OS config path for splittrip's persisted JSON file.
func DefaultStoragePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		home, herr := os.UserHomeDir()
		if herr == nil && home != "" {
			dir = filepath.Join(home, ".splittrip")
		} else {
			dir = "."
		}
		return filepath.Join(dir, "trip.json")
	}
	return filepath.Join(dir, "splittrip", "trip.json")
}

// Path returns the backing JSON file path.
func (s *Store) Path() string {
	return s.path
}

// Load reads the persisted Trip from disk. If no file exists yet, it seeds the
// Kyoto Weekend sample trip, persists it immediately, and returns it.
func (s *Store) Load() (Trip, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			sample := SampleTrip()
			_ = s.Save(sample)
			return sample, nil
		}
		return SampleTrip(), err
	}

	var trip Trip
	if err := json.Unmarshal(data, &trip); err != nil {
		return SampleTrip(), err
	}
	if trip.Name == "" {
		trip.Name = "Kyoto Weekend"
	}
	if trip.Currency == "" {
		trip.Currency = "JPY"
	}
	if trip.NextID <= len(trip.Expenses) {
		trip.NextID = len(trip.Expenses) + 1
	}
	return trip, nil
}

// Save atomically writes the Trip as indented JSON to disk.
func (s *Store) Save(trip Trip) error {
	if s.path == "" {
		return nil
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(trip, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
