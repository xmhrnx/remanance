package recovery

import (
	"context"
	"errors"
	"io"

	"github.com/xmhrnx/remanance/engine/fsys"
)

func copyEntry(ctx context.Context, dev io.ReaderAt, e *fsys.Entry, sink Sink, rel string, buf []byte, step func(int64)) (int64, error) {
	r, err := fsys.Open(dev, e)
	if err != nil {
		return 0, err
	}
	w, err := sink.Create(rel)
	if err != nil {
		return 0, err
	}
	done, err := copyData(ctx, r, w, e.Size, buf, step)
	if closeErr := w.Close(); closeErr != nil {
		err = errors.Join(err, closeErr)
	}
	// Only remove an empty output we created. On a failed Create the
	// destination may belong to another writer.
	if err != nil && done == 0 {
		sink.Remove(rel)
	}
	return done, err
}

func copyData(ctx context.Context, r io.ReaderAt, w io.Writer, size int64, buf []byte, step func(int64)) (int64, error) {
	var done int64
	for done < size {
		if err := ctx.Err(); err != nil {
			return done, err
		}
		n := min(int64(len(buf)), size-done)
		m, rerr := r.ReadAt(buf[:n], done)
		if m > 0 {
			written, err := w.Write(buf[:m])
			done += int64(written)
			step(int64(written))
			if err != nil {
				return done, err
			}
			if written != m {
				return done, io.ErrShortWrite
			}
		}
		if rerr != nil && rerr != io.EOF {
			return done, rerr
		}
		if int64(m) != n {
			return done, io.ErrUnexpectedEOF
		}
	}
	return done, nil
}
