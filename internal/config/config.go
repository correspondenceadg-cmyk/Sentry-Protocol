package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	FailOn             string   `json:"failOn"`
	AgeDays            int      `json:"ageDays"`
	MinWeeklyDownloads int64    `json:"minWeeklyDownloads"`
	Quiet              bool     `json:"quiet"`
	Ignore             []Ignore `json:"ignore"`
}

type Ignore struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

func Default() Config {
	return Config{
		FailOn:             "none",
		AgeDays:            30,
		MinWeeklyDownloads: 1000,
	}
}

func Load(path string) (Config, error) {
	c := Default()
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("parse %s: %w", path, err)
	}
	if c.FailOn != "none" && c.FailOn != "high" && c.FailOn != "critical" {
		return c, fmt.Errorf("%s: failOn must be none, high or critical, got %q", path, c.FailOn)
	}
	if c.AgeDays < 0 {
		return c, fmt.Errorf("%s: ageDays must be >= 0, got %d", path, c.AgeDays)
	}
	if c.MinWeeklyDownloads < 0 {
		return c, fmt.Errorf("%s: minWeeklyDownloads must be >= 0, got %d", path, c.MinWeeklyDownloads)
	}
	return c, nil
}
