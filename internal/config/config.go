package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Addr        string
	DataDir     string
	PortDrift   bool
	OpenBrowser bool
	LogLevel    string
}

func Load() (Config, error) {
	cfg := Config{
		Addr:        env("OPEN_PXE_ADDR", ":8088"),
		DataDir:     env("OPEN_PXE_DATA_DIR", "/var/lib/open-pxe"),
		PortDrift:   !isOff(env("OPEN_PXE_PORT_DRIFT", "on")),
		OpenBrowser: !isOff(env("OPEN_PXE_OPEN_BROWSER", "on")),
		LogLevel:    strings.ToLower(env("OPEN_PXE_LOG_LEVEL", "info")),
	}
	if _, _, err := net.SplitHostPort(cfg.Addr); err != nil {
		return cfg, fmt.Errorf("invalid OPEN_PXE_ADDR %q: %w", cfg.Addr, err)
	}
	abs, err := filepath.Abs(cfg.DataDir)
	if err != nil {
		return cfg, err
	}
	cfg.DataDir = abs
	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		cfg.LogLevel = "info"
	}
	return cfg, nil
}

func (c Config) HTTPPort() int {
	_, port, _ := net.SplitHostPort(c.Addr)
	n, _ := strconv.Atoi(port)
	return n
}

func (c Config) EnsureDirs() error {
	for _, dir := range []string{c.DataDir, filepath.Join(c.DataDir, "isos"), filepath.Join(c.DataDir, "images")} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
	}
	return nil
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func isOff(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "off", "false", "0", "no", "disabled":
		return true
	}
	return false
}
