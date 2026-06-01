package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/pelletier/go-toml/v2"
)

type ColumnsConfig struct {
	Port       bool `toml:"port"`
	Proto      bool `toml:"proto"`
	State      bool `toml:"state"`
	Process    bool `toml:"process"`
	PID        bool `toml:"pid"`
	Address    bool `toml:"address"`
	User       bool `toml:"user"`
	Directory  bool `toml:"directory"`
	Executable bool `toml:"executable"`
	Command    bool `toml:"command"`
}

type ThemeConfig struct {
	Border  string `toml:"border"`
	Compact bool   `toml:"compact"`
}

type Config struct {
	RefreshInterval time.Duration `toml:"refresh_interval"`
	DefaultMode     string        `toml:"default_mode"`
	DefaultSort     string        `toml:"default_sort"`
	DefaultDesc     bool          `toml:"default_desc"`
	ShowEstablished bool          `toml:"show_established"`
	ConfirmKill    bool           `toml:"confirm_kill"`
	KillSignal      string        `toml:"kill_signal"`
	CommonPorts     []int         `toml:"common_ports"`
	Columns         ColumnsConfig `toml:"columns"`
	Theme           ThemeConfig   `toml:"theme"`
}

func Default() Config {
	return Config{
		RefreshInterval: 2 * time.Second,
		DefaultMode:     "listening",
		DefaultSort:     "port",
		DefaultDesc:     false,
		ShowEstablished: false,
		ConfirmKill:     true,
		KillSignal:      "TERM",
		CommonPorts: []int{
			80, 443, 3000, 3001, 4200, 5000, 5173,
			5432, 6379, 8000, 8080, 9000, 9200, 27017,
		},
		Columns: ColumnsConfig{
			Port:       true,
			Proto:      true,
			State:      true,
			Process:    true,
			PID:        true,
			Address:    true,
			User:       true,
			Directory:  true,
			Executable: false,
			Command:    false,
		},
		Theme: ThemeConfig{
			Border:  "rounded",
			Compact: false,
		},
	}
}

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "portscope", "config.toml"), nil
}

func Load() (Config, error) {
	p, err := Path()
	if err != nil {
		return Config{}, err
	}
	return LoadFrom(p)
}

type rawConfig struct {
	RefreshInterval string         `toml:"refresh_interval"`
	DefaultMode     *string        `toml:"default_mode"`
	DefaultSort     *string        `toml:"default_sort"`
	DefaultDesc     *bool          `toml:"default_desc"`
	ShowEstablished *bool          `toml:"show_established"`
	ConfirmKill     *bool          `toml:"confirm_kill"`
	KillSignal      *string        `toml:"kill_signal"`
	CommonPorts     []int          `toml:"common_ports"`
	Columns         *ColumnsConfig `toml:"columns"`
	Theme           *ThemeConfig   `toml:"theme"`
}

func LoadFrom(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, err
	}
	var raw rawConfig
	if err := toml.Unmarshal(data, &raw); err != nil {
		return Config{}, err
	}
	if raw.RefreshInterval != "" {
		d, err := time.ParseDuration(raw.RefreshInterval)
		if err != nil {
			return Config{}, fmt.Errorf("invalid refresh_interval: %w", err)
		}
		cfg.RefreshInterval = d
	}
	if raw.DefaultMode != nil {
		cfg.DefaultMode = *raw.DefaultMode
	}
	if raw.DefaultSort != nil {
		cfg.DefaultSort = *raw.DefaultSort
	}
	if raw.DefaultDesc != nil {
		cfg.DefaultDesc = *raw.DefaultDesc
	}
	if raw.ShowEstablished != nil {
		cfg.ShowEstablished = *raw.ShowEstablished
	}
	if raw.ConfirmKill != nil {
		cfg.ConfirmKill = *raw.ConfirmKill
	}
	if raw.KillSignal != nil {
		cfg.KillSignal = *raw.KillSignal
	}
	if raw.CommonPorts != nil {
		cfg.CommonPorts = raw.CommonPorts
	}
	if raw.Columns != nil {
		cfg.Columns = *raw.Columns
	}
	if raw.Theme != nil {
		cfg.Theme = *raw.Theme
	}
	return cfg, nil
}
