package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func DefaultDataPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return "splittrip_data.json"
	}
	return filepath.Join(dir, "splittrip", "trip.json")
}

func LoadTrip(path string) (Trip, bool, error) {
	if path == "" {
		return SeedTrip(), true, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			seed := SeedTrip()
			_ = SaveTrip(path, seed)
			return seed, true, nil
		}
		return SeedTrip(), false, err
	}
	var trip Trip
	if err := json.Unmarshal(data, &trip); err != nil {
		return SeedTrip(), false, err
	}
	if trip.Name == "" {
		trip.Name = "Kyoto Weekend"
	}
	if trip.Currency == "" {
		trip.Currency = "JPY"
	}
	if trip.NextID <= 0 {
		trip.NextID = len(trip.Expenses) + 1
	}
	return trip, false, nil
}

func SaveTrip(path string, trip Trip) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(trip, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
