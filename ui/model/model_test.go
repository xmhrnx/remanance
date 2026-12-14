package model

import (
	"strings"
	"testing"

	"github.com/xmhrnx/remanance/engine/fsys"
)

func TestModel_OpenReaderKeepsOtherToolsRunning(t *testing.T) {
	t.Parallel()
	m := New(nil)
	var space, dupes, cleanup bool
	m.Space.cancel = func() { space = true }
	m.Dupes.cancel = func() { dupes = true }
	m.Clean.cancel = func() { cleanup = true }

	m.OpenReader(strings.NewReader("disk"), 4, "disk.img")
	if space || dupes || cleanup {
		t.Error("opening a recovery source canceled another tool")
	}
	m.Close()
	if !space || !dupes || !cleanup || m.Dev != nil {
		t.Error("shutdown left a running job or open device")
	}
}

func TestModel_EmptyScanDropsPreviousRows(t *testing.T) {
	t.Parallel()
	m := New(nil)
	root := &fsys.Entry{IsDir: true}
	root.Add(&fsys.Entry{Name: "photo.jpg", State: fsys.Deleted})
	m.OpenFolder(&Node{Entry: root})
	if got := len(m.Rows()); got != 1 {
		t.Fatalf("first scan returned %d rows, want 1", got)
	}

	// The next scan didn't find any volumes.
	m.Folder = nil
	m.changed()
	if got := len(m.Rows()); got != 0 {
		t.Errorf("empty scan retained %d rows from the previous device", got)
	}
}
