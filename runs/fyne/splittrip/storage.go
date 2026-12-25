package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Store manages local JSON persistence for a Trip.
type Store struct {
	Path string
}

// DefaultStorePath returns the platform-appropriate local JSON path for splittrip.
func DefaultStorePath() string {
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "splittrip", "trip.json")
	}
	return "splittrip_trip.json"
}

// NewStore creates a JSON file store at the specified path (or the default path if empty).
func NewStore(path string) *Store {
	if path == "" {
		path = DefaultStorePath()
	}
	return &Store{Path: path}
}

// LoadOrSeed loads the saved trip from disk, or initializes and saves the seeded Kyoto Weekend trip
// if no save file exists yet.
func (s *Store) LoadOrSeed() (*Trip, error) {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			trip := SeedTrip()
			if saveErr := s.Save(trip); saveErr != nil {
				return trip, saveErr
			}
			return trip, nil
		}
		return SeedTrip(), fmt.Errorf("read %s: %w", s.Path, err)
	}

	var trip Trip
	if err := json.Unmarshal(data, &trip); err != nil {
		return SeedTrip(), fmt.Errorf("parse %s: %w", s.Path, err)
	}
	if trip.Name == "" {
		trip.Name = "Kyoto Weekend"
	}
	if trip.Currency == "" {
		trip.Currency = "JPY"
	}
	if trip.NextExpenseID <= 0 {
		maxID := 0
		for _, e := range trip.Expenses {
			if e.ID > maxID {
				maxID = e.ID
			}
		}
		trip.NextExpenseID = maxID + 1
	}
	return &trip, nil
}

// Save atomically persists the trip to disk as formatted JSON.
func (s *Store) Save(trip *Trip) error {
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}

	payload, err := json.MarshalIndent(trip, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal trip: %w", err)
	}
	payload = append(payload, '\n')

	tmp, err := os.CreateTemp(dir, ".splittrip-*.json")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, s.Path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}

// ResetSample replaces the stored data with the seeded Kyoto Weekend trip.
func (s *Store) ResetSample() (*Trip, error) {
	trip := SeedTrip()
	err := s.Save(trip)
	return trip, err
}
