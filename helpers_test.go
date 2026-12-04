// SPDX-License-Identifier: MIT

package selects

import (
	"image"
	"image/color"

	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// hex is a 0xRRGGBB colour, opaque, the way a theme is written down.
func hex(v uint32) color.NRGBA {
	return color.NRGBA{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 0xff}
}

// layoutGtx builds a context with a finite area and no metric, which is enough for a
// widget that is only asked to consume events.
func layoutGtx(w, h int) layout.Context {
	var ops op.Ops
	return layout.Context{
		Ops:         &ops,
		Constraints: layout.Constraints{Max: image.Point{X: w, Y: h}},
	}
}

// renderGtx is layoutGtx with a metric, so dp and sp mean pixels and a widget can be
// laid out for real: measuring text through a zero metric makes every size zero, and a
// zero-sized menu passes any test you can write about its size.
func renderGtx(w, h int) layout.Context {
	gtx := layoutGtx(w, h)
	gtx.Metric = unit.Metric{PxPerDp: 1, PxPerSp: 1}
	return gtx
}

// newTestTheme returns a material theme with fonts registered, the way an application
// must do for itself: material.NewTheme ships an shaper with no collection, which
// shapes nothing.
func newTestTheme() *material.Theme {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	th.TextSize = unit.Sp(14)
	return th
}

// testStyle is the style the tests lay out with: an explicit palette, so a test that
// asserts on a colour does not depend on the fallbacks, and a placeholder, because half
// the tests choose from an empty list.
func testStyle() Style {
	return Style{
		Theme: newTestTheme(),
		Colors: Colors{
			Field:   hex(0x191d21),
			Surface: hex(0x383f47),
			Line:    hex(0x4d5760),
			Text:    hex(0xe6e9ec),
			Muted:   hex(0xa8b1ba),
			Accent:  hex(0x66a3d9),
		},
		Placeholder: "none available",
	}
}

func threeItems() []Item {
	return []Item{
		{Label: "allow", Value: "allow"},
		{Label: "deny", Value: "deny"},
		{Label: "reject", Value: "reject"},
	}
}
