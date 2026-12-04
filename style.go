// SPDX-License-Identifier: MIT

package selects

import (
	"image/color"

	"gioui.org/layout"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// Colors are the colours a select paints with, named for what a widget is rather than
// for a hue. Every field may be left zero, in which case it is derived from the
// material palette (see Style); an application with a real theme sets all seven.
type Colors struct {
	// Field is the face of a closed box: an input, inset into the page.
	Field color.NRGBA
	// Surface is a raised face: the menu lying over the page, and the face of a box
	// that cannot be used.
	Surface color.NRGBA
	// Line is the hairline edge of the box and of the menu.
	Line color.NRGBA
	// Text is the label of the chosen entry and of every entry that can be picked.
	Text color.NRGBA
	// Muted is the secondary text: a placeholder, a disabled entry, an arrow at rest.
	Muted color.NRGBA
	// Accent marks the control the interface is answering: the edge of an open or
	// focused box, and the tick of the chosen entry.
	Accent color.NRGBA
	// Remove is the cross of a removable entry: the one mark in this widget that stands
	// for something the application cannot undo, so it may want a colour of its own.
	// Zero means Muted, and a hovered cross brightens to Text on its own.
	Remove color.NRGBA
}

// BoxFace is the background of a box the interface is answering: the field's face
// with the accent over it, so a live box is still a field.
func (c Colors) BoxFace() color.NRGBA { return wash(c.Field, tint(c.Accent, boxWash)) }

// MenuFace is the background of the menu entry the pointer or the keys are on.
func (c Colors) MenuFace() color.NRGBA { return wash(c.Surface, tint(c.Accent, menuWash)) }

// boxWash and menuWash are the alpha of the accent over a live box and over a hovered
// menu entry. A quarter of the accent is the most that keeps a label's contrast, and
// the least that reads as a response.
const (
	menuWash = 0x40
	boxWash  = 0x2a
)

// Style says what a select looks like. Build it from your own theme once per theme
// change — it is a value, and a Select takes one per layout call rather than owning
// one — and pass it to Layout, LayoutFunc or Measure.
//
// Only Theme is required. It shapes the text and supplies the fallback colours, so a
// select is usable in an application whose theme has no word for an input box; the
// fallbacks are derived in resolve and are unlikely to satisfy a designed interface.
type Style struct {
	// Theme shapes the labels, sizes the text and colours whatever Colors leaves zero.
	Theme *material.Theme
	// Colors are the semantic colours of the widget's own parts.
	Colors Colors
	// TextSize is the size of the labels in the box and in the menu. Zero means
	// Theme.TextSize.
	TextSize unit.Sp
	// Placeholder is what a box shows when the entry chosen has no label — normally
	// because the list is empty. Zero means an empty box, which is why a designed
	// interface sets it: "none available".
	Placeholder string
}

// look is a Style resolved against the material theme behind it: every colour and
// measurement a frame needs, worked out once per Layout instead of per widget. It is
// private so that the widget's drawing code reads as a palette with names instead of
// as a chain of fallback tests.
type look struct {
	th     *material.Theme
	colors Colors
	size   unit.Sp
	// The three faces, resolved once: two of them are a wash the caller never sees.
	face, boxFace, menuFace color.NRGBA
	line, text, muted       color.NRGBA
	accent, remove          color.NRGBA
	placeholder             string
}

// resolve fills the holes a caller left in a Style. A colour is missing when it is
// zero, which no real colour is, and each fallback is the nearest thing material's
// four-colour palette has to say: the page for a face, the contrast colour for an
// accent, and a blend for the two a palette has no word for at all.
func (s Style) resolve() look {
	th := s.Theme
	if th == nil {
		// A select cannot shape text without a theme. Layout would panic deeper down,
		// on a nil shaper; saying so here, in the one place that knows the difference
		// between no theme and an empty colour, is the kinder failure.
		panic("selects: Style.Theme is nil")
	}
	c := s.Colors
	if c.Field == (color.NRGBA{}) {
		c.Field = th.Bg
	}
	if c.Surface == (color.NRGBA{}) {
		c.Surface = th.Bg
	}
	if c.Line == (color.NRGBA{}) {
		c.Line = wash(c.Surface, tint(th.Fg, 0x60))
	}
	if c.Text == (color.NRGBA{}) {
		c.Text = th.Fg
	}
	if c.Muted == (color.NRGBA{}) {
		c.Muted = wash(c.Surface, tint(th.Fg, 0x90))
	}
	if c.Accent == (color.NRGBA{}) {
		c.Accent = th.ContrastBg
	}
	if c.Remove == (color.NRGBA{}) {
		// The cross is quiet until it is asked for, which is how a delete button in a
		// list of otherwise harmless entries should read.
		c.Remove = c.Muted
	}
	size := s.TextSize
	if size == 0 {
		size = th.TextSize
	}
	return look{
		th:          th,
		colors:      c,
		size:        size,
		face:        c.Surface,
		boxFace:     c.BoxFace(),
		menuFace:    c.MenuFace(),
		line:        c.Line,
		text:        c.Text,
		muted:       c.Muted,
		accent:      c.Accent,
		remove:      c.Remove,
		placeholder: s.Placeholder,
	}
}

// label returns the widget that draws one line of txt in col. One line always: a box
// label and a menu row are both single-row, and text that wrapped would be a menu
// whose rows are no longer the height the geometry was computed for.
func (l look) label(txt string, col color.NRGBA) layout.Widget {
	lb := material.Label(l.th, l.size, txt)
	lb.Color = col
	lb.MaxLines = 1
	lb.Truncator = "…"
	lb.Alignment = text.Start
	return lb.Layout
}

// textWidth is the width, in pixels, of one line of txt, measured the way it will be
// measured on screen: shaped at the style's size, with room to spare and no wrapping.
func (l look) textWidth(gtx layout.Context, txt string) int {
	return Measure(gtx, l.label(txt, l.text)).Size.X
}

// tint returns c with alpha applied to it, for a wash over another colour.
func tint(c color.NRGBA, alpha byte) color.NRGBA {
	out := c
	out.A = alpha
	return out
}

// wash returns tint composited onto face, which is how a highlight is made: the face
// the widget already has, with a measured amount of the accent over it. The result is
// opaque, so a contrast test can ask about it as a plain background.
func wash(face, over color.NRGBA) color.NRGBA {
	a := float64(over.A) / 0xff
	mix := func(d, s uint8) uint8 {
		return uint8(float64(s)*a + float64(d)*(1-a) + 0.5)
	}
	return color.NRGBA{
		R: mix(face.R, over.R),
		G: mix(face.G, over.G),
		B: mix(face.B, over.B),
		A: 0xff,
	}
}
