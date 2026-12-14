package shared

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/ui/theme"
)

// SegmentStyles is the look of every segmented control: a dark track and
// a raised segment for the choice.
func SegmentStyles() giode.Styles {
	return giode.Styles{
		Width: -1, FontSize: 13, FontFamily: theme.Sans,
		Background:  giode.Mix("theme.text", "theme.background", 0.07),
		BorderColor: giode.Mix("theme.text", "theme.surface", 0.12),
		Color:       "theme.text",
	}
}
