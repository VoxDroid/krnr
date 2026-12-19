// Package config provides configuration and path utilities for krnr.
package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Environment variables supported by krnr.
const (
	EnvKRNRHome = "KRNR_HOME" // override data directory
	EnvKRNRDB   = "KRNR_DB"   // override DB file path
)

var (
	userHomeDir = os.UserHomeDir
	mkdirAll    = os.MkdirAll
	currentOS   = runtime.GOOS
)

// DataDir returns the directory used to store krnr data.
// Precedence: KRNR_HOME env > default (~/.krnr).
func DataDir() (string, error) {
	if v := strings.TrimSpace(os.Getenv(EnvKRNRHome)); v != "" {
		return filepath.Clean(v), nil
	}
	home, err := userHomeDir()
	if err != nil {
		return "", err
	}
	if home == "" {
		return "", errors.New("home directory not available")
	}
	return filepath.Join(home, ".krnr"), nil
}

// EnsureDataDir ensures the data directory exists with owner-only permissions.
func EnsureDataDir() (string, error) {
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	if err := mkdirAll(d, 0o700); err != nil {
		return "", err
	}
	return d, nil
}

// DBPath returns the full path to the SQLite database file.
// Precedence: KRNR_DB env > DataDir/krnr.db.
func DBPath() (string, error) {
	if v := strings.TrimSpace(os.Getenv(EnvKRNRDB)); v != "" {
		return filepath.Clean(v), nil
	}
	d, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "krnr.db"), nil
}

// DefaultShellHint returns a platform-appropriate shell hint string for docs/help.
func DefaultShellHint() string {
	if currentOS == "windows" {
		return "cmd /C <cmd> or pwsh -Command <cmd>"
	}
	return "bash -c <cmd>"
}
