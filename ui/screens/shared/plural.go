package shared

import "github.com/xmhrnx/remanance/locales"

// Count says how many of a thing there are, "1 file" or "3 files": noun
// is the key of its message under count. in the locales.
func Count(n int, noun string) string { return locales.N("count."+noun, n) }

// Label is an engine's English name for something, in the user's
// language when the locales have it under label.
func Label(s string) string { return locales.Label(s) }

// Labels is label for each of a list.
func Labels(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = Label(s)
	}
	return out
}
