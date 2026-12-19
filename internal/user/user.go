// Package user manages persisted author identity metadata for krnr.
package user

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/VoxDroid/krnr/internal/config"
)

// Profile holds persisted author metadata.
type Profile struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

var (
	ensureDataDir = config.EnsureDataDir
	marshalIndent = json.MarshalIndent
	writeFile     = os.WriteFile
	renameFile    = os.Rename
	readFile      = os.ReadFile
	removeFile    = os.Remove
)

func profilePath() (string, error) {
	d, err := ensureDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "whoami.json"), nil
}

// SetProfile atomically saves the author profile to disk with 0600 permissions.
func SetProfile(p Profile) error {
	pfile, err := profilePath()
	if err != nil {
		return err
	}
	data, err := marshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := pfile + ".tmp"
	if err := writeFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := renameFile(tmp, pfile); err != nil {
		_ = removeFile(tmp)
		return err
	}
	return nil
}

// GetProfile reads the author profile. Returns (Profile, true, nil) if found.
func GetProfile() (Profile, bool, error) {
	pfile, err := profilePath()
	if err != nil {
		return Profile{}, false, err
	}
	b, err := readFile(pfile)
	if err != nil {
		if os.IsNotExist(err) {
			return Profile{}, false, nil
		}
		return Profile{}, false, err
	}
	var p Profile
	if err := json.Unmarshal(b, &p); err != nil {
		return Profile{}, false, err
	}
	return p, true, nil
}

// ClearProfile removes the persisted profile.
func ClearProfile() error {
	pfile, err := profilePath()
	if err != nil {
		return err
	}
	if err := removeFile(pfile); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return nil
}
