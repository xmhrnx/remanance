package components

import "github.com/xmhrnx/giode/v2/ui/components/chip"

// FilterChip is a rounded toggle in the filter row: an outline at rest,
// a wash of the accent when on. Create it once; it holds press state.
type FilterChip struct {
	chip *chip.Chip
	icon string
}
