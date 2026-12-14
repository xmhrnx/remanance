package rename

import (
	"strconv"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/engine/rename"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

func (r *Rename) textChanged(string)   { r.update() }
func (r *Rename) switchChanged(bool)   { r.update() }
func (r *Rename) selectionChanged(int) { r.update() }

func (r *Rename) setRecursive(on bool) {
	r.m.Rename.Recursive = on
	r.m.ListRenameFiles()
}

func (r *Rename) setOrder(i int) {
	r.m.Rename.Order = model.RenameOrder(i)
	r.m.ListRenameFiles()
}

func (r *Rename) insert(t token) func(giode.ClickEvent) {
	return func(giode.ClickEvent) {
		r.pattern.InsertText(t.text)
		r.update()
	}
}

func (r *Rename) resetRules() {
	r.pattern.SetText("{name}")
	r.start.SetText("1")
	r.step.SetText("1")
	r.find.SetText("")
	r.replace.SetText("")
	r.ext.SetText("")
	r.regexp.SetChecked(false)
	r.matchCase.SetChecked(false)
	r.withExt.SetChecked(false)
	r.caseSel.SetSelected(0)
	r.extSel.SetSelected(0)
	r.update()
}

// update builds the rules from the fields and works out the names.
func (r *Rename) update() {
	start, err := strconv.Atoi(r.start.Text())
	if err != nil {
		start = 1
	}
	step, err := strconv.Atoi(r.step.Text())
	if err != nil || step == 0 {
		step = 1
	}
	rules := rename.Rules{
		Pattern: r.pattern.Text(), Start: start, Step: step,
		Find: r.find.Text(), Replace: r.replace.Text(), Regexp: r.regexp.Checked(), MatchCase: r.matchCase.Checked(),
		Case: rename.Case(r.caseSel.Selected()), WithExt: r.withExt.Checked(),
	}
	switch r.extSel.Selected() {
	case 1:
		rules.LowerExt = true
	case 2:
		rules.Ext = r.ext.Text()
	}
	r.m.SetRenameRules(rules)
}

func (r *Rename) updateActions() string {
	changes, problems := r.m.RenameCounts()
	r.apply.Disabled(changes == 0 || problems > 0 || r.m.Rename.PlanErr != nil)
	summary := locales.N("rename.names_change", changes)
	if problems > 0 {
		return locales.T("rename.with_problems", "changes", summary, "problems", shared.Count(problems, "problem"))
	}
	return summary
}
