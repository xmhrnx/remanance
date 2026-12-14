package model

import (
	"path/filepath"

	"github.com/xmhrnx/remanance/engine/rename"
	"github.com/xmhrnx/remanance/locales"
)

// Replan works out the new names of the files included.
func (m *Model) Replan() {
	r := &m.Rename
	if len(r.Skip) == 0 {
		r.Plan, r.PlanErr = rename.Plan(r.Files, r.Rules)
		return
	}
	var paths []string
	for _, f := range r.Files {
		if !r.Skip[f] {
			paths = append(paths, f)
		}
	}
	r.Plan, r.PlanErr = rename.Plan(paths, r.Rules)
	if r.PlanErr != nil {
		return
	}
	// Keep skipped files in the preview so they can be checked again.
	// They take no number and Apply ignores unchanged names.
	included := r.Plan
	r.Plan = make([]rename.Change, len(r.Files))
	for i, path := range r.Files {
		if r.Skip[path] {
			r.Plan[i] = rename.Change{Path: path, New: filepath.Base(path)}
			continue
		}
		r.Plan[i] = included[0]
		included = included[1:]
	}
}

// RenameCounts counts the files that change and those with problems.
func (m *Model) RenameCounts() (changes, problems int) {
	for _, c := range m.Rename.Plan {
		switch {
		case c.Problem != "":
			problems++
		case !c.Same():
			changes++
		}
	}
	return changes, problems
}

// ApplyRename renames the files.
func (m *Model) ApplyRename() {
	r := &m.Rename
	done, err := rename.Apply(r.Plan)
	r.Done = ""
	if err == nil {
		r.Undo = done
		r.Done = locales.N("rename.renamed", len(done))
	}
	m.refreshRenameFiles(err)
}

// UndoRename puts back the names the last rename changed.
func (m *Model) UndoRename() {
	r := &m.Rename
	if len(r.Undo) == 0 {
		return
	}
	n := len(r.Undo)
	err := rename.Undo(r.Undo)
	r.Done = ""
	if err == nil {
		r.Done = locales.N("rename.put_back", n)
		r.Undo = nil
	}
	m.refreshRenameFiles(err)
}
