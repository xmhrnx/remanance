package model

import "github.com/xmhrnx/remanance/engine/fsys"

// Toggle checks or unchecks a file or folder for recovery; a folder
// stands for everything recoverable in it.
func (m *Model) Toggle(e *fsys.Entry) {
	m.setChecked(e, !m.IsChecked(e))
}

// A folder's checkbox applies to all its children. Record only choices
// that differ from the parent, including exclusions in a checked folder.
func (m *Model) setChecked(e *fsys.Entry, checked bool) {
	if e.IsDir && len(m.Checked) > 0 {
		e.Walk(func(child *fsys.Entry) bool {
			delete(m.Checked, child)
			return len(m.Checked) > 0
		})
	}
	if checked == m.IsChecked(e.Parent) {
		delete(m.Checked, e)
	} else {
		m.Checked[e] = checked
	}
}

// IsChecked follows the closest explicit choice at or above e.
func (m *Model) IsChecked(e *fsys.Entry) bool {
	for c := e; c != nil; c = c.Parent {
		if checked, ok := m.Checked[c]; ok {
			return checked
		}
	}
	return false
}

// CheckAll checks every row of the table, or clears them all when they
// are already checked.
func (m *Model) CheckAll() {
	rows := m.Rows()
	all := len(rows) > 0
	for _, e := range rows {
		if !m.IsChecked(e) {
			all = false
			break
		}
	}
	for _, e := range rows {
		m.setChecked(e, !all)
	}
}

// ClearChecked unchecks everything.
func (m *Model) ClearChecked() { m.Checked = map[*fsys.Entry]bool{} }

// Selection counts the files that would be recovered and their size.
// Inside a checked folder only what the current filter shows counts,
// so "deleted only" recovers only deleted files.
func (m *Model) Selection() (files int, size int64) {
	m.eachChecked(func(e *fsys.Entry) {
		files++
		size += e.Size
	})
	return files, size
}

func (m *Model) eachChecked(fn func(*fsys.Entry)) {
	f := m.Filter
	f.Query = ""
	for top, checked := range m.Checked {
		if !checked {
			continue
		}
		top.Walk(func(e *fsys.Entry) bool {
			// Each explicit choice handles its own subtree.
			if _, explicit := m.Checked[e]; e != top && explicit {
				return false
			}
			if e.IsDir {
				return true
			}
			if e.Recoverable() && (e == top || f.keep(e)) {
				fn(e)
			}
			return false
		})
	}
}
