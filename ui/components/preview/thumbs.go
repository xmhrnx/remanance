package preview

import (
	"image"
	"io"
	"os"
	"sync"

	"github.com/xmhrnx/giode/v2"
	"golang.org/x/image/draw"
)

// thumbSize is the longest side of a thumbnail, in pixels.
const thumbSize = 192

// Thumbs loads small pictures of photos on disk, a few at a time in the
// background, and keeps them.
type Thumbs struct {
	app        *giode.App
	mu         sync.Mutex
	imgs       map[string]image.Image
	busy       map[string]bool
	sem        chan struct{}
	generation uint64
}

// NewThumbs returns an empty cache.
func NewThumbs(app *giode.App) *Thumbs {
	return &Thumbs{app: app, imgs: map[string]image.Image{}, busy: map[string]bool{}, sem: make(chan struct{}, 3)}
}

// Clear forgets every thumbnail.
func (t *Thumbs) Clear() {
	t.mu.Lock()
	t.imgs = map[string]image.Image{}
	t.busy = map[string]bool{}
	t.generation++
	t.mu.Unlock()
}

func (t *Thumbs) lookup(path string) (image.Image, bool) {
	t.mu.Lock()
	img, ok := t.imgs[path]
	if !ok && !t.busy[path] {
		t.busy[path] = true
		go t.load(path, t.generation)
	}
	t.mu.Unlock()
	return img, ok
}

func (t *Thumbs) load(path string, generation uint64) {
	t.sem <- struct{}{}
	img := decodeThumb(path)
	<-t.sem
	t.app.Post(func() {
		t.mu.Lock()
		if generation != t.generation {
			t.mu.Unlock()
			return
		}
		t.imgs[path] = img
		delete(t.busy, path)
		t.mu.Unlock()
	})
}

// decodeThumb decodes a picture and shrinks it, or returns nil.
func decodeThumb(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	src := decodeImage(f)
	if src == nil {
		return nil
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= thumbSize && h <= thumbSize {
		return src
	}
	if w > h {
		w, h = thumbSize, h*thumbSize/w
	} else {
		w, h = w*thumbSize/h, thumbSize
	}
	dst := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

// Check dimensions before decoding. A small compressed file can still
// require hundreds of megabytes, and width * height can overflow.
func decodeImage(r io.ReadSeeker) image.Image {
	cfg, _, err := image.DecodeConfig(r)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 80_000_000/cfg.Height {
		return nil
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil
	}
	img, _, err := image.Decode(r)
	if err != nil {
		return nil
	}
	return img
}
