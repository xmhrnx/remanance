package components

import "github.com/xmhrnx/remanance/ui/model"

// fileKind is how a kind of file is drawn: an icon and its color.
type fileKind struct{ icon, color string }

var kinds = map[model.Category]fileKind{
	model.CatPictures:  {"picture", "#E58FB0"},
	model.CatVideo:     {"video", "#A98BF0"},
	model.CatAudio:     {"music", "#5CC8D6"},
	model.CatDocuments: {"document", "#7CB7FF"},
	model.CatArchives:  {"archive", "#E8B45A"},
}
