package gui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

type chipOpt struct {
	Value string
	Title string
	Hint  string // 灰字附注
}

func (m *Model) stringListChips(opts []chipOpt, has func(core.PrefsData, string) bool, toggle func(*core.PrefsData, string), minKeep int) func() {
	return func() {
		ui.Row().Style(s.Gap(6), s.Wrap(true), s.Justify(s.End), s.MaxWidth(420)).Children(func() {
			for _, o := range opts {
				o := o
				label := o.Title
				if o.Hint != "" {
					label = o.Title + " (" + o.Hint + ")"
				}
				chip(label, func() bool { return has(m.PrefsSig.Get(), o.Value) }, func() {
					m.UpdatePrefs(func(p *core.PrefsData) {
						on := has(*p, o.Value)
						if on && minKeep > 0 {
							n := 0
							for _, x := range opts {
								if has(*p, x.Value) {
									n++
								}
							}
							if n <= minKeep {
								return
							}
						}
						toggle(p, o.Value)
					})
				})
			}
		})
	}
}

func togglePrefsString(p *core.PrefsData, list *[]string, id string, max int) {
	if slices.Contains(*list, id) {
		*list = slices.DeleteFunc(*list, func(s string) bool { return s == id })
		return
	}
	*list = append(*list, id)
	if max > 0 && len(*list) > max {
		*list = (*list)[len(*list)-max:]
	}
}

func hasMod(mods []string, id string) bool { return slices.Contains(mods, id) }
