package recovery

import (
	"path"
	"sort"
	"strings"

	"github.com/xmhrnx/remanance/engine/fsys"
)

// Item is a file or folder to recover, with the folder it goes under.
type Item struct {
	Entry *fsys.Entry
	// Base is the path the entry's own path is made relative to; files
	// under it keep their folders. "" places the entry at the top.
	Base string
	// Prefix goes in front of the destination path, such as the volume's
	// name when several are recovered at once.
	Prefix string
}

type job struct {
	e   *fsys.Entry
	rel string
}

func planJobs(items []Item, opts Options) ([]job, int64) {
	var jobs []job
	seen := map[*fsys.Entry]bool{}
	for _, it := range items {
		it.Entry.Walk(func(e *fsys.Entry) bool {
			if e.IsDir || seen[e] {
				return true
			}
			seen[e] = true
			rel := SafeName(e.Name)
			if opts.KeepFolders {
				rel = relPath(e, it)
			}
			if it.Prefix != "" {
				rel = SafeName(it.Prefix) + "/" + rel
			}
			jobs = append(jobs, job{e: e, rel: rel})
			return true
		})
	}
	sort.SliceStable(jobs, func(i, j int) bool { return jobs[i].rel < jobs[j].rel })

	var total int64
	for _, j := range jobs {
		total += j.e.Size
	}
	return jobs, total
}

// relPath keeps the entry's folders below the item's base.
func relPath(e *fsys.Entry, it Item) string {
	p := e.Path()
	if it.Base != "" && it.Base != "/" {
		p = strings.TrimPrefix(p, it.Base)
	}
	var parts []string
	for _, s := range strings.Split(strings.Trim(p, "/"), "/") {
		if s != "" {
			parts = append(parts, SafeName(s))
		}
	}
	if len(parts) == 0 {
		return SafeName(e.Name)
	}
	return path.Join(parts...)
}
