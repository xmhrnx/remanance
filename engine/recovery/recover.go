package recovery

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/xmhrnx/remanance/engine/disk"
)

// Options control a recovery.
type Options struct {
	// KeepFolders recreates each file's folders; otherwise every file
	// goes straight into the destination.
	KeepFolders bool
	// Report writes "Recovery report.txt" listing what was copied.
	Report bool
}

// Progress reports how far a recovery is.
type Progress struct {
	Done, Total int64 // bytes
	Files       int   // files finished
	TotalFiles  int
	Current     string
}

// Outcome is what happened to one file.
type Outcome struct {
	Source string
	Dest   string
	Size   int64
	Health uint8
	Note   string
	Err    error
}

// Report sums up a recovery.
type Report struct {
	Location  string
	Recovered int
	Failed    int
	Bytes     int64
	Outcomes  []Outcome
	Duration  time.Duration
}

// Recover copies items from dev into sink. Folders are recovered with
// everything under them.
func Recover(ctx context.Context, dev io.ReaderAt, items []Item, sink Sink, opts Options, progress func(Progress)) (*Report, error) {
	started := time.Now()
	jobs, total := planJobs(items, opts)
	rep := &Report{Location: sink.Location()}
	p := Progress{Total: total, TotalFiles: len(jobs)}
	buf := make([]byte, 1<<20)
	lastSent := time.Time{}
	for _, j := range jobs {
		if err := ctx.Err(); err != nil {
			rep.Duration = time.Since(started)
			return rep, err
		}
		p.Current = j.e.Name
		rel := unique(sink, j.rel)
		out := Outcome{Source: j.e.Path(), Dest: rel, Size: j.e.Size, Health: j.e.Health, Note: j.e.Note}
		n, err := copyEntry(ctx, dev, j.e, sink, rel, buf, func(n int64) {
			p.Done += n
			if progress != nil && time.Since(lastSent) > 100*time.Millisecond {
				lastSent = time.Now()
				progress(p)
			}
		})
		out.Err = err
		if err != nil && n == 0 {
			out.Dest = ""
		}
		if disk.IsGone(err) {
			// Every file after it would fail the same way.
			rep.Failed++
			rep.Outcomes = append(rep.Outcomes, out)
			rep.Duration = time.Since(started)
			if opts.Report {
				writeReport(sink, rep)
			}
			return rep, err
		}
		if err != nil {
			rep.Failed++
		} else {
			rep.Recovered++
			rep.Bytes += n
			sink.Finish(rel, j.e.Modified, j.e.Accessed)
		}
		rep.Outcomes = append(rep.Outcomes, out)
		p.Files++
	}
	if progress != nil {
		progress(p)
	}
	rep.Duration = time.Since(started)
	if opts.Report && len(jobs) > 0 {
		writeReport(sink, rep)
	}
	return rep, nil
}

// FormatBytes renders a size the way people read it.
func FormatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
