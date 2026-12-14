package model

import (
	"testing"

	"github.com/xmhrnx/remanance/engine/fsys"
)

func TestModel_ToggleInsideCheckedFolder(t *testing.T) {
	t.Parallel()
	m := New(nil)
	folder := &fsys.Entry{IsDir: true}
	a := &fsys.Entry{Name: "one", State: fsys.Deleted, Size: 1, Inline: []byte{1}}
	b := &fsys.Entry{Name: "two", State: fsys.Deleted, Size: 2, Inline: []byte{2, 3}}
	folder.Add(a)
	folder.Add(b)
	m.Toggle(folder)
	m.Toggle(a)
	if m.IsChecked(a) || !m.IsChecked(b) {
		t.Error("unchecking one file should leave only its sibling checked")
	}
	if count, size := m.Selection(); count != 1 || size != b.Size {
		t.Errorf("recovering %d files (%d bytes), want only the second file", count, size)
	}

	m.Toggle(a)
	if count, size := m.Selection(); count != 2 || size != a.Size+b.Size {
		t.Errorf("rechecking should recover both files exactly once, got %d (%d bytes)", count, size)
	}
	m.Toggle(folder)
	if count, _ := m.Selection(); count != 0 {
		t.Errorf("unchecking the folder left %d files checked", count)
	}
}

func TestModel_CheckAllInsideCheckedFolder(t *testing.T) {
	t.Parallel()
	m := New(nil)
	folder := &fsys.Entry{IsDir: true}
	photo := &fsys.Entry{Name: "one.jpg", State: fsys.Deleted}
	note := &fsys.Entry{Name: "one.txt", State: fsys.Deleted}
	folder.Add(photo)
	folder.Add(note)

	m.OpenFolder(&Node{Entry: folder})
	m.Toggle(folder)
	m.SetFilter(Filter{Category: CatPictures})
	m.CheckAll()
	m.SetFilter(Filter{})
	if m.IsChecked(photo) || !m.IsChecked(note) {
		t.Error("clearing all visible rows should leave the hidden note checked")
	}
	if count, _ := m.Selection(); count != 1 {
		t.Errorf("recovering %d files, want only the hidden note", count)
	}
}
