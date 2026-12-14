package results

import "github.com/xmhrnx/remanance/ui/model"

var categories = []struct {
	value model.Category
	icon  string
}{
	{model.CatPictures, "picture"},
	{model.CatVideo, "video"},
	{model.CatAudio, "music"},
	{model.CatDocuments, "document"},
	{model.CatArchives, "archive"},
}

func (r *Results) setQuery(query string) {
	f := r.m.Filter
	f.Query = query
	r.m.SetFilter(f)
}

func (r *Results) setShow(i int) {
	f := r.m.Filter
	f.Show = model.Show(i)
	r.m.SetFilter(f)
}

func (r *Results) toggleCategory(category model.Category) func() {
	return func() {
		f := r.m.Filter
		if f.Category == category {
			f.Category = model.CatAny
		} else {
			f.Category = category
		}
		r.m.SetFilter(f)
	}
}

func sortLabels() []string {
	labels := make([]string, len(model.SortChoices))
	for i, c := range model.SortChoices {
		labels[i] = c.Label
	}
	return labels
}

func (r *Results) setOrder(i int) {
	r.m.Order = model.SortChoices[i].Order
}
