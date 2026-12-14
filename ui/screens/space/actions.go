package space

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/share"
	"github.com/xmhrnx/remanance/engine/space"
	"github.com/xmhrnx/remanance/engine/trash"
	"github.com/xmhrnx/remanance/locales"
)

func (s *Space) pickRow(n *space.Node) func(giode.ClickEvent) {
	return func(e giode.ClickEvent) {
		if n.IsDir && (e.Clicks == 2 || n == s.m.Space.Selected) {
			giode.AfterLayout(func() { s.m.OpenSpace(n) })
			return
		}
		s.selectNode(n)
	}
}

func (s *Space) selectNode(n *space.Node) { s.m.Space.Selected = n }

func (s *Space) openCrumb(n *space.Node) func(giode.ClickEvent) {
	return func(giode.ClickEvent) { s.m.OpenSpace(n) }
}

func (s *Space) openParent() {
	if c := s.m.Space.Current; c != nil && c.Parent != nil {
		s.m.OpenSpace(c.Parent)
	}
}

func (s *Space) measureAgain() {
	if r := s.m.Space.Root; r != nil {
		s.m.MeasureSpace(r.Path)
	}
}

func (s *Space) openSelected() { s.m.OpenSpace(s.m.Space.Selected) }

func (s *Space) revealSelected() {
	if n := s.m.Space.Selected; n != nil {
		go func() {
			err := share.Share(context.Background(), s.m.App, share.File{Path: n.Path})
			if err != nil && !errors.Is(err, giode.ErrCanceled) {
				s.m.App.Post(func() {
					if s.m.Space.Selected == n {
						s.m.Space.Err = err
					}
				})
			}
		}()
	}
}

func removalLabel() string {
	if !trash.Supported {
		return locales.T("space.delete")
	}
	return locales.T("space.move_to_trash")
}
