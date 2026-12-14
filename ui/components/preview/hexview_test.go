package preview

import "testing"

func TestLooksLikeText(t *testing.T) {
	for _, tt := range []struct {
		name, data string
		want       bool
	}{
		{"empty", "", false},
		{"text", "hello\n世界", true},
		{"cut off rune", "text\xe2\x82", true},
		{"only partial rune", "\xe2", false},
		{"corrupt middle", "hello\xffworld", false},
		{"binary", "PNG\x00\x00", false},
		{"replacement character", "plain � text", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := LooksLikeText([]byte(tt.data)); got != tt.want {
				t.Fatalf("LooksLikeText(%q) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}
