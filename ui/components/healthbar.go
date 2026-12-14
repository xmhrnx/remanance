package components

import "github.com/xmhrnx/remanance/locales"

// HealthColor grades a recovery chance: green when the file's space is
// untouched, amber when some of it may be reused, red when most is.
func HealthColor(h uint8) string {
	switch {
	case h >= 90:
		return "theme.success"
	case h >= 50:
		return "theme.warning"
	}
	return "theme.danger"
}

// HealthLabel names a recovery chance.
func HealthLabel(h uint8) string {
	switch {
	case h >= 90:
		return locales.T("healthbar.good")
	case h >= 50:
		return locales.T("healthbar.fair")
	}
	return locales.T("healthbar.poor")
}
