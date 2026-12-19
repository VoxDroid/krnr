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
	if _, err := execCLI(t, ""); err != nil {
		t.Fatalf("root help: %v", err)
	}
	out, err := execCLI(t, "", "--whoami")
	if err != nil || !strings.Contains(out, "VoxDroid") {
		t.Fatalf("--whoami: %q %v", out, err)
	}
	// Reset persistent flag
	_ = rootCmd.PersistentFlags().Set("whoami", "false")

	// Version
	out, err = execCLI(t, "", "version")
	if err != nil || !strings.Contains(out, "2.0.0") {
		t.Fatalf("version: %q %v", out, err)
	}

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
	if _, err := execCLI(t, "", "list"); err == nil {
		t.Fatal("expected db error")
	}
	initDBFunc = origInit
}

func TestSaveRecordListDescribeManageRun(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)

	// Empty list
	out, err := execCLI(t, "", "list")
	if err != nil || !strings.Contains(out, "No command sets") {
		t.Fatalf("empty list: %q %v", out, err)
	}

	// Whoami unset -> set -> view -> clear -> errors
	out, err = execCLI(t, "", "whoami")
	if err != nil || !strings.Contains(out, "No author") {
		t.Fatalf("whoami empty: %q %v", out, err)
	}
	if _, err := execCLI(t, "", "whoami", "set", "-n", "Vox", "-e", "vox@example.com"); err != nil {
		t.Fatalf("whoami set: %v", err)
	}
	out, err = execCLI(t, "", "whoami")
	if err != nil || !strings.Contains(out, "Vox") {
		t.Fatalf("whoami get: %q %v", out, err)
	}
	if _, err := execCLI(t, "", "whoami", "set", "-n", ""); err == nil {
		t.Fatal("expected empty name error")
	}

	// Save errors: invalid name, no -c, blank -c
	if _, err := execCLI(t, "", "save", "   ", "-c", "echo 1"); err == nil {
		t.Fatal("expected invalid name error")
	}
	if _, err := execCLI(t, "", "save", "bad"); err == nil {
		t.Fatal("expected missing -c error")
	}
	if _, err := execCLI(t, "", "save", "blank", "-c", "   "); err == nil {
		t.Fatal("expected blank command error")
	}

	// Save valid (inherits whoami) & duplicate error
	if _, err := execCLI(t, "", "save", "deploy", "-d", "Ship app", "-c", "echo {{env}}"); err != nil {
		t.Fatalf("save deploy: %v", err)
	}
	if _, err := execCLI(t, "", "save", "deploy", "-c", "echo dup"); err == nil {
		t.Fatal("expected duplicate save error")
	}

	// Clear whoami
	if _, err := execCLI(t, "", "whoami", "clear"); err != nil {
		t.Fatalf("whoami clear: %v", err)
	}

	// Record: invalid name, empty input, valid, duplicate
	if _, err := execCLI(t, "", "record", "   "); err == nil {
		t.Fatal("expected invalid record name")
	}
	if _, err := execCLI(t, ":end\n", "record", "emptyrec"); err == nil {
		t.Fatal("expected no commands recorded error")
	}
	if _, err := execCLI(t, "echo rec1\n:end\n", "record", "rec1", "-d", "Recorded"); err != nil {
		t.Fatalf("record valid: %v", err)
	}
	if _, err := execCLI(t, "echo rec2\n:end\n", "record", "rec1"); err == nil {
		t.Fatal("expected duplicate record error")
	}

	// Tag add/remove & missing set errors
	if _, err := execCLI(t, "", "tag", "add", "missing", "ops"); err == nil {
		t.Fatal("expected missing set")
	}
	if _, err := execCLI(t, "", "tag", "add", "deploy", "ops"); err != nil {
		t.Fatalf("tag add: %v", err)
	}
	if _, err := execCLI(t, "", "tag", "remove", "missing", "ops"); err == nil {
		t.Fatal("expected missing set")
	}

	// List: all, by tag, text filter (match & miss), fuzzy filter (match & miss)
	if _, err := execCLI(t, "", "list", "--tag", "ops"); err != nil {
		t.Fatalf("list tag: %v", err)
	}
	if _, err := execCLI(t, "", "list", "--tag", "", "--filter", "deploy", "--fuzzy=false"); err != nil {
		t.Fatalf("list filter: %v", err)
	}
	if _, err := execCLI(t, "", "list", "--filter", "zzz-miss", "--fuzzy=false"); err != nil {
		t.Fatalf("list filter miss: %v", err)
	}
	if _, err := execCLI(t, "", "list", "--filter", "dpy", "--fuzzy=true"); err != nil {
		t.Fatalf("list fuzzy match: %v", err)
	}
	if _, err := execCLI(t, "", "list", "--filter", "zzz", "--fuzzy=true"); err != nil {
		t.Fatalf("list fuzzy miss: %v", err)
	}
	if !fuzzyContains("abc", "") {
		t.Fatal("fuzzyContains empty needle")
	}
	// Reset list flags
	_ = listCmd.Flags().Set("tag", "")
	_ = listCmd.Flags().Set("filter", "")
	_ = listCmd.Flags().Set("fuzzy", "false")

	// Describe found & missing
	out, err = execCLI(t, "", "describe", "deploy")
	if err != nil || !strings.Contains(out, "ops") {
		t.Fatalf("describe: %q %v", out, err)
	}
	if _, err := execCLI(t, "", "describe", "missing"); err == nil {
		t.Fatal("expected missing describe")
	}

	// Tag remove
	if _, err := execCLI(t, "", "tag", "remove", "deploy", "ops"); err != nil {
		t.Fatalf("tag remove: %v", err)
	}

	// Edit: missing, -c flag, editor callback (ok & err)
	if _, err := execCLI(t, "", "edit", "missing", "-c", "echo x"); err == nil {
		t.Fatal("expected missing edit")
	}
	if _, err := execCLI(t, "", "edit", "deploy", "-c", "echo {{env}}"); err != nil {
		t.Fatalf("edit -c: %v", err)
	}
	origEd := openEditorFunc
	openEditorFunc = func(_ string) (string, error) { return "", errors.New("ed fail") }
	if _, err := execCLI(t, "", "edit", "deploy"); err == nil {
		t.Fatal("expected editor error")
	}
	openEditorFunc = func(_ string) (string, error) { return "echo {{env}}\n\n", nil }
	if _, err := execCLI(t, "", "edit", "deploy"); err != nil {
		t.Fatalf("edit via editor: %v", err)
	}
	openEditorFunc = origEd

	// History & rollback
	if _, err := execCLI(t, "", "history", "deploy"); err != nil {
		t.Fatalf("history: %v", err)
	}
	if _, err := execCLI(t, "", "history", "missing"); err == nil {
		t.Fatal("expected missing history error")
	}
	if _, err := execCLI(t, "", "rollback", "deploy", "--version", "0"); err == nil {
		t.Fatal("expected version <= 0 error")
	}
	if _, err := execCLI(t, "", "rollback", "deploy", "--version", "999"); err == nil {
		t.Fatal("expected missing version error")
	}
	if _, err := execCLI(t, "", "rollback", "deploy", "--version", "1"); err != nil {
		t.Fatalf("rollback v1: %v", err)
	}

	// Run: bad param, missing set, confirm abort, dry-run, real run with show-stderr & param, dangerous blocked & --force
	if _, err := execCLI(t, "", "run", "deploy", "--param", "badparam"); err == nil {
		t.Fatal("expected bad param error")
	}
	if _, err := execCLI(t, "", "run", "missing"); err == nil {
		t.Fatal("expected missing run error")
	}
	out, err = execCLI(t, "n\n", "run", "deploy", "--confirm")
	if err != nil || !strings.Contains(out, "aborted") {
		t.Fatalf("run confirm abort: %q %v", out, err)
	}
	if _, err := execCLI(t, "", "run", "deploy", "--confirm=false", "--dry-run", "--verbose", "--param", "env=staging"); err != nil {
		t.Fatalf("run dry-run: %v", err)
	}
	if _, err := execCLI(t, "", "run", "deploy", "--dry-run=false", "--show-stderr", "--suppress-command", "--param", "env=prod"); err != nil {
		t.Fatalf("run real: %v", err)
	}
	// Dangerous command blocked without --force, allowed with --force --dry-run
	if _, err := execCLI(t, "", "save", "danger", "-c", "rm -rf /"); err != nil {
		t.Fatal(err)
	}
	if _, err := execCLI(t, "", "run", "danger", "--dry-run=true", "--force=false"); err == nil {
		t.Fatal("expected dangerous command blocked")
	}
	if _, err := execCLI(t, "", "run", "danger", "--dry-run=true", "--force=true"); err != nil {
		t.Fatalf("expected --force override: %v", err)
	}
	// Failing command execution
	if _, err := execCLI(t, "", "save", "failcmd", "-c", "exit 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := execCLI(t, "", "run", "failcmd", "--dry-run=false"); err == nil {
		t.Fatal("expected exit 1 error")
	}

	// Delete: abort, confirm yes, --yes, missing
	out, err = execCLI(t, "n\n", "delete", "danger")
	if err != nil || !strings.Contains(out, "aborted") {
		t.Fatalf("delete abort: %q %v", out, err)
	}
	if _, err := execCLI(t, "y\n", "delete", "danger"); err != nil {
		t.Fatalf("delete confirm yes: %v", err)
	}
	if _, err := execCLI(t, "", "delete", "failcmd", "--yes"); err != nil {
		t.Fatalf("delete --yes: %v", err)
	}
	if _, err := execCLI(t, "", "delete", "missing", "--yes"); err != nil {
		t.Fatalf("delete missing: %v", err)
	}
}

func TestExportImportInstallUninstallStatus(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("KRNR_HOME", tmp)
	origWD, _ := os.Getwd()
	_ = os.Chdir(tmp)
	defer func() { _ = os.Chdir(origWD) }()

	// Seed a set
	if _, err := execCLI(t, "", "save", "s1", "-c", "echo 1"); err != nil {
		t.Fatal(err)
	}

	// Export DB default dst & explicit dst & error
	if _, err := execCLI(t, "", "export", "db"); err != nil {
		t.Fatalf("export db default: %v", err)
	}
	dbDst := filepath.Join(tmp, "backup.db")
	if _, err := execCLI(t, "", "export", "db", "--dst", dbDst); err != nil {
		t.Fatalf("export db explicit: %v", err)
	}
	if _, err := execCLI(t, "", "export", "db", "--dst", filepath.Join(dbDst, "x.db")); err == nil {
		t.Fatal("expected export db error")
	}

	// Export set default dst, explicit dst, missing set error
	if _, err := execCLI(t, "", "export", "set", "s1"); err != nil {
		t.Fatalf("export set default: %v", err)
	}
	setDst := filepath.Join(tmp, "s1-exp.db")
	if _, err := execCLI(t, "", "export", "set", "s1", "--dst", setDst); err != nil {
		t.Fatalf("export set explicit: %v", err)
	}
	if _, err := execCLI(t, "", "export", "set", "missing", "--dst", setDst); err == nil {
		t.Fatal("expected export missing set error")
	}

	// Import set ok & error
	if _, err := execCLI(t, "", "import", "set", setDst, "--on-conflict", "skip"); err != nil {
		t.Fatalf("import set: %v", err)
	}
	if _, err := execCLI(t, "", "import", "set", "/nonexistent/set.db"); err == nil {
		t.Fatal("expected import set error")
	}

	// Import DB ok & error
	if _, err := execCLI(t, "", "import", "db", dbDst, "--overwrite"); err != nil {
		t.Fatalf("import db: %v", err)
	}
	if _, err := execCLI(t, "", "import", "db", "/nonexistent/db.db", "--overwrite"); err == nil {
		t.Fatal("expected import db error")
	}

	// Install dry-run, real install, error
	srcBin := filepath.Join(tmp, "fakekrnr")
	_ = os.WriteFile(srcBin, []byte("bin"), 0o755)
	binDir := filepath.Join(tmp, "bin")
	if _, err := execCLI(t, "", "install", "--from", srcBin, "--path", binDir, "--dry-run"); err != nil {
		t.Fatalf("install dry-run: %v", err)
	}
	if _, err := execCLI(t, "", "install", "--from", srcBin, "--path", binDir, "--dry-run=false"); err != nil {
		t.Fatalf("install real: %v", err)
	}
	if _, err := execCLI(t, "", "install", "--from", "/nonexistent/bin", "--path", binDir, "--dry-run=false"); err == nil {
		t.Fatal("expected install error")
	}

	// Status
	if _, err := execCLI(t, "", "status"); err != nil {
		t.Fatalf("status: %v", err)
	}

	// Uninstall: dry-run, abort, --yes
	if _, err := execCLI(t, "", "uninstall", "--dry-run"); err != nil {
		t.Fatalf("uninstall dry-run: %v", err)
	}
	if _, err := execCLI(t, "n\n", "uninstall", "--dry-run=false", "--yes=false"); err != nil {
		t.Fatalf("uninstall abort: %v", err)
	}
	if _, err := execCLI(t, "", "uninstall", "--dry-run=false", "--yes=true"); err != nil {
		t.Fatalf("uninstall yes: %v", err)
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
	if _, err := execCLI(t, "", "tui"); err != nil {
		t.Fatalf("default runTUIProgram: %v", err)
	}
	tuiProgramOpts = origOpts

	// 2. Default openEditorFunc: createTemp error, editor error, success
	origCT := createTempFile
	createTempFile = func(_, _ string) (*os.File, error) { return nil, errors.New("tmp fail") }
	if _, err := openEditorFunc("echo 1"); err == nil {
		t.Fatal("expected createTemp error")
	}
	createTempFile = origCT

	t.Setenv("EDITOR", "/nonexistent/editor-bin")
	if _, err := openEditorFunc("echo 1"); err == nil {
		t.Fatal("expected editor error")
	}
	if runtime.GOOS == "windows" {
		t.Setenv("EDITOR", "cmd /c exit 0")
	} else {
		t.Setenv("EDITOR", "true")
	}
	if got, err := openEditorFunc("echo 1\n"); err != nil || !strings.Contains(got, "echo 1") {
		t.Fatalf("openEditorFunc noop: %q %v", got, err)
	}
	if _, err := execCLI(t, "", "tui", "--theme", "invalid-theme"); err == nil {
		t.Fatal("expected invalid theme error")
	}
	if _, err := execCLI(t, "", "install", "--user", "--system"); err == nil {
		t.Fatal("expected conflicting install flags error")
	}

	// 3. Record stdin read error
	origIn := stdinSrc
	stdinSrc = failingReader{}
	rootCmd.SetArgs([]string{"record", "badread"})
	resetFlags(rootCmd)
	if err := Execute(); err == nil {
		t.Fatal("expected record read error")
	}
	stdinSrc = origIn

	// 4. Closed DB error branches across browse, manage, run
	if _, err := execCLI(t, "", "save", "tagged", "-c", "echo 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := execCLI(t, "", "tag", "add", "tagged", "ci"); err != nil {
		t.Fatal(err)
	}
	// List showing tagSuffix
	out, err := execCLI(t, "", "list")
	if err != nil || !strings.Contains(out, "#ci") {
		t.Fatalf("list with tags: %q %v", out, err)
	}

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
	if err != nil {
		t.Fatal(err)
	}
	// Drop commands and command_set_tags to make mutations fail after GetCommandSet lookup
	origInit2 := initDBFunc
	initDBFunc = func() (*sql.DB, error) {
		c, _ := db.InitDB()
		_, _ = c.Exec("CREATE TEMP TRIGGER block_tag_ins BEFORE INSERT ON command_set_tags BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
		_, _ = c.Exec("CREATE TEMP TRIGGER block_tag_del BEFORE DELETE ON command_set_tags BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
		_, _ = c.Exec("CREATE TEMP TRIGGER block_cmd_del BEFORE DELETE ON commands BEGIN SELECT RAISE(ABORT, 'blocked'); END;")
		return c, nil
	}
	if _, err := execCLI(t, "", "edit", "tagged", "-c", "echo 2"); err == nil {
		t.Fatal("expected ReplaceCommands trigger error")
	}
	if _, err := execCLI(t, "", "tag", "add", "tagged", "newtag"); err == nil {
		t.Fatal("expected AddTag trigger error")
	}
	if _, err := execCLI(t, "", "tag", "remove", "tagged", "ci"); err == nil {
		t.Fatal("expected RemoveTag trigger error")
	}
	initDBFunc = origInit2
	_ = conn.Close()

	// 6. io_system.go error branches: uninstall, planUninstall, status, whoami get/set/clear
	origPU, origU, origS := planUninstallFunc, uninstallFunc, getStatusFunc
	planUninstallFunc = func() ([]string, error) { return nil, errors.New("pu fail") }
	uninstallFunc = func(bool) ([]string, error) { return nil, errors.New("u fail") }
	getStatusFunc = func() (*install.Status, error) { return nil, errors.New("s fail") }
	if _, err := execCLI(t, "", "uninstall", "--dry-run"); err == nil {
		t.Fatal("expected planUninstall error")
	}
	if _, err := execCLI(t, "", "uninstall", "--yes"); err == nil {
		t.Fatal("expected uninstall error")
	}
	if _, err := execCLI(t, "", "status"); err == nil {
		t.Fatal("expected status error")
	}
	planUninstallFunc, uninstallFunc, getStatusFunc = origPU, origU, origS

	// Whoami errors: make profile.json a non-empty directory so GetProfile, SetProfile, ClearProfile all fail
	profDir := filepath.Join(tmp, "whoami.json")
	_ = os.RemoveAll(profDir)
	_ = os.MkdirAll(filepath.Join(profDir, "sub"), 0o755)
	if _, err := execCLI(t, "", "whoami"); err == nil {
		t.Fatal("expected whoami get error")
	}
	if _, err := execCLI(t, "", "whoami", "set", "-n", "Vox"); err == nil {
		t.Fatal("expected whoami set error")
	}
	if _, err := execCLI(t, "", "whoami", "clear"); err == nil {
		t.Fatal("expected whoami clear error")
	}
}
