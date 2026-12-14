package preview

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// LooksLikeText reports whether data is readable as text: valid UTF-8
// with few control characters.
func LooksLikeText(data []byte) bool {
	bad, n := 0, len(data)
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if r == utf8.RuneError && size == 1 {
			// A valid prefix may end in a partial rune at the sample boundary.
			if utf8.FullRune(data) {
				return false
			}
			n -= len(data)
			break
		}
		if r < ' ' && r != '\t' && r != '\r' && r != '\n' {
			bad++
		}
		data = data[size:]
	}
	return bad*50 < n
}

func hexDump(data []byte) string {
	var b strings.Builder
	for off := 0; off < len(data); off += 8 {
		line := data[off:min(off+8, len(data))]
		fmt.Fprintf(&b, "%04X  ", off)
		for i := range 8 {
			if i < len(line) {
				fmt.Fprintf(&b, "%02X ", line[i])
			} else {
				b.WriteString("   ")
			}
		}
		b.WriteString(" ")
		for _, c := range line {
			if c >= 0x20 && c < 0x7f {
				b.WriteByte(c)
			} else {
				b.WriteString("·")
			}
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}
