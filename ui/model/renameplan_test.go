package model

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/xmhrnx/remanance/engine/rename"
)

func TestModel_ToggleRenameFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	first, second := filepath.Join(dir, "a.jpg"), filepath.Join(dir, "b.jpg")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	m := New(nil)
	m.OpenRenameFolder(dir)
	m.SetRenameRules(rename.Rules{Pattern: "photo-{n}", Start: 1})
	m.ToggleRenameFile(first)
	plan := m.Rename.Plan
	if len(plan) != 2 || plan[0].Path != first || !plan[0].Same() || plan[1].New != "photo-1.jpg" {
		t.Fatalf("skipping should keep both rows and renumber only the included file, got %+v", plan)
	}
	if changes, problems := m.RenameCounts(); changes != 1 || problems != 0 {
		t.Fatalf("got %d changes and %d problems, want one change", changes, problems)
	}

	m.ToggleRenameFile(plan[0].Path)
	if plan := m.Rename.Plan; len(plan) != 2 || plan[1].New != "photo-2.jpg" {
		t.Fatalf("rechecking should restore numbering, got %+v", plan)
	}
	m.ToggleRenameFile(first)
	m.ApplyRename()
	if m.Rename.Err != nil || len(m.Rename.Undo) != 1 || m.Rename.Undo[0].From != second {
		t.Fatalf("only the included file should be renamed, got %+v", m.Rename)
	}
	if _, err := os.Stat(first); err != nil {
		t.Errorf("skipped file missing: %v", err)
	}
}

func TestModel_ApplyRenamePreservesErrorOnRefresh(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "one.jpg")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	m := New(nil)
	m.OpenRenameFolder(dir)
	m.SetRenameRules(rename.Rules{Pattern: "changed"})
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	m.ApplyRename()
	if !errors.Is(m.Rename.Err, fs.ErrNotExist) || len(m.Rename.Plan) != 0 {
		t.Errorf("failed rename should report the error and refresh the list, got %+v", m.Rename)
	}
}
