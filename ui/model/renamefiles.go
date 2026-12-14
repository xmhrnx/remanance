package model

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
)

// ListRenameFiles reads the folder again.
func (m *Model) ListRenameFiles() {
	m.refreshRenameFiles(nil)
}

// Keep a rename or undo failure visible across the automatic refresh.
func (m *Model) refreshRenameFiles(actionErr error) {
	r := &m.Rename
	var files []string
	walk := func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if p != r.Dir && strings.HasPrefix(name, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if p != r.Dir && !r.Recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() {
			files = append(files, p)
		}
		return nil
	}
	r.Err = actionErr
	if err := filepath.WalkDir(r.Dir, walk); err != nil {
		// A partial list would change numbering and could rename a subset.
		r.Err = errors.Join(actionErr, err)
		files = nil
	}
	sortFiles(files, r.Order)
	r.Files = files
	m.Replan()
}
