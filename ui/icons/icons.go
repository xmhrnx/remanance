// Package icons is DataDoc's own stroke icon set, drawn on a 24dp grid
// with 1.75 strokes and round joins.
package icons

import (
	"embed"
	"log"

	"github.com/xmhrnx/giode/v2"
)

//go:embed svg/*.svg
var svgFS embed.FS

// Register adds every icon to giode's registry under its file name.
func Register() {
	if err := giode.RegisterIconsFS(svgFS, "svg"); err != nil {
		log.Fatal(err)
	}
}
