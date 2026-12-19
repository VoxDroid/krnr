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
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, NewRepository(conn)
}

func TestRepositoryCloseAndUpdatesAndVersions(t *testing.T) {
	// Close nil db is no-op
	if err := NewRepository(nil).Close(); err != nil {
		t.Fatalf("nil close failed: %v", err)
	}

	conn, repo := openTestRepo(t)
	desc := "initial desc"
	id, err := repo.CreateCommandSet("alpha", &desc, nil, nil, []string{"echo 1"})
	if err != nil {
		t.Fatal(err)
	}
	id2, err := repo.CreateCommandSet("beta", nil, nil, nil, []string{"echo 2"})
	if err != nil {
		t.Fatal(err)
	}

	// UpdateCommandSet happy path (with blank tag skipped + real tag)
	desc2 := "updated desc"
	_ = repo.ReplaceCommands(id, []string{"  ", "echo 1"})
	if err := repo.UpdateCommandSet(id, "alpha-v2", &desc2, nil, nil, []string{"", "ops", "ci"}); err != nil {
		t.Fatalf("UpdateCommandSet failed: %v", err)
	}
	// UpdateCommandSet validation & duplicate name errors
	if err := repo.UpdateCommandSet(id, "   ", nil, nil, nil, nil); err == nil {
		t.Fatal("expected invalid name error")
	}
	if err := repo.UpdateCommandSet(id, "beta", nil, nil, nil, nil); err == nil {
		t.Fatal("expected duplicate name error")
	}
	// UpdateCommandSetAndReplaceCommands validation & duplicate name errors
	if err := repo.UpdateCommandSetAndReplaceCommands(id, "  ", nil, nil, nil, nil, nil); err == nil {
		t.Fatal("expected invalid name error")
	}
	if err := repo.UpdateCommandSetAndReplaceCommands(id, "beta", nil, nil, nil, nil, nil); err == nil {
		t.Fatal("expected duplicate name error")
	}

	// FuzzySearchCommandSets matching description, command, tag, and non-match
	if err := repo.AddTagToCommandSet(id2, "specialtag"); err != nil {
		t.Fatal(err)
	}
	res, err := repo.FuzzySearchCommandSets("updated desc")
	if err != nil || len(res) != 1 {
		t.Fatalf("desc fuzzy search = %v, %v", res, err)
	}
	res, err = repo.FuzzySearchCommandSets("echo 2")
	if err != nil || len(res) != 1 {
		t.Fatalf("cmd fuzzy search = %v, %v", res, err)
	}
	res, err = repo.FuzzySearchCommandSets("specialtag")
	if err != nil || len(res) != 1 {
		t.Fatalf("tag fuzzy search = %v, %v", res, err)
	}
	res, err = repo.FuzzySearchCommandSets("zzz-nomatch-zzz")
	if err != nil || len(res) != 0 {
		t.Fatalf("nomatch fuzzy search = %v, %v", res, err)
	}

	// DeleteVersionByName happy + error paths
	if err := repo.DeleteVersionByName("nonexistent", 1); err == nil {
		t.Fatal("expected not found set error")
	}
	if err := repo.DeleteVersionByName("alpha-v2", 999); err == nil {
		t.Fatal("expected not found version error")
	}
	if err := repo.DeleteVersionByName("alpha-v2", 1); err != nil {
		t.Fatalf("DeleteVersionByName failed: %v", err)
	}

	// ListVersionsByName missing returns nil, nil
	if vs, err := repo.ListVersionsByName("missing"); err != nil || vs != nil {
		t.Fatalf("expected nil, nil for missing versions, got %v, %v", vs, err)
	}
	// GetVersion missing returns nil, nil
	if v, err := repo.GetVersion(id, 999); err != nil || v != nil {
		t.Fatalf("expected nil, nil for missing version, got %v, %v", v, err)
	}
	// ApplyVersionByName missing set and missing version
	if err := repo.ApplyVersionByName("missing", 1); err == nil {
		t.Fatal("expected missing set error")
	}
	if err := repo.ApplyVersionByName("alpha-v2", 999); err == nil {
		t.Fatal("expected missing version error")
	}

	// RemoveTagFromCommandSet missing tag returns nil; AddTag empty returns error
	if err := repo.RemoveTagFromCommandSet(id, "nonexistent-tag"); err != nil {
		t.Fatalf("RemoveTag missing failed: %v", err)
	}
	if err := repo.AddTagToCommandSet(id, "   "); err == nil {
		t.Fatal("expected empty tag error")
	}
	// DeleteCommandSet missing name returns nil
	if err := repo.DeleteCommandSet("no-such-set"); err != nil {
		t.Fatalf("DeleteCommandSet missing failed: %v", err)
	}

	// Corrupt version JSON triggers unmarshal error in ListVersions and GetVersion
	_, _ = conn.Exec("UPDATE command_set_versions SET commands = '{bad' WHERE command_set_id = ? AND version = 2", id)
	if _, err := repo.ListVersions(id); err == nil {
		t.Fatal("expected unmarshal error in ListVersions")
	}
	if _, err := repo.GetVersion(id, 2); err == nil {
		t.Fatal("expected unmarshal error in GetVersion")
	}
	if err := repo.ApplyVersionByName("alpha-v2", 2); err == nil {
		t.Fatal("expected unmarshal error in ApplyVersionByName")
	}

	// Close real DB
	if err := repo.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

func TestRepositoryDBErrorBranches(t *testing.T) {
	// Closed DB exercises Begin/Query/Exec error branches across all Repository methods
	closedConn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	_ = closedConn.Close()
	r := NewRepository(closedConn)

	if _, err := r.CreateCommandSet("a", nil, nil, nil, []string{"echo 1"}); err == nil {
		t.Fatal("expected CreateCommandSet error")
	}
	if _, err := r.AddCommand(1, 1, "echo"); err == nil {
		t.Fatal("expected AddCommand error")
	}
	if _, err := r.GetCommandSetByName("a"); err == nil {
		t.Fatal("expected GetCommandSetByName error")
	}
	if _, err := r.ListCommandSets(); err == nil {
		t.Fatal("expected ListCommandSets error")
	}
	if err := r.UpdateCommandSet(1, "a", nil, nil, nil, nil); err == nil {
		t.Fatal("expected UpdateCommandSet error")
	}
	if err := r.UpdateCommandSetAndReplaceCommands(1, "a", nil, nil, nil, nil, nil); err == nil {
		t.Fatal("expected UpdateCommandSetAndReplaceCommands error")
	}
	if err := r.DeleteCommandSet("a"); err == nil {
		t.Fatal("expected DeleteCommandSet error")
	}
	if err := r.ReplaceCommands(1, []string{"echo"}); err == nil {
		t.Fatal("expected ReplaceCommands error")
	}
	if err := r.AddTagToCommandSet(1, "t"); err == nil {
		t.Fatal("expected AddTagToCommandSet error")
	}
	if err := r.RemoveTagFromCommandSet(1, "t"); err == nil {
		t.Fatal("expected RemoveTagFromCommandSet error")
	}
	if _, err := r.ListTagsForCommandSet(1); err == nil {
		t.Fatal("expected ListTagsForCommandSet error")
	}
	if _, err := r.ListCommandSetsByTag("t"); err == nil {
		t.Fatal("expected ListCommandSetsByTag error")
	}
	if _, err := r.SearchCommandSets("q"); err == nil {
		t.Fatal("expected SearchCommandSets error")
	}
	if _, err := r.FuzzySearchCommandSets("q"); err == nil {
		t.Fatal("expected FuzzySearchCommandSets error")
	}
	if err := r.RecordVersion(1, nil, nil, nil, []string{"x"}, "create"); err == nil {
		t.Fatal("expected RecordVersion error")
	}
	if _, err := r.ListVersions(1); err == nil {
		t.Fatal("expected ListVersions error")
	}
	if _, err := r.ListVersionsByName("a"); err == nil {
		t.Fatal("expected ListVersionsByName error")
	}
	if _, err := r.GetVersion(1, 1); err == nil {
		t.Fatal("expected GetVersion error")
	}
	if err := r.DeleteVersionByName("a", 1); err == nil {
		t.Fatal("expected DeleteVersionByName error")
	}
	if err := r.ApplyVersionByName("a", 1); err == nil {
		t.Fatal("expected ApplyVersionByName error")
	}
}

func TestRepositoryTriggerAndTableDropErrors(t *testing.T) {
	// Exercise inner transaction error paths using targeted SQLite triggers / missing tables
	conn, repo := openTestRepo(t)
	id, err := repo.CreateCommandSet("base", nil, nil, nil, []string{"echo 1"})
	if err != nil {
		t.Fatal(err)
	}

	// Trigger on command_set_versions INSERT
	_, _ = conn.Exec("CREATE TRIGGER block_ver_ins BEFORE INSERT ON command_set_versions BEGIN SELECT RAISE(ABORT, 'no ver'); END;")
	if _, err := repo.CreateCommandSet("vfail", nil, nil, nil, []string{"echo 1"}); err == nil {
		t.Fatal("expected create version insert error")
	}
	if err := repo.RecordVersion(id, nil, nil, nil, []string{"x"}, "update"); err == nil {
		t.Fatal("expected RecordVersion insert error")
	}
	if err := repo.ReplaceCommands(id, []string{"echo 2"}); err == nil {
		t.Fatal("expected ReplaceCommands version insert error")
	}
	if err := repo.UpdateCommandSet(id, "base", nil, nil, nil, nil); err == nil {
		t.Fatal("expected UpdateCommandSet version insert error")
	}
	if err := repo.UpdateCommandSetAndReplaceCommands(id, "base", nil, nil, nil, nil, []string{"echo 2"}); err == nil {
		t.Fatal("expected UpdateCommandSetAndReplaceCommands version insert error")
	}
	if err := repo.ApplyVersionByName("base", 1); err == nil {
		t.Fatal("expected ApplyVersionByName version insert error")
	}
	_, _ = conn.Exec("DROP TRIGGER block_ver_ins;")

	// Trigger on command_set_versions DELETE
	_, _ = conn.Exec("CREATE TRIGGER block_ver_del BEFORE DELETE ON command_set_versions BEGIN SELECT RAISE(ABORT, 'no del'); END;")
	if err := repo.DeleteVersionByName("base", 1); err == nil {
		t.Fatal("expected DeleteVersionByName exec error")
	}
	if err := repo.DeleteCommandSet("base"); err == nil {
		t.Fatal("expected DeleteCommandSet exec error")
	}
	_, _ = conn.Exec("DROP TRIGGER block_ver_del;")

	// Trigger on commands INSERT and DELETE
	_, _ = conn.Exec("CREATE TRIGGER block_cmd_ins BEFORE INSERT ON commands BEGIN SELECT RAISE(ABORT, 'no cmd'); END;")
	if _, err := repo.CreateCommandSet("cfail", nil, nil, nil, []string{"echo 1"}); err == nil {
		t.Fatal("expected insertInitialCommandsTx error")
	}
	if err := repo.ReplaceCommands(id, []string{"echo 2"}); err == nil {
		t.Fatal("expected replaceCommandsTx insert error")
	}
	if err := repo.ApplyVersionByName("base", 1); err == nil {
		t.Fatal("expected ApplyVersionByName replaceCommands error")
	}
	_, _ = conn.Exec("DROP TRIGGER block_cmd_ins;")

	_, _ = conn.Exec("CREATE TRIGGER block_cmd_del BEFORE DELETE ON commands BEGIN SELECT RAISE(ABORT, 'no cmd del'); END;")
	if err := repo.ReplaceCommands(id, []string{"echo 2"}); err == nil {
		t.Fatal("expected replaceCommandsTx delete error")
	}
	if err := repo.UpdateCommandSetAndReplaceCommands(id, "base", nil, nil, nil, nil, []string{"echo 2"}); err == nil {
		t.Fatal("expected UpdateCommandSetAndReplaceCommands replaceCommands error")
	}
	_, _ = conn.Exec("DROP TRIGGER block_cmd_del;")

	// Trigger on command_sets INSERT and UPDATE
	_, _ = conn.Exec("CREATE TRIGGER block_cs_ins BEFORE INSERT ON command_sets BEGIN SELECT RAISE(ABORT, 'no cs'); END;")
	if _, err := repo.CreateCommandSet("csfail", nil, nil, nil, nil); err == nil {
		t.Fatal("expected command_sets insert error")
	}
	_, _ = conn.Exec("DROP TRIGGER block_cs_ins;")

	_, _ = conn.Exec("CREATE TRIGGER block_cs_upd BEFORE UPDATE ON command_sets BEGIN SELECT RAISE(ABORT, 'no upd'); END;")
	if err := repo.UpdateCommandSet(id, "base", nil, nil, nil, nil); err == nil {
		t.Fatal("expected updateMetadataAndFinalizeTx update error")
	}
	_, _ = conn.Exec("DROP TRIGGER block_cs_upd;")

	// Trigger on command_set_tags DELETE (add a tag first so DELETE matches a row)
	_ = repo.AddTagToCommandSet(id, "t1")
	_, _ = conn.Exec("CREATE TRIGGER block_tag_del BEFORE DELETE ON command_set_tags BEGIN SELECT RAISE(ABORT, 'no tag del'); END;")
	if err := repo.UpdateCommandSet(id, "base", nil, nil, nil, nil); err == nil {
		t.Fatal("expected replaceTagsTx delete error")
	}
	_, _ = conn.Exec("DROP TRIGGER block_tag_del;")

	// Missing tags table triggers attachTags / AddTagToCommandSet / RemoveTagFromCommandSet errors
	_, _ = conn.Exec("DROP TABLE command_set_tags; DROP TABLE tags;")
	if _, err := repo.GetCommandSetByName("base"); err == nil {
		t.Fatal("expected attachTags error when tags table dropped")
	}
	if err := repo.AddTagToCommandSet(id, "t"); err == nil {
		t.Fatal("expected AddTagToCommandSet error when tags table dropped")
	}
	if err := repo.RemoveTagFromCommandSet(id, "t"); err == nil {
		t.Fatal("expected RemoveTagFromCommandSet error when tags table dropped")
	}

	// Missing commands table triggers GetCommandSetByName & readCommandsTx & FuzzySearch continue branch
	_, _ = conn.Exec("DROP TABLE commands;")
	if _, err := repo.GetCommandSetByName("base"); err == nil {
		t.Fatal("expected GetCommandSetByName commands query error")
	}
	if res, err := repo.FuzzySearchCommandSets("base"); err != nil || len(res) != 0 {
		t.Fatalf("expected FuzzySearchCommandSets to skip unreadable set, got %v, %v", res, err)
	}
	if err := repo.UpdateCommandSet(id, "base", nil, nil, nil, nil); err == nil {
		t.Fatal("expected readCommandsTx error")
	}

	// Missing command_sets table triggers createCommandSetTx count query error
	_, _ = conn.Exec("DROP TABLE command_set_versions; DROP TABLE command_sets;")
	if _, err := repo.CreateCommandSet("x", nil, nil, nil, nil); err == nil {
		t.Fatal("expected createCommandSetTx count query error")
	}
	if err := repo.DeleteCommandSet("base"); err == nil {
		t.Fatal("expected DeleteCommandSet query error when table dropped")
	}
}

func TestApplyVersionByNameBeginError(t *testing.T) {
	_, repo := openTestRepo(t)
	if _, err := repo.CreateCommandSet("rb-err", nil, nil, nil, []string{"echo 1"}); err != nil {
		t.Fatal(err)
	}
	orig := beginTx
	t.Cleanup(func() { beginTx = orig })
	beginTx = func(*sql.DB) (*sql.Tx, error) { return nil, errors.New("begin fail") }
	if err := repo.ApplyVersionByName("rb-err", 1); err == nil {
		t.Fatal("expected begin error")
	}
}
