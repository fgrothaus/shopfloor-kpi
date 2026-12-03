package config

import (
	"fmt"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Kpis struct {
		Shift_duration    time.Duration `toml:"shift_duration"`
		Shift_break       time.Duration `toml:"shift_break"`
		Shift_break_start time.Duration `toml:"shift_break_start"`
		Target_cycle_time time.Duration `toml:"target_cycle_time"`
	} `toml:"kpis"`
}

func LoadConfig(path string) (*Config, error) {
	var config Config
	if _, err := toml.DecodeFile(path, &config); err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return &config, nil
}
