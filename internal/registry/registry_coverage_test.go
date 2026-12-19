package registry

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/VoxDroid/krnr/internal/config"
	dbpkg "github.com/VoxDroid/krnr/internal/db"
)

func openTestRepo(t *testing.T) (*sql.DB, *Repository) {
	t.Helper()
	t.Setenv(config.EnvKRNRHome, t.TempDir())
	conn, err := dbpkg.InitDB()
	requireNoErr(t, err, "unexpected error")
	t.Cleanup(func() { _ = conn.Close() })
	return conn, NewRepository(conn)
}

func TestRepositoryCloseAndUpdatesAndVersions(t *testing.T) {
	// Close nil db is no-op
	requireNoErr(t, NewRepository(nil).Close(), "unexpected error")

	conn, repo := openTestRepo(t)
	desc := "initial desc"
	id, err := repo.CreateCommandSet("alpha", &desc, nil, nil, []string{"echo 1"})
	requireNoErr(t, err, "unexpected error")
	id2, err := repo.CreateCommandSet("beta", nil, nil, nil, []string{"echo 2"})
	requireNoErr(t, err, "unexpected error")

	// UpdateCommandSet happy path (with blank tag skipped + real tag)
	desc2 := "updated desc"
	_ = repo.ReplaceCommands(id, []string{"  ", "echo 1"})
	requireNoErr(t, repo.UpdateCommandSet(id, "alpha-v2", &desc2, nil, nil, []string{"", "ops", "ci"}), "unexpected error")
	// UpdateCommandSet validation & duplicate name errors
	requireErr(t, repo.UpdateCommandSet(id, "   ", nil, nil, nil, nil), "expected error")
	requireErr(t, repo.UpdateCommandSet(id, "beta", nil, nil, nil, nil), "expected error")
	// UpdateCommandSetAndReplaceCommands validation & duplicate name errors
	requireErr(t, repo.UpdateCommandSetAndReplaceCommands(id, "  ", nil, nil, nil, nil, nil), "expected error")
	requireErr(t, repo.UpdateCommandSetAndReplaceCommands(id, "beta", nil, nil, nil, nil, nil), "expected error")

	// FuzzySearchCommandSets matching description, command, tag, and non-match
	requireNoErr(t, repo.AddTagToCommandSet(id2, "specialtag"), "unexpected error")
	res, err := repo.FuzzySearchCommandSets("updated desc")
	requireTrue(t, !(err != nil || len(res) != 1), "check failed")
	res, err = repo.FuzzySearchCommandSets("echo 2")
	requireTrue(t, !(err != nil || len(res) != 1), "check failed")
	res, err = repo.FuzzySearchCommandSets("specialtag")
	requireTrue(t, !(err != nil || len(res) != 1), "check failed")
	res, err = repo.FuzzySearchCommandSets("zzz-nomatch-zzz")
	requireTrue(t, !(err != nil || len(res) != 0), "check failed")

	// DeleteVersionByName happy + error paths
	requireErr(t, repo.DeleteVersionByName("nonexistent", 1), "expected error")
	requireErr(t, repo.DeleteVersionByName("alpha-v2", 999), "expected error")
	requireNoErr(t, repo.DeleteVersionByName("alpha-v2", 1), "unexpected error")

	// ListVersionsByName missing returns nil, nil
	if vs, err := repo.ListVersionsByName("missing"); err != nil || vs != nil {
		t.Fatalf("expected nil, nil for missing versions, got %v, %v", vs, err)
	}
	// GetVersion missing returns nil, nil
	if v, err := repo.GetVersion(id, 999); err != nil || v != nil {
		t.Fatalf("expected nil, nil for missing version, got %v, %v", v, err)
	}
	// ApplyVersionByName missing set and missing version
	requireErr(t, repo.ApplyVersionByName("missing", 1), "expected error")
	requireErr(t, repo.ApplyVersionByName("alpha-v2", 999), "expected error")

	// RemoveTagFromCommandSet missing tag returns nil; AddTag empty returns error
	requireNoErr(t, repo.RemoveTagFromCommandSet(id, "nonexistent-tag"), "unexpected error")
	requireErr(t, repo.AddTagToCommandSet(id, "   "), "expected error")
	// DeleteCommandSet missing name returns nil
	requireNoErr(t, repo.DeleteCommandSet("no-such-set"), "unexpected error")

	// Corrupt version JSON triggers unmarshal error in ListVersions and GetVersion
	_, _ = conn.Exec("UPDATE command_set_versions SET commands = '{bad' WHERE command_set_id = ? AND version = 2", id)
	{
		_, err := repo.ListVersions(id)
		requireErr(t, err, "expected error")
	}
	{
		_, err := repo.GetVersion(id, 2)
		requireErr(t, err, "expected error")
	}
	requireErr(t, repo.ApplyVersionByName("alpha-v2", 2), "expected error")

	// Close real DB
	requireNoErr(t, repo.Close(), "unexpected error")
}

func TestRepositoryDBErrorBranches(t *testing.T) {
	// Closed DB exercises Begin/Query/Exec error branches across all Repository methods
	closedConn, err := sql.Open("sqlite", ":memory:")
	requireNoErr(t, err, "unexpected error")
	_ = closedConn.Close()
	r := NewRepository(closedConn)

	{
		_, err := r.CreateCommandSet("a", nil, nil, nil, []string{"echo 1"})
		requireErr(t, err, "expected error")
	}
	{
		_, err := r.AddCommand(1, 1, "echo")
		requireErr(t, err, "expected error")
	}
	{
		_, err := r.GetCommandSetByName("a")
		requireErr(t, err, "expected error")
	}
	{
		_, err := r.ListCommandSets()
		requireErr(t, err, "expected error")
	}
	requireErr(t, r.UpdateCommandSet(1, "a", nil, nil, nil, nil), "expected error")
	requireErr(t, r.UpdateCommandSetAndReplaceCommands(1, "a", nil, nil, nil, nil, nil), "expected error")
	requireErr(t, r.DeleteCommandSet("a"), "expected error")
	requireErr(t, r.ReplaceCommands(1, []string{"echo"}), "expected error")
	requireErr(t, r.AddTagToCommandSet(1, "t"), "expected error")
	requireErr(t, r.RemoveTagFromCommandSet(1, "t"), "expected error")
	{
		_, err := r.ListTagsForCommandSet(1)
		requireErr(t, err, "expected error")
	}
	{
		_, err := r.ListCommandSetsByTag("t")
		requireErr(t, err, "expected error")
	}
	{
		_, err := r.SearchCommandSets("q")
		requireErr(t, err, "expected error")
	}
	{
		_, err := r.FuzzySearchCommandSets("q")
		requireErr(t, err, "expected error")
	}
	requireErr(t, r.RecordVersion(1, nil, nil, nil, []string{"x"}, "create"), "expected error")
	{
		_, err := r.ListVersions(1)
		requireErr(t, err, "expected error")
	}
	{
		_, err := r.ListVersionsByName("a")
		requireErr(t, err, "expected error")
	}
	{
		_, err := r.GetVersion(1, 1)
		requireErr(t, err, "expected error")
	}
	requireErr(t, r.DeleteVersionByName("a", 1), "expected error")
	requireErr(t, r.ApplyVersionByName("a", 1), "expected error")
}

func TestRepositoryTriggerAndTableDropErrors(t *testing.T) {
	// Exercise inner transaction error paths using targeted SQLite triggers / missing tables
	conn, repo := openTestRepo(t)
	id, err := repo.CreateCommandSet("base", nil, nil, nil, []string{"echo 1"})
	requireNoErr(t, err, "unexpected error")

	// Trigger on command_set_versions INSERT
	_, _ = conn.Exec("CREATE TRIGGER block_ver_ins BEFORE INSERT ON command_set_versions BEGIN SELECT RAISE(ABORT, 'no ver'); END;")
	{
		_, err := repo.CreateCommandSet("vfail", nil, nil, nil, []string{"echo 1"})
		requireErr(t, err, "expected error")
	}
	requireErr(t, repo.RecordVersion(id, nil, nil, nil, []string{"x"}, "update"), "expected error")
	requireErr(t, repo.ReplaceCommands(id, []string{"echo 2"}), "expected error")
	requireErr(t, repo.UpdateCommandSet(id, "base", nil, nil, nil, nil), "expected error")
	requireErr(t, repo.UpdateCommandSetAndReplaceCommands(id, "base", nil, nil, nil, nil, []string{"echo 2"}), "expected error")
	requireErr(t, repo.ApplyVersionByName("base", 1), "expected error")
	_, _ = conn.Exec("DROP TRIGGER block_ver_ins;")

	// Trigger on command_set_versions DELETE
	_, _ = conn.Exec("CREATE TRIGGER block_ver_del BEFORE DELETE ON command_set_versions BEGIN SELECT RAISE(ABORT, 'no del'); END;")
	requireErr(t, repo.DeleteVersionByName("base", 1), "expected error")
	requireErr(t, repo.DeleteCommandSet("base"), "expected error")
	_, _ = conn.Exec("DROP TRIGGER block_ver_del;")

	// Trigger on commands INSERT and DELETE
	_, _ = conn.Exec("CREATE TRIGGER block_cmd_ins BEFORE INSERT ON commands BEGIN SELECT RAISE(ABORT, 'no cmd'); END;")
	{
		_, err := repo.CreateCommandSet("cfail", nil, nil, nil, []string{"echo 1"})
		requireErr(t, err, "expected error")
	}
	requireErr(t, repo.ReplaceCommands(id, []string{"echo 2"}), "expected error")
	requireErr(t, repo.ApplyVersionByName("base", 1), "expected error")
	_, _ = conn.Exec("DROP TRIGGER block_cmd_ins;")

	_, _ = conn.Exec("CREATE TRIGGER block_cmd_del BEFORE DELETE ON commands BEGIN SELECT RAISE(ABORT, 'no cmd del'); END;")
	requireErr(t, repo.ReplaceCommands(id, []string{"echo 2"}), "expected error")
	requireErr(t, repo.UpdateCommandSetAndReplaceCommands(id, "base", nil, nil, nil, nil, []string{"echo 2"}), "expected error")
	_, _ = conn.Exec("DROP TRIGGER block_cmd_del;")

	// Trigger on command_sets INSERT and UPDATE
	_, _ = conn.Exec("CREATE TRIGGER block_cs_ins BEFORE INSERT ON command_sets BEGIN SELECT RAISE(ABORT, 'no cs'); END;")
	{
		_, err := repo.CreateCommandSet("csfail", nil, nil, nil, nil)
		requireErr(t, err, "expected error")
	}
	_, _ = conn.Exec("DROP TRIGGER block_cs_ins;")

	_, _ = conn.Exec("CREATE TRIGGER block_cs_upd BEFORE UPDATE ON command_sets BEGIN SELECT RAISE(ABORT, 'no upd'); END;")
	requireErr(t, repo.UpdateCommandSet(id, "base", nil, nil, nil, nil), "expected error")
	_, _ = conn.Exec("DROP TRIGGER block_cs_upd;")

	// Trigger on command_set_tags DELETE (add a tag first so DELETE matches a row)
	_ = repo.AddTagToCommandSet(id, "t1")
	_, _ = conn.Exec("CREATE TRIGGER block_tag_del BEFORE DELETE ON command_set_tags BEGIN SELECT RAISE(ABORT, 'no tag del'); END;")
	requireErr(t, repo.UpdateCommandSet(id, "base", nil, nil, nil, nil), "expected error")
	_, _ = conn.Exec("DROP TRIGGER block_tag_del;")

	// Missing tags table triggers attachTags / AddTagToCommandSet / RemoveTagFromCommandSet errors
	_, _ = conn.Exec("DROP TABLE command_set_tags; DROP TABLE tags;")
	{
		_, err := repo.GetCommandSetByName("base")
		requireErr(t, err, "expected error")
	}
	requireErr(t, repo.AddTagToCommandSet(id, "t"), "expected error")
	requireErr(t, repo.RemoveTagFromCommandSet(id, "t"), "expected error")

	// Missing commands table triggers GetCommandSetByName & readCommandsTx & FuzzySearch continue branch
	_, _ = conn.Exec("DROP TABLE commands;")
	{
		_, err := repo.GetCommandSetByName("base")
		requireErr(t, err, "expected error")
	}
	if res, err := repo.FuzzySearchCommandSets("base"); err != nil || len(res) != 0 {
		t.Fatalf("expected FuzzySearchCommandSets to skip unreadable set, got %v, %v", res, err)
	}
	requireErr(t, repo.UpdateCommandSet(id, "base", nil, nil, nil, nil), "expected error")

	// Missing command_sets table triggers createCommandSetTx count query error
	_, _ = conn.Exec("DROP TABLE command_set_versions; DROP TABLE command_sets;")
	{
		_, err := repo.CreateCommandSet("x", nil, nil, nil, nil)
		requireErr(t, err, "expected error")
	}
	requireErr(t, repo.DeleteCommandSet("base"), "expected error")
}

func TestApplyVersionByNameBeginError(t *testing.T) {
	_, repo := openTestRepo(t)
	{
		_, err := repo.CreateCommandSet("rb-err", nil, nil, nil, []string{"echo 1"})
		requireNoErr(t, err, "unexpected error")
	}
	orig := beginTx
	t.Cleanup(func() { beginTx = orig })
	beginTx = func(*sql.DB) (*sql.Tx, error) { return nil, errors.New("begin fail") }
	requireErr(t, repo.ApplyVersionByName("rb-err", 1), "expected error")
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
