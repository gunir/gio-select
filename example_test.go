// SPDX-License-Identifier: MIT

package selects_test

import (
	"image"

	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/gunir/gio-select"
)

// theme is what an application already has: a material theme with fonts registered.
var theme = func() *material.Theme {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	th.TextSize = unit.Sp(14)
	return th
}()

// style is the widget's half of the theme, built once per theme change and passed to
// every layout call.
var style = selects.Style{
	Theme:       theme,
	Placeholder: "none available",
}

// A select lives as long as the control it stands for: it owns its click targets, its
// list, its highlight and its change flag.
func Example() {
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(800, 600)},
	}

	items := []selects.Item{
		{Label: "Allow", Value: "allow"},
		{Label: "Deny", Value: "deny"},
		{Label: "Reject", Value: "reject"},
	}

	// popups is the window's one menu slot, so two selects cannot both be open.
	var popups selects.Layer
	policy := selects.New(items, 1).InLayer(&popups)

	// Update is the only consumer of the user's choice, and reports it once.
	if policy.Update(gtx) {
		submit(policy.Selected().Value)
	}
	// Layout returns the size of the closed box; the menu, if any, is drawn over the
	// page at the end of the frame.
	dims := policy.Layout(gtx, style)
	_ = dims

	// An Escape key, or a page change, hands the slot back.
	popups.Clear()
}

func submit(value string) {}

// A menu that floats over the page is useful on its own, and so is the area that
// dismisses it: press outside and nothing underneath is fired. The caller polls its own
// tag for the press, which is how it learns that the popup should go away.
func ExamplePopup() {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Constraints: layout.Exact(image.Pt(800, 600))}

	var catch struct{ _ byte }

	selects.Popup(gtx, func(gtx layout.Context) layout.Dimensions {
		// Registered before the menu's own areas, so the menu wins and the page behind
		// it loses: a dismissed popup does not press what it was covering.
		selects.CatchPresses(gtx, &catch)
		return material.H6(theme, "a floating panel").Layout(gtx)
	})
}
