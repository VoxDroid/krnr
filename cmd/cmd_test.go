package cmd

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/VoxDroid/krnr/cmd/tui/ui"
	"github.com/VoxDroid/krnr/internal/db"
	"github.com/VoxDroid/krnr/internal/install"
	modelpkg "github.com/VoxDroid/krnr/internal/tui/model"
)

func resetFlags(c *cobra.Command) {
	c.Flags().VisitAll(func(f *pflag.Flag) {
		if sv, ok := f.Value.(pflag.SliceValue); ok {
			_ = sv.Replace(nil)
		} else {
			_ = f.Value.Set(f.DefValue)
		}
		f.Changed = false
	})
	for _, child := range c.Commands() {
		resetFlags(child)
	}
}

func execCLI(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	origIn, origOut, origErr := stdinSrc, stdoutDst, stderrDst
	stdinSrc = strings.NewReader(stdin)
	stdoutDst = &outBuf
	stderrDst = &errBuf
	rootCmd.SetOut(&outBuf)
	rootCmd.SetErr(&errBuf)
	resetFlags(rootCmd)
	rootCmd.SetArgs(args)
	defer func() {
		stdinSrc, stdoutDst, stderrDst = origIn, origOut, origErr
		rootCmd.SetArgs(nil)
	}()
	err := Execute()
	return outBuf.String(), err
}

func TestRootVersionAndTUI(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)

	// Root help & --whoami
	{
		_, err := execCLI(t, "")
		requireNoErr(t, err, "unexpected error")
	}
	out, err := execCLI(t, "", "--whoami")
	requireTrue(t, !(err != nil || !strings.Contains(out, "VoxDroid")), "check failed")
	// Reset persistent flag
	_ = rootCmd.PersistentFlags().Set("whoami", "false")

	// Version
	out, err = execCLI(t, "", "version")
	requireTrue(t, !(err != nil || !strings.Contains(out, "2.0.0")), "check failed")

	// TUI with stubbed program runner (amber + high-contrast)
	origRunTUI := runTUIProgram
	var gotTheme ui.ThemeName
	runTUIProgram = func(m *modelpkg.UIModel, theme ui.ThemeName) error {
		gotTheme = theme
		return nil
	}
	if _, err := execCLI(t, "", "tui", "--theme", "high-contrast"); err != nil || gotTheme != ui.ThemeHighContrast {
		t.Fatalf("tui high-contrast: %v %v", gotTheme, err)
	}
	if _, err := execCLI(t, "", "tui", "--theme", "amber"); err != nil || gotTheme != ui.ThemeAmber {
		t.Fatalf("tui amber: %v %v", gotTheme, err)
	}
	runTUIProgram = origRunTUI

	// withRepo error branch
	origInit := initDBFunc
	initDBFunc = func() (*sql.DB, error) { return nil, errors.New("db down") }
	{
		_, err := execCLI(t, "", "list")
		requireErr(t, err, "expected error")
	}
	initDBFunc = origInit
}

func TestSaveRecordListDescribeManageRun(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)

	// Empty list
	out, err := execCLI(t, "", "list")
	requireTrue(t, !(err != nil || !strings.Contains(out, "No command sets")), "check failed")

	// Whoami unset -> set -> view -> clear -> errors
	out, err = execCLI(t, "", "whoami")
	requireTrue(t, !(err != nil || !strings.Contains(out, "No author")), "check failed")
	{
		_, err := execCLI(t, "", "whoami", "set", "-n", "Vox", "-e", "vox@example.com")
		requireNoErr(t, err, "unexpected error")
	}
	out, err = execCLI(t, "", "whoami")
	requireTrue(t, !(err != nil || !strings.Contains(out, "Vox")), "check failed")
	{
		_, err := execCLI(t, "", "whoami", "set", "-n", "")
		requireErr(t, err, "expected error")
	}

	// Save errors: invalid name, no -c, blank -c
	{
		_, err := execCLI(t, "", "save", "   ", "-c", "echo 1")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "save", "bad")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "save", "blank", "-c", "   ")
		requireErr(t, err, "expected error")
	}

	// Save valid (inherits whoami) & duplicate error
	{
		_, err := execCLI(t, "", "save", "deploy", "-d", "Ship app", "-c", "echo {{env}}")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "save", "deploy", "-c", "echo dup")
		requireErr(t, err, "expected error")
	}

	// Clear whoami
	{
		_, err := execCLI(t, "", "whoami", "clear")
		requireNoErr(t, err, "unexpected error")
	}

	// Record: invalid name, empty input, valid, duplicate
	{
		_, err := execCLI(t, "", "record", "   ")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, ":end\n", "record", "emptyrec")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "echo rec1\n:end\n", "record", "rec1", "-d", "Recorded")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "echo rec2\n:end\n", "record", "rec1")
		requireErr(t, err, "expected error")
	}

	// Tag add/remove & missing set errors
	{
		_, err := execCLI(t, "", "tag", "add", "missing", "ops")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "tag", "add", "deploy", "ops")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "tag", "remove", "missing", "ops")
		requireErr(t, err, "expected error")
	}

	// List: all, by tag, text filter (match & miss), fuzzy filter (match & miss)
	{
		_, err := execCLI(t, "", "list", "--tag", "ops")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "list", "--tag", "", "--filter", "deploy", "--fuzzy=false")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "list", "--filter", "zzz-miss", "--fuzzy=false")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "list", "--filter", "dpy", "--fuzzy=true")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "list", "--filter", "zzz", "--fuzzy=true")
		requireNoErr(t, err, "unexpected error")
	}
	requireTrue(t, !(!fuzzyContains("abc", "")), "check failed")
	// Reset list flags
	_ = listCmd.Flags().Set("tag", "")
	_ = listCmd.Flags().Set("filter", "")
	_ = listCmd.Flags().Set("fuzzy", "false")

	// Describe found & missing
	out, err = execCLI(t, "", "describe", "deploy")
	requireTrue(t, !(err != nil || !strings.Contains(out, "ops")), "check failed")
	{
		_, err := execCLI(t, "", "describe", "missing")
		requireErr(t, err, "expected error")
	}

	// Tag remove
	{
		_, err := execCLI(t, "", "tag", "remove", "deploy", "ops")
		requireNoErr(t, err, "unexpected error")
	}

	// Edit: missing, -c flag, editor callback (ok & err)
	{
		_, err := execCLI(t, "", "edit", "missing", "-c", "echo x")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "edit", "deploy", "-c", "echo {{env}}")
		requireNoErr(t, err, "unexpected error")
	}
	origEd := openEditorFunc
	openEditorFunc = func(_ string) (string, error) { return "", errors.New("ed fail") }
	{
		_, err := execCLI(t, "", "edit", "deploy")
		requireErr(t, err, "expected error")
	}
	openEditorFunc = func(_ string) (string, error) { return "echo {{env}}\n\n", nil }
	{
		_, err := execCLI(t, "", "edit", "deploy")
		requireNoErr(t, err, "unexpected error")
	}
	openEditorFunc = origEd

	// History & rollback
	{
		_, err := execCLI(t, "", "history", "deploy")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "history", "missing")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "rollback", "deploy", "--version", "0")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "rollback", "deploy", "--version", "999")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "rollback", "deploy", "--version", "1")
		requireNoErr(t, err, "unexpected error")
	}

	// Run: bad param, missing set, confirm abort, dry-run, real run with show-stderr & param, dangerous blocked & --force
	{
		_, err := execCLI(t, "", "run", "deploy", "--param", "badparam")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "run", "missing")
		requireErr(t, err, "expected error")
	}
	out, err = execCLI(t, "n\n", "run", "deploy", "--confirm")
	requireTrue(t, !(err != nil || !strings.Contains(out, "aborted")), "check failed")
	{
		_, err := execCLI(t, "", "run", "deploy", "--confirm=false", "--dry-run", "--verbose", "--param", "env=staging")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "run", "deploy", "--dry-run=false", "--show-stderr", "--suppress-command", "--param", "env=prod")
		requireNoErr(t, err, "unexpected error")
	}
	// Dangerous command blocked without --force, allowed with --force --dry-run
	{
		_, err := execCLI(t, "", "save", "danger", "-c", "rm -rf /")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "run", "danger", "--dry-run=true", "--force=false")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "run", "danger", "--dry-run=true", "--force=true")
		requireNoErr(t, err, "unexpected error")
	}
	// Failing command execution
	{
		_, err := execCLI(t, "", "save", "failcmd", "-c", "exit 1")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "run", "failcmd", "--dry-run=false")
		requireErr(t, err, "expected error")
	}

	// Delete: abort, confirm yes, --yes, missing
	out, err = execCLI(t, "n\n", "delete", "danger")
	requireTrue(t, !(err != nil || !strings.Contains(out, "aborted")), "check failed")
	{
		_, err := execCLI(t, "y\n", "delete", "danger")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "delete", "failcmd", "--yes")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "delete", "missing", "--yes")
		requireErr(t, err, "expected error")
	}
}

func TestExportImportInstallUninstallStatus(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	origWD, _ := os.Getwd()
	_ = os.Chdir(tmp)
	defer func() { _ = os.Chdir(origWD) }()

	// Seed a set
	{
		_, err := execCLI(t, "", "save", "s1", "-c", "echo 1")
		requireNoErr(t, err, "unexpected error")
	}

	// Export DB default dst & explicit dst & error
	{
		_, err := execCLI(t, "", "export", "db")
		requireNoErr(t, err, "unexpected error")
	}
	dbDst := filepath.Join(tmp, "backup.db")
	{
		_, err := execCLI(t, "", "export", "db", "--dst", dbDst)
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "export", "db", "--dst", filepath.Join(dbDst, "x.db"))
		requireErr(t, err, "expected error")
	}

	// Export set default dst, explicit dst, missing set error
	{
		_, err := execCLI(t, "", "export", "set", "s1")
		requireNoErr(t, err, "unexpected error")
	}
	setDst := filepath.Join(tmp, "s1-exp.db")
	{
		_, err := execCLI(t, "", "export", "set", "s1", "--dst", setDst)
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "export", "set", "missing", "--dst", setDst)
		requireErr(t, err, "expected error")
	}

	// Import set ok & error
	{
		_, err := execCLI(t, "", "import", "set", setDst, "--on-conflict", "skip")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "import", "set", "/nonexistent/set.db")
		requireErr(t, err, "expected error")
	}

	// Import DB ok & error
	{
		_, err := execCLI(t, "", "import", "db", dbDst, "--overwrite")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "import", "db", "/nonexistent/db.db", "--overwrite")
		requireErr(t, err, "expected error")
	}

	// Install dry-run, real install, error
	srcBin := filepath.Join(tmp, "fakekrnr")
	_ = os.WriteFile(srcBin, []byte("bin"), 0o755)
	binDir := filepath.Join(tmp, "bin")
	{
		_, err := execCLI(t, "", "install", "--from", srcBin, "--path", binDir, "--dry-run")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "install", "--from", srcBin, "--path", binDir, "--dry-run=false")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "install", "--from", "/nonexistent/bin", "--path", binDir, "--dry-run=false")
		requireErr(t, err, "expected error")
	}

	// Status
	{
		_, err := execCLI(t, "", "status")
		requireNoErr(t, err, "unexpected error")
	}

	// Uninstall: dry-run, abort, --yes
	{
		_, err := execCLI(t, "", "uninstall", "--dry-run")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "n\n", "uninstall", "--dry-run=false", "--yes=false")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "uninstall", "--dry-run=false", "--yes=true")
		requireNoErr(t, err, "unexpected error")
	}
	_ = db.InitDB
	_ = install.Options{}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("stdin fail") }

func TestCmdAllRemainingErrorBranches(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)

	// 1. Default runTUIProgram + tuiProgramOpts
	_ = tuiProgramOpts()
	origOpts := tuiProgramOpts
	tuiProgramOpts = func() []tea.ProgramOption {
		return []tea.ProgramOption{tea.WithInput(strings.NewReader("q")), tea.WithOutput(bytes.NewBuffer(nil))}
	}
	{
		_, err := execCLI(t, "", "tui")
		requireNoErr(t, err, "unexpected error")
	}
	tuiProgramOpts = origOpts

	// 2. Default openEditorFunc: createTemp error, editor error, success
	origCT := createTempFile
	createTempFile = func(_, _ string) (*os.File, error) { return nil, errors.New("tmp fail") }
	{
		_, err := openEditorFunc("echo 1")
		requireErr(t, err, "expected error")
	}
	createTempFile = origCT

	t.Setenv("EDITOR", "/nonexistent/editor-bin")
	{
		_, err := openEditorFunc("echo 1")
		requireErr(t, err, "expected error")
	}
	if runtime.GOOS == "windows" {
		t.Setenv("EDITOR", "cmd /c exit 0")
	} else {
		t.Setenv("EDITOR", "true")
	}
	if got, err := openEditorFunc("echo 1\n"); err != nil || !strings.Contains(got, "echo 1") {
		t.Fatalf("openEditorFunc noop: %q %v", got, err)
	}
	{
		_, err := execCLI(t, "", "tui", "--theme", "invalid-theme")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "install", "--user", "--system")
		requireErr(t, err, "expected error")
	}

	// 3. Record stdin read error
	origIn := stdinSrc
	stdinSrc = failingReader{}
	rootCmd.SetArgs([]string{"record", "badread"})
	resetFlags(rootCmd)
	requireErr(t, Execute(), "expected error")
	stdinSrc = origIn

	// 4. Closed DB error branches across browse, manage, run
	{
		_, err := execCLI(t, "", "save", "tagged", "-c", "echo 1")
		requireNoErr(t, err, "unexpected error")
	}
	{
		_, err := execCLI(t, "", "tag", "add", "tagged", "ci")
		requireNoErr(t, err, "unexpected error")
	}
	// List showing tagSuffix
	out, err := execCLI(t, "", "list")
	requireTrue(t, !(err != nil || !strings.Contains(out, "#ci")), "check failed")

	origInit := initDBFunc
	initDBFunc = func() (*sql.DB, error) {
		c, err := db.InitDB()
		if err != nil {
			return nil, err
		}
		_ = c.Close()
		return c, nil
	}
	for _, args := range [][]string{
		{"list"},
		{"describe", "tagged"},
		{"run", "tagged"},
		{"edit", "tagged", "-c", "echo 2"},
		{"delete", "tagged", "--yes"},
		{"tag", "add", "tagged", "x"},
		{"tag", "remove", "tagged", "x"},
		{"history", "tagged"},
	} {
		if _, err := execCLI(t, "", args...); err == nil {
			t.Fatalf("expected closed-DB error for %v", args)
		}
	}
	initDBFunc = origInit

	// 5. Partial-schema DB to hit ReplaceCommands, AddTagToCommandSet, RemoveTagFromCommandSet errors after GetCommandSet succeeds
	conn, err := db.InitDB()
	requireNoErr(t, err, "unexpected error")
	// Drop commands and command_set_tags to make mutations fail after GetCommandSet lookup
	origInit2 := initDBFunc
	initDBFunc = func() (*sql.DB, error) {
		c, _ := db.InitDB()
		_, _ = c.Exec("CREATE TEMP TRIGGER block_tag_ins BEFORE INSERT ON command_set_tags BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
		_, _ = c.Exec("CREATE TEMP TRIGGER block_tag_del BEFORE DELETE ON command_set_tags BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
		_, _ = c.Exec("CREATE TEMP TRIGGER block_cmd_del BEFORE DELETE ON commands BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
		return c, nil
	}
	{
		_, err := execCLI(t, "", "edit", "tagged", "-c", "echo 2")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "tag", "add", "tagged", "newtag")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "tag", "remove", "tagged", "ci")
		requireErr(t, err, "expected error")
	}
	initDBFunc = origInit2
	_ = conn.Close()

	// 6. io_system.go error branches: uninstall, planUninstall, status, whoami get/set/clear
	origPU, origU, origS := planUninstallFunc, uninstallFunc, getStatusFunc
	planUninstallFunc = func() ([]string, error) { return nil, errors.New("pu fail") }
	uninstallFunc = func(bool) ([]string, error) { return nil, errors.New("u fail") }
	getStatusFunc = func() (*install.Status, error) { return nil, errors.New("s fail") }
	{
		_, err := execCLI(t, "", "uninstall", "--dry-run")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "uninstall", "--yes")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "status")
		requireErr(t, err, "expected error")
	}
	planUninstallFunc, uninstallFunc, getStatusFunc = origPU, origU, origS

	// Whoami errors: make profile.json a non-empty directory so GetProfile, SetProfile, ClearProfile all fail
	profDir := filepath.Join(tmp, "whoami.json")
	_ = os.RemoveAll(profDir)
	_ = os.MkdirAll(filepath.Join(profDir, "sub"), 0o755)
	{
		_, err := execCLI(t, "", "whoami")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "whoami", "set", "-n", "Vox")
		requireErr(t, err, "expected error")
	}
	{
		_, err := execCLI(t, "", "whoami", "clear")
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
