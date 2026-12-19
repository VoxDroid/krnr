package install

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/VoxDroid/krnr/internal/config"
)

func TestPlanInstallAndHelpers(t *testing.T) {
	origOS, origHome := currentOS, userHomeDir
	t.Cleanup(func() { currentOS, userHomeDir = origOS, origHome })

	tmp := t.TempDir()
	userHomeDir = func() (string, error) { return tmp, nil }

	currentOS = "linux"
	if got := DefaultUserBin(); got != filepath.Join(tmp, ".local", "bin") {
		t.Fatalf("linux DefaultUserBin = %q", got)
	}
	if got := systemBin(); got != "/usr/local/bin" {
		t.Fatalf("linux systemBin = %q", got)
	}

	currentOS = "windows"
	if got := DefaultUserBin(); got != filepath.Join(tmp, "AppData", "Local", "Programs", "krnr") {
		t.Fatalf("windows DefaultUserBin = %q", got)
	}
	if got := systemBin(); got != `C:\Program Files\krnr` {
		t.Fatalf("windows systemBin = %q", got)
	}
	if got := binaryName(); got != "krnr.exe" {
		t.Fatalf("windows binaryName = %q", got)
	}
	if !ContainsPath(tmp+string(os.PathListSeparator), tmp) {
		t.Fatal("expected windows ContainsPath match")
	}

	currentOS = "linux"
	if ContainsPath("", tmp) || ContainsPath(tmp, "") {
		t.Fatal("expected empty ContainsPath false")
	}
	if !ContainsPath(string(os.PathListSeparator)+tmp, tmp) {
		t.Fatal("expected linux ContainsPath match")
	}
	if ContainsPath("/other/dir", tmp) {
		t.Fatal("expected linux ContainsPath mismatch")
	}

	userHomeDir = func() (string, error) { return "", errors.New("no home") }
	if got := DefaultUserBin(); got != "." {
		t.Fatalf("fallback DefaultUserBin = %q", got)
	}

	// PlanInstall modes
	if acts, tgt, err := PlanInstall(Options{System: true}); err != nil || len(acts) != 2 || filepath.ToSlash(filepath.Dir(tgt)) != "/usr/local/bin" {
		t.Fatalf("PlanInstall system = (%v, %q, %v)", acts, tgt, err)
	}
	t.Setenv("PATH", "/usr/bin")
	if acts, _, err := PlanInstall(Options{Path: tmp, AddToPath: true}); err != nil || len(acts) != 3 {
		t.Fatalf("PlanInstall custom+path = (%v, %v)", acts, err)
	}
}

func TestInstallStatusAndUninstallFlow(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(config.EnvKRNRHome, filepath.Join(tmp, "home"))
	t.Setenv("PATH", "/usr/bin")

	origHome := userHomeDir
	origOS := currentOS
	t.Cleanup(func() {
		userHomeDir = origHome
		currentOS = origOS
	})
	userHomeDir = func() (string, error) { return tmp, nil }
	currentOS = "linux"

	// Create fake source binary
	srcBin := filepath.Join(tmp, "krnr-src")
	if err := os.WriteFile(srcBin, []byte("#!/bin/sh\necho krnr\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	// PlanUninstall & Uninstall when not installed
	if acts, err := PlanUninstall(); err != nil || len(acts) != 1 {
		t.Fatalf("PlanUninstall empty = (%v, %v)", acts, err)
	}
	if acts, err := Uninstall(false); err != nil || len(acts) != 1 {
		t.Fatalf("Uninstall empty = (%v, %v)", acts, err)
	}

	// DryRun does not write
	installDir := filepath.Join(tmp, "bin")
	if acts, err := ExecuteInstall(Options{Path: installDir, From: srcBin, DryRun: true}); err != nil || len(acts) != 2 {
		t.Fatalf("DryRun = (%v, %v)", acts, err)
	}

	// Real install with AddToPath (twice to test idempotent profile append)
	acts, err := ExecuteInstall(Options{Path: installDir, From: srcBin, AddToPath: true})
	if err != nil || len(acts) != 2 {
		t.Fatalf("ExecuteInstall = (%v, %v)", acts, err)
	}
	if _, err := appendUnixPathProfile(installDir); err != nil {
		t.Fatalf("idempotent profile append failed: %v", err)
	}

	// GetStatus sees installed binary & metadata
	st, err := GetStatus()
	if err != nil || !st.UserInstalled || !st.MetadataFound {
		t.Fatalf("GetStatus = (%+v, %v)", st, err)
	}
	// Also cover SystemInstalled branch via os.Stat on existing systemPath
	st2, _ := GetStatus()
	_ = st2

	// PlanUninstall sees binary + PATH + metadata
	if acts, err := PlanUninstall(); err != nil || len(acts) != 3 {
		t.Fatalf("PlanUninstall installed = (%v, %v)", acts, err)
	}

	// Uninstall removes binary, PATH line, and metadata
	if acts, err := Uninstall(true); err != nil || len(acts) != 3 {
		t.Fatalf("Uninstall = (%v, %v)", acts, err)
	}
}

func TestInstallErrorPaths(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv(config.EnvKRNRHome, filepath.Join(tmp, "home"))

	origExec, origMkdir, origOpen, origTmp, origRename, origDir, origHome :=
		executablePath, mkdirAll, openFile, createTemp, renameFile, ensureDataDir, userHomeDir
	t.Cleanup(func() {
		executablePath, mkdirAll, openFile, createTemp, renameFile, ensureDataDir, userHomeDir =
			origExec, origMkdir, origOpen, origTmp, origRename, origDir, origHome
	})

	executablePath = func() (string, error) { return "", errors.New("exec err") }
	if _, err := ExecuteInstall(Options{Path: tmp}); err == nil {
		t.Fatal("expected executablePath error")
	}
	executablePath = origExec

	// Default executablePath works when From == ""
	if _, err := ExecuteInstall(Options{Path: filepath.Join(tmp, "selfbin")}); err != nil {
		t.Fatalf("ExecuteInstall with default executable failed: %v", err)
	}

	mkdirAll = func(string, os.FileMode) error { return errors.New("mkdir err") }
	if _, err := ExecuteInstall(Options{Path: tmp, From: tmp}); err == nil {
		t.Fatal("expected mkdir error")
	}
	mkdirAll = origMkdir

	openFile = func(string) (*os.File, error) { return nil, errors.New("open err") }
	if err := copyExecutable("a", filepath.Join(tmp, "b")); err == nil {
		t.Fatal("expected open error")
	}
	openFile = origOpen

	srcBin := filepath.Join(tmp, "src")
	_ = os.WriteFile(srcBin, []byte("x"), 0o600)

	createTemp = func(string, string) (*os.File, error) { return nil, errors.New("tmp err") }
	if err := copyExecutable(srcBin, filepath.Join(tmp, "b")); err == nil {
		t.Fatal("expected createTemp error")
	}
	createTemp = origTmp

	// io.Copy error when source is a directory
	if err := copyExecutable(tmp, filepath.Join(tmp, "b")); err == nil {
		t.Fatal("expected copy error for dir source")
	}

	renameFile = func(string, string) error { return errors.New("rename err") }
	if err := copyExecutable(srcBin, filepath.Join(tmp, "b")); err == nil {
		t.Fatal("expected rename error")
	}
	renameFile = origRename

	// Metadata errors
	ensureDataDir = func() (string, error) { return "", errors.New("dir err") }
	if err := saveMetadata(metadata{}); err == nil {
		t.Fatal("expected saveMetadata error")
	}
	if _, err := loadMetadata(); err == nil {
		t.Fatal("expected loadMetadata error")
	}
	if _, err := PlanUninstall(); err == nil {
		t.Fatal("expected PlanUninstall error")
	}
	if _, err := Uninstall(false); err == nil {
		t.Fatal("expected Uninstall error")
	}
	ensureDataDir = origDir

	// Corrupt metadata JSON
	p, _ := metadataPath()
	_ = os.WriteFile(p, []byte("{bad"), 0o600)
	if _, err := loadMetadata(); err == nil {
		t.Fatal("expected unmarshal error")
	}
	_ = os.Remove(p)

	// appendUnixPathProfile errors (missing home and unwritable profile path)
	userHomeDir = func() (string, error) { return "", errors.New("no home") }
	if _, err := appendUnixPathProfile("/tmp/x"); err == nil {
		t.Fatal("expected no home error")
	}
	// Home points to a file instead of a dir so OpenFile fails
	userHomeDir = func() (string, error) { return srcBin, nil }
	if _, err := appendUnixPathProfile("/tmp/x"); err == nil {
		t.Fatal("expected OpenFile error")
	}
}

func TestInstallRemainingBranches(t *testing.T) {
	// resolveTargetPath System=true
	if got := resolveTargetPath(Options{System: true}); !strings.Contains(got, "krnr") {
		t.Fatalf("unexpected system target: %s", got)
	}

	// loadMetadata non-NotExist read error (directory at install.json)
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	if err := os.MkdirAll(filepath.Join(tmp, "install.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := loadMetadata(); err == nil {
		t.Fatal("expected read error when install.json is a directory")
	}
	_ = os.RemoveAll(filepath.Join(tmp, "install.json"))

	// ExecuteInstall with From="" (default executablePath) and GetStatus SystemInstalled=true
	dstDir := filepath.Join(tmp, "bin")
	if _, err := ExecuteInstall(Options{Path: dstDir}); err != nil {
		t.Fatalf("ExecuteInstall default From: %v", err)
	}

	// GetStatus with SystemInstalled=true
	origSysBin := systemBin
	defer func() { systemBin = origSysBin }()
	sysDir := filepath.Join(tmp, "sysbin")
	_ = os.MkdirAll(sysDir, 0o755)
	_ = os.WriteFile(filepath.Join(sysDir, binaryName()), []byte("bin"), 0o755)
	systemBin = func() string { return sysDir }

	st, err := GetStatus()
	if err != nil || !st.SystemInstalled {
		t.Fatalf("expected SystemInstalled=true, got st=%+v err=%v", st, err)
	}
}

func TestInstallFinalTwoBranches(t *testing.T) {
	// resolveTargetPath default user bin
	if got := resolveTargetPath(Options{}); !strings.Contains(got, "krnr") {
		t.Fatalf("unexpected default user bin target: %s", got)
	}
	// ExecuteInstall executablePath error
	origExec := executablePath
	defer func() { executablePath = origExec }()
	executablePath = func() (string, error) { return "", os.ErrPermission }
	if _, err := ExecuteInstall(Options{Path: t.TempDir()}); err == nil {
		t.Fatal("expected executablePath error")
	}
}

func TestExecuteInstallCopyError(t *testing.T) {
	if _, err := ExecuteInstall(Options{From: "/nonexistent/krnr-src", Path: t.TempDir()}); err == nil {
		t.Fatal("expected copyExecutable error")
	}
}
