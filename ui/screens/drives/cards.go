package drives

import "github.com/xmhrnx/giode/v2"

func (d *Drives) cardWidth(compact bool) giode.Styles {
	if compact {
		return giode.Styles{Width: -1, Height: 112}
	}
	return giode.Styles{Width: 328, Height: 112}
}
