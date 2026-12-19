// Package install manages installing, inspecting, and uninstalling the krnr binary
// across user and system bin directories with persisted install metadata.
package install

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/VoxDroid/krnr/internal/config"
)

// Options controls install behavior.
type Options struct {
	User      bool
	System    bool
	Path      string
	From      string
	DryRun    bool
	Check     bool
	Yes       bool
	AddToPath bool
}

// Status represents krnr installation presence in user and system locations and PATH.
type Status struct {
	UserPath        string
	SystemPath      string
	UserInstalled   bool
	SystemInstalled bool
	UserOnPath      bool
	SystemOnPath    bool
	MetadataFound   bool
}

type metadata struct {
	TargetPath  string `json:"target_path"`
	AddedToPath bool   `json:"added_to_path"`
	PathFile    string `json:"path_file,omitempty"`
}

var (
	currentOS      = runtime.GOOS
	userHomeDir    = os.UserHomeDir
	executablePath = os.Executable
	ensureDataDir  = config.EnsureDataDir
	mkdirAll       = os.MkdirAll
	openFile       = os.Open
	createTemp     = os.CreateTemp
	renameFile     = os.Rename
	removeFile     = os.Remove
)

func binaryName() string {
	if currentOS == "windows" {
		return "krnr.exe"
	}
	return "krnr"
}

// DefaultUserBin returns the per-user bin directory for the current OS.
func DefaultUserBin() string {
	home, err := userHomeDir()
	if err != nil || home == "" {
		return "."
	}
	if currentOS == "windows" {
		return filepath.Join(home, "AppData", "Local", "Programs", "krnr")
	}
	return filepath.Join(home, ".local", "bin")
}

var systemBin = func() string {
	if currentOS == "windows" {
		return `C:\Program Files\krnr`
	}
	return "/usr/local/bin"
}

// ContainsPath checks whether dir is present in the OS-delimited pathEnv.
func ContainsPath(pathEnv, dir string) bool {
	if pathEnv == "" || dir == "" {
		return false
	}
	cleanDir := filepath.Clean(dir)
	for _, entry := range filepath.SplitList(pathEnv) {
		if entry == "" {
			continue
		}
		cleaned := filepath.Clean(entry)
		if currentOS == "windows" {
			if strings.EqualFold(cleaned, cleanDir) {
				return true
			}
		} else if cleaned == cleanDir {
			return true
		}
	}
	return false
}

func resolveTargetPath(opts Options) string {
	bin := binaryName()
	if opts.Path != "" {
		return filepath.Join(opts.Path, bin)
	}
	if opts.System {
		return filepath.Join(systemBin(), bin)
	}
	return filepath.Join(DefaultUserBin(), bin)
}

// PlanInstall returns the planned actions and target binary path without modifying disk.
func PlanInstall(opts Options) ([]string, string, error) {
	target := resolveTargetPath(opts)
	targetDir := filepath.Dir(target)
	actions := []string{
		fmt.Sprintf("Ensure directory exists: %s", targetDir),
		fmt.Sprintf("Copy krnr binary to: %s", target),
	}
	if opts.AddToPath && currentOS != "windows" {
		if !ContainsPath(os.Getenv("PATH"), targetDir) {
			actions = append(actions, fmt.Sprintf("Add %s to PATH", targetDir))
		}
	}
	return actions, target, nil
}

func metadataPath() (string, error) {
	d, err := ensureDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "install.json"), nil
}

func saveMetadata(m metadata) error {
	p, err := metadataPath()
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(p, append(b, '\n'), 0o600)
}

func loadMetadata() (*metadata, error) {
	p, err := metadataPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var m metadata
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func copyExecutable(src, dst string) error {
	in, err := openFile(src)
	if err != nil {
		return fmt.Errorf("open source binary: %w", err)
	}
	defer func() { _ = in.Close() }()

	tmp, err := createTemp(filepath.Dir(dst), "krnr-install-*")
	if err != nil {
		return fmt.Errorf("create temp binary: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		_ = removeFile(tmpName)
		return err
	}
	_ = tmp.Chmod(0o755)
	_ = tmp.Close()
	if err := renameFile(tmpName, dst); err != nil {
		_ = removeFile(tmpName)
		return fmt.Errorf("install binary: %w", err)
	}
	return nil
}

func appendUnixPathProfile(dir string) (string, error) {
	home, err := userHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("cannot determine home directory")
	}
	if strings.ContainsAny(dir, "\n\r\x00") {
		return "", fmt.Errorf("invalid PATH directory: contains control characters")
	}
	rcPath := filepath.Join(home, ".profile")
	safeDir := strings.ReplaceAll(dir, "'", "'\\''")
	line := fmt.Sprintf("export PATH='%s':\"$PATH\" # krnr", safeDir)
	existing, _ := os.ReadFile(rcPath)
	if strings.Contains(string(existing), line) {
		return rcPath, nil
	}
	f, err := os.OpenFile(rcPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	_, _ = fmt.Fprintf(f, "\n%s\n", line)
	return rcPath, nil
}

// ExecuteInstall installs the krnr binary according to opts and records metadata.
func ExecuteInstall(opts Options) ([]string, error) {
	actions, target, _ := PlanInstall(opts)
	if opts.DryRun || opts.Check {
		return actions, nil
	}
	src := opts.From
	if src == "" {
		var err error
		src, err = executablePath()
		if err != nil {
			return nil, fmt.Errorf("resolve executable: %w", err)
		}
	}
	targetDir := filepath.Dir(target)
	if err := mkdirAll(targetDir, 0o755); err != nil {
		return nil, fmt.Errorf("create target dir: %w", err)
	}
	if err := copyExecutable(src, target); err != nil {
		return nil, err
	}
	performed := []string{fmt.Sprintf("Installed binary to %s", target)}
	var pathFile string
	added := false
	if opts.AddToPath && currentOS != "windows" && !ContainsPath(os.Getenv("PATH"), targetDir) {
		if pf, err := appendUnixPathProfile(targetDir); err == nil {
			pathFile = pf
			added = true
			performed = append(performed, fmt.Sprintf("Added %s to %s", targetDir, pf))
		}
	}
	_ = saveMetadata(metadata{TargetPath: target, AddedToPath: added, PathFile: pathFile})
	return performed, nil
}

// GetStatus inspects user and system installation locations and PATH membership.
func GetStatus() (*Status, error) {
	bin := binaryName()
	userTarget := filepath.Join(DefaultUserBin(), bin)
	sysTarget := filepath.Join(systemBin(), bin)
	pathEnv := os.Getenv("PATH")

	st := &Status{
		UserPath:     userTarget,
		SystemPath:   sysTarget,
		UserOnPath:   ContainsPath(pathEnv, filepath.Dir(userTarget)),
		SystemOnPath: ContainsPath(pathEnv, filepath.Dir(sysTarget)),
	}
	if m, err := loadMetadata(); err == nil && m != nil {
		st.MetadataFound = true
		if m.TargetPath != "" {
			st.UserPath = m.TargetPath
			st.UserOnPath = ContainsPath(pathEnv, filepath.Dir(m.TargetPath))
		}
	}
	if _, err := os.Stat(st.UserPath); err == nil {
		st.UserInstalled = true
	}
	if _, err := os.Stat(st.SystemPath); err == nil {
		st.SystemInstalled = true
	}
	return st, nil
}

// PlanUninstall previews what Uninstall will remove.
func PlanUninstall() ([]string, error) {
	m, err := loadMetadata()
	if err != nil {
		return nil, err
	}
	if m == nil {
		return []string{"No krnr install metadata found; nothing scheduled for removal."}, nil
	}
	actions := []string{fmt.Sprintf("Remove binary: %s", m.TargetPath)}
	if m.AddedToPath && m.PathFile != "" {
		actions = append(actions, fmt.Sprintf("Remove krnr PATH entry from: %s", m.PathFile))
	}
	actions = append(actions, "Remove install metadata")
	return actions, nil
}

// Uninstall removes the installed krnr binary, cleans up any PATH entry added
// by krnr, and removes install metadata.
func Uninstall(_ bool) ([]string, error) {
	m, err := loadMetadata()
	if err != nil {
		return nil, err
	}
	if m == nil {
		return []string{"No krnr installation metadata found."}, nil
	}
	var actions []string
	if err := removeFile(m.TargetPath); err == nil {
		actions = append(actions, fmt.Sprintf("Removed binary: %s", m.TargetPath))
	}
	if m.AddedToPath && m.PathFile != "" {
		if b, err := os.ReadFile(m.PathFile); err == nil {
			var kept []string
			for _, ln := range strings.Split(string(b), "\n") {
				t := strings.TrimSpace(ln)
				if !(strings.HasPrefix(t, "export PATH=") && strings.HasSuffix(t, "# krnr")) {
					kept = append(kept, ln)
				}
			}
			_ = os.WriteFile(m.PathFile, []byte(strings.Join(kept, "\n")), 0o600)
			actions = append(actions, fmt.Sprintf("Cleaned PATH entry in: %s", m.PathFile))
		}
	}
	if p, err := metadataPath(); err == nil {
		_ = removeFile(p)
		actions = append(actions, "Removed install metadata")
	}
	return actions, nil
}
