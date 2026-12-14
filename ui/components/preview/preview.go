package preview

import (
	"bytes"
	"image"
	"io"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/remanance/engine/fsys"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/model"
)

// maxPreviewImage is the largest picture decoded for a thumbnail.
const maxPreviewImage = 40 << 20

// headBytes is how much of a file the hex and text views show.
const headBytes = 2048

// Preview is the panel showing the selected file: a picture's thumbnail,
// its details and its first bytes. Create it once; it reads the file in
// the background whenever the selection changes.
type Preview struct {
	app     *giode.App
	entry   *fsys.Entry
	img     image.Image
	head    []byte
	loading bool
	err     error
	view    *scroll.Scroll
}

// load reads e from dev, unless it's the file already shown.
func (p *Preview) load(dev io.ReaderAt, e *fsys.Entry) {
	if e == p.entry {
		return
	}
	p.entry, p.img, p.head, p.err, p.loading = e, nil, nil, nil, false
	if e == nil || e.IsDir || dev == nil || e.Size < 0 {
		return
	}
	p.loading = true
	go func() {
		var img image.Image
		var head []byte
		r, err := fsys.Open(dev, e)
		if err == nil {
			head = make([]byte, min(headBytes, e.Size))
			n, readErr := r.ReadAt(head, 0)
			if n < len(head) {
				err = readErr
			}
			head = head[:n]
			if model.CategoryOf(e) == model.CatPictures && e.Size <= maxPreviewImage {
				data := make([]byte, e.Size)
				if n, _ := r.ReadAt(data, 0); n > 0 {
					img = decodeImage(bytes.NewReader(data[:n]))
				}
			}
		}
		p.app.Post(func() {
			if p.entry == e {
				p.img, p.head, p.err, p.loading = img, head, err, false
			}
		})
	}()
}

func location(e *fsys.Entry) string {
	frag := ""
	if len(e.Runs) > 1 {
		frag = locales.T("preview.fragments", "n", len(e.Runs))
	}
	return locales.T("preview.sector", "sector", e.Runs[0].Offset/512, "fragments", frag)
}
