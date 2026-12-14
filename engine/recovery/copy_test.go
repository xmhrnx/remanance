package recovery

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/xmhrnx/remanance/engine/fsys"
)

// A different writer took the chosen name between Exists and Create.
type staleListing struct{ DirSink }

func (staleListing) Exists(string) bool { return false }

func TestRecoverPreservesDestinationOnCreateFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	items := []Item{{Entry: &fsys.Entry{Name: "notes.txt", Size: 4, Inline: []byte("copy")}}}
	rep, err := Recover(t.Context(), nil, items, staleListing{DirSink{Dir: dir}}, Options{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Failed != 1 || !errors.Is(rep.Outcomes[0].Err, os.ErrExist) || rep.Outcomes[0].Dest != "" {
		t.Fatalf("expected a failed create with no destination, got %+v", rep)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "original" {
		t.Fatalf("original file after recovery = %q, %v", got, err)
	}
}

func TestRecoverTruncatedSource(t *testing.T) {
	for _, tc := range []struct{ name, data string }{
		{"partial", "abc"},
		{"missing", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			e := &fsys.Entry{Name: "clip", Size: 8, Runs: []fsys.Run{{Length: 8}}}
			rep, err := Recover(t.Context(), bytes.NewReader([]byte(tc.data)), []Item{{Entry: e}}, DirSink{Dir: dir}, Options{}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if rep.Failed != 1 || rep.Recovered != 0 || !errors.Is(rep.Outcomes[0].Err, io.ErrUnexpectedEOF) {
				t.Fatalf("expected an incomplete file, got %+v", rep)
			}
			got, err := os.ReadFile(filepath.Join(dir, e.Name))
			if tc.data == "" {
				if !errors.Is(err, os.ErrNotExist) || rep.Outcomes[0].Dest != "" {
					t.Fatalf("expected no output, got %q, %v", got, err)
				}
			} else if err != nil || string(got) != tc.data || rep.Outcomes[0].Dest != e.Name {
				t.Fatalf("partial output = %q, %v", got, err)
			}
		})
	}
}

func TestRecoverOverlappingSelection(t *testing.T) {
	root := &fsys.Entry{IsDir: true}
	folder := &fsys.Entry{IsDir: true, Name: "Documents"}
	file := &fsys.Entry{Name: "notes.txt", Size: 4, Inline: []byte("text")}
	root.Add(folder)
	folder.Add(file)

	dir := t.TempDir()
	items := []Item{{Entry: folder, Prefix: "Disk"}, {Entry: file}}
	rep, err := Recover(t.Context(), nil, items, DirSink{Dir: dir}, Options{KeepFolders: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Failed != 0 || rep.Recovered != 1 || rep.Bytes != file.Size {
		t.Fatalf("expected one complete file, got %+v", rep)
	}
	got, err := os.ReadFile(filepath.Join(dir, "Disk", "Documents", file.Name))
	if err != nil || string(got) != "text" {
		t.Fatalf("recovered file = %q, %v", got, err)
	}
}
