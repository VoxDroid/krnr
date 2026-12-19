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
	{
		got := DefaultUserBin()
		requireTrue(t, !(got != filepath.Join(tmp, ".local", "bin")), "check failed")
	}
	{
		got := systemBin()
		requireTrue(t, !(got != "/usr/local/bin"), "check failed")
	}

	currentOS = "windows"
	{
		got := DefaultUserBin()
		requireTrue(t, !(got != filepath.Join(tmp, "AppData", "Local", "Programs", "krnr")), "check failed")
	}
	{
		got := systemBin()
		requireTrue(t, !(got != `C:\Program Files\krnr`), "check failed")
	}
	{
		got := binaryName()
		requireTrue(t, !(got != "krnr.exe"), "check failed")
	}
	requireTrue(t, !(!ContainsPath(tmp+string(os.PathListSeparator), tmp)), "check failed")

	currentOS = "linux"
	requireTrue(t, !(ContainsPath("", tmp) || ContainsPath(tmp, "")), "check failed")
	requireTrue(t, !(!ContainsPath(string(os.PathListSeparator)+tmp, tmp)), "check failed")
	requireTrue(t, !(ContainsPath("/other/dir", tmp)), "check failed")

	userHomeDir = func() (string, error) { return "", errors.New("no home") }
	{
		got := DefaultUserBin()
		requireTrue(t, !(got != "."), "check failed")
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
	requireNoErr(t, os.WriteFile(srcBin, []byte("#!/bin/sh\necho krnr\n"), 0o755), "unexpected error")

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
	requireTrue(t, !(err != nil || len(acts) != 2), "check failed")
	{
		_, err := appendUnixPathProfile(installDir)
		requireNoErr(t, err, "unexpected error")
	}

	// GetStatus sees installed binary & metadata
	st, err := GetStatus()
	requireTrue(t, !(err != nil || !st.UserInstalled || !st.MetadataFound), "check failed")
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
	{
		_, err := ExecuteInstall(Options{Path: tmp})
		requireErr(t, err, "expected error")
	}
	executablePath = origExec

	// Default executablePath works when From == ""
	{
		_, err := ExecuteInstall(Options{Path: filepath.Join(tmp, "selfbin")})
		requireNoErr(t, err, "unexpected error")
	}

	mkdirAll = func(string, os.FileMode) error { return errors.New("mkdir err") }
	{
		_, err := ExecuteInstall(Options{Path: tmp, From: tmp})
		requireErr(t, err, "expected error")
	}
	mkdirAll = origMkdir

	openFile = func(string) (*os.File, error) { return nil, errors.New("open err") }
	requireErr(t, copyExecutable("a", filepath.Join(tmp, "b")), "expected error")
	openFile = origOpen

	srcBin := filepath.Join(tmp, "src")
	_ = os.WriteFile(srcBin, []byte("x"), 0o600)

	createTemp = func(string, string) (*os.File, error) { return nil, errors.New("tmp err") }
	requireErr(t, copyExecutable(srcBin, filepath.Join(tmp, "b")), "expected error")
	createTemp = origTmp

	// io.Copy error when source is a directory
	requireErr(t, copyExecutable(tmp, filepath.Join(tmp, "b")), "expected error")

	renameFile = func(string, string) error { return errors.New("rename err") }
	requireErr(t, copyExecutable(srcBin, filepath.Join(tmp, "b")), "expected error")
	renameFile = origRename

	// Metadata errors
	ensureDataDir = func() (string, error) { return "", errors.New("dir err") }
	requireErr(t, saveMetadata(metadata{}), "expected error")
	{
		_, err := loadMetadata()
		requireErr(t, err, "expected error")
	}
	{
		_, err := PlanUninstall()
		requireErr(t, err, "expected error")
	}
	{
		_, err := Uninstall(false)
		requireErr(t, err, "expected error")
	}
	ensureDataDir = origDir

	// Corrupt metadata JSON
	p, _ := metadataPath()
	_ = os.WriteFile(p, []byte("{bad"), 0o600)
	{
		_, err := loadMetadata()
		requireErr(t, err, "expected error")
	}
	_ = os.Remove(p)

	// appendUnixPathProfile errors (missing home and unwritable profile path)
	userHomeDir = func() (string, error) { return "", errors.New("no home") }
	{
		_, err := appendUnixPathProfile("/tmp/x")
		requireErr(t, err, "expected error")
	}
	// Home points to a file instead of a dir so OpenFile fails
	userHomeDir = func() (string, error) { return srcBin, nil }
	{
		_, err := appendUnixPathProfile("/tmp/x")
		requireErr(t, err, "expected error")
	}
}

func TestInstallRemainingBranches(t *testing.T) {
	// resolveTargetPath System=true
	{
		got := resolveTargetPath(Options{System: true})
		requireTrue(t, !(!strings.Contains(got, "krnr")), "check failed")
	}

	// loadMetadata non-NotExist read error (directory at install.json)
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	requireNoErr(t, os.MkdirAll(filepath.Join(tmp, "install.json"), 0o755), "unexpected error")
	{
		_, err := loadMetadata()
		requireErr(t, err, "expected error")
	}
	_ = os.RemoveAll(filepath.Join(tmp, "install.json"))

	// ExecuteInstall with From="" (default executablePath) and GetStatus SystemInstalled=true
	dstDir := filepath.Join(tmp, "bin")
	{
		_, err := ExecuteInstall(Options{Path: dstDir})
		requireNoErr(t, err, "unexpected error")
	}

	// GetStatus with SystemInstalled=true
	origSysBin := systemBin
	defer func() { systemBin = origSysBin }()
	sysDir := filepath.Join(tmp, "sysbin")
	_ = os.MkdirAll(sysDir, 0o755)
	_ = os.WriteFile(filepath.Join(sysDir, binaryName()), []byte("bin"), 0o755)
	systemBin = func() string { return sysDir }

	st, err := GetStatus()
	requireTrue(t, !(err != nil || !st.SystemInstalled), "check failed")
}

func TestInstallFinalTwoBranches(t *testing.T) {
	// resolveTargetPath default user bin
	{
		got := resolveTargetPath(Options{})
		requireTrue(t, !(!strings.Contains(got, "krnr")), "check failed")
	}
	// ExecuteInstall executablePath error
	origExec := executablePath
	defer func() { executablePath = origExec }()
	executablePath = func() (string, error) { return "", os.ErrPermission }
	{
		_, err := ExecuteInstall(Options{Path: t.TempDir()})
		requireErr(t, err, "expected error")
	}
}

func TestExecuteInstallCopyError(t *testing.T) {
	{
		_, err := ExecuteInstall(Options{From: "/nonexistent/krnr-src", Path: t.TempDir()})
		requireErr(t, err, "expected error")
	}
}

func requireNoErr(t *testing.T, err error, ctx string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", ctx, err)
	}
}

func requireErr(t *testing.T, err error, ctx string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error: %s", ctx)
	}
}

func requireTrue(t *testing.T, cond bool, ctx string) {
	t.Helper()
	if !cond {
		t.Fatalf("assertion failed: %s", ctx)
	}
}

func TestAppendUnixPathProfileRejectsControlChars(t *testing.T) {
	tmp := t.TempDir()
	orig := userHomeDir
	t.Cleanup(func() { userHomeDir = orig })
	userHomeDir = func() (string, error) { return tmp, nil }

	if _, err := appendUnixPathProfile("/tmp/bad\necho pwned"); err == nil {
		t.Fatalf("expected error for newline in PATH dir")
	}
}
