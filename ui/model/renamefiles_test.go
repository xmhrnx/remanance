package model

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestModel_ListRenameFilesAfterFolderDisappears(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	dir, moved := filepath.Join(base, "photos"), filepath.Join(base, "moved")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "one.jpg"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	m := New(nil)
	m.OpenRenameFolder(dir)
	if len(m.Rename.Plan) != 1 {
		t.Fatalf("expected one planned name, got %+v", m.Rename)
	}

	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	m.ListRenameFiles()
	if !errors.Is(m.Rename.Err, fs.ErrNotExist) || len(m.Rename.Plan) != 0 {
		t.Errorf("missing folder should invalidate the plan and report an error, got %+v", m.Rename)
	}

	if err := os.Rename(moved, dir); err != nil {
		t.Fatal(err)
	}
	m.ListRenameFiles()
	if m.Rename.Err != nil || len(m.Rename.Plan) != 1 {
		t.Errorf("refresh should restore the plan and clear the error, got %+v", m.Rename)
	}
}
