package dupes

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/engine/dupes"
)

func (d *Dupes) setSimilar(on bool) { d.m.Dupes.Similar = on }

func (d *Dupes) setThreshold(i int) { d.m.Dupes.Threshold = thresholds[i] }

func (d *Dupes) find() {
	d.thumbs.Clear()
	d.m.FindDupes()
}

func (d *Dupes) reset() {
	st := &d.m.Dupes
	st.Groups, st.Done, st.Err = nil, "", nil
}

func (d *Dupes) removeRoot(root string) func() {
	return func() { d.m.RemoveDupesRoot(root) }
}

func (d *Dupes) toggle(g dupes.Group, path string) func(giode.ClickEvent) {
	return func(giode.ClickEvent) { d.m.ToggleDupe(g, path) }
}
