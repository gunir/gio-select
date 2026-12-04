// SPDX-License-Identifier: MIT

package selects

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// paintBox fills a rounded rectangle with a hairline edge: the shape of every control
// and panel this package draws. Filling the edge first and the face inside it is how
// the edge gets a width without a stroked path.
func paintBox(gtx layout.Context, size image.Point, edge, face color.NRGBA, radius unit.Dp) {
	if size.X < 3 || size.Y < 3 {
		return
	}
	r := corner(gtx, radius, size)
	outer := clip.RRect{
		Rect: image.Rectangle{Max: size},
		SE:   r, SW: r, NW: r, NE: r,
	}
	paint.FillShape(gtx.Ops, edge, outer.Op(gtx.Ops))
	inner := clip.RRect{
		Rect: image.Rect(1, 1, size.X-1, size.Y-1),
		SE:   r, SW: r, NW: r, NE: r,
	}
	paint.FillShape(gtx.Ops, face, inner.Op(gtx.Ops))
}

// paintFill fills a rounded rectangle with one colour and no edge: the highlight behind
// the entry a menu is pointing at.
func paintFill(gtx layout.Context, size image.Point, c color.NRGBA, radius unit.Dp) {
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	r := corner(gtx, radius, size)
	shape := clip.RRect{Rect: image.Rectangle{Max: size}, SE: r, SW: r, NW: r, NE: r}
	paint.FillShape(gtx.Ops, c, shape.Op(gtx.Ops))
}

// corner is the rounding of a box, pulled back when the box is too small to carry two of
// them: a radius over half the shorter side describes a shape that does not exist, and
// the renderer turns it into something nobody designed.
func corner(gtx layout.Context, radius unit.Dp, size image.Point) int {
	r := gtx.Dp(radius)
	if half := size.X / 2; r > half {
		r = half
	}
	if half := size.Y / 2; r > half {
		r = half
	}
	return r
}

// checkMark is the tick in front of the entry a menu currently shows. The column is
// reserved whether or not the tick is drawn, so every label in a menu starts at the same
// x. It is drawn, not a glyph: a missing glyph in a font that has no U+2713 would
// silently drop the only mark distinguishing the chosen entry.
type checkMark struct {
	col  color.NRGBA
	on   bool
	size int // side of the box the tick is drawn in, in px
}

// Layout implements layout.Widget.
func (c checkMark) Layout(gtx layout.Context) layout.Dimensions {
	s := c.size
	if s <= 0 {
		s = gtx.Dp(menuTick)
	}
	if c.on {
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(f32.Pt(float32(s)*0.1, float32(s)*0.55))
		p.LineTo(f32.Pt(float32(s)*0.4, float32(s)*0.85))
		p.LineTo(f32.Pt(float32(s)*0.95, float32(s)*0.15))
		paint.FillShape(gtx.Ops, c.col, clip.Stroke{
			Path:  p.End(),
			Width: float32(gtx.Dp(unit.Dp(1.5))),
		}.Op())
	}
	return layout.Dimensions{Size: image.Pt(s, s)}
}

// crossMark is the × at the end of a removable entry, drawn for the same reason as the
// tick: a font missing U+00D7 would silently drop the only sign that an entry can be
// deleted. It is the mark of the destructive affordance, so it is the one place a caller
// may want a colour of its own; see [Colors.Remove].
type crossMark struct {
	col  color.NRGBA
	size int // side of the box the cross is drawn in, in px
}

// Layout implements layout.Widget.
func (c crossMark) Layout(gtx layout.Context) layout.Dimensions {
	s := c.size
	if s <= 0 {
		s = gtx.Dp(menuRemoveSide)
	}
	f := float32(s)
	// One path, two contours: Path.MoveTo closes the contour it leaves, so the strokes
	// are not joined into a polyline that paints a third line across the box.
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(0, 0))
	p.LineTo(f32.Pt(f, f))
	p.MoveTo(f32.Pt(f, 0))
	p.LineTo(f32.Pt(0, f))
	paint.FillShape(gtx.Ops, c.col, clip.Stroke{
		Path:  p.End(),
		Width: float32(gtx.Dp(unit.Dp(1.5))),
	}.Op())
	return layout.Dimensions{Size: image.Pt(s, s)}
}

// caret is the arrow that marks a box as a dropdown, drawn rather than set in text: a
// glyph of the wrong font arrives as a box or a space, and an arrow that is missing
// reads as a button.
type caret struct {
	col color.NRGBA
	// up flips the arrow when the menu is open, the way a toolkit does.
	up   bool
	side unit.Dp
}

// Layout implements layout.Widget.
func (c caret) Layout(gtx layout.Context) layout.Dimensions {
	side := gtx.Dp(c.side)
	if side <= 0 {
		side = gtx.Dp(8)
	}
	// The arrow is two strokes of a chevron, centred in its own box.
	w := side
	h := side / 2
	x0 := float32(w) * 0.1
	x1 := float32(w) * 0.5
	x2 := float32(w) * 0.9
	yTop := float32(0)
	yBot := float32(h)
	if c.up {
		yTop, yBot = yBot, yTop
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(x0, yTop))
	p.LineTo(f32.Pt(x1, yBot))
	p.LineTo(f32.Pt(x2, yTop))
	pen := clip.Stroke{
		Path:  p.End(),
		Width: float32(gtx.Dp(unit.Dp(1.5))),
	}.Op()
	paint.FillShape(gtx.Ops, c.col, pen)
	return layout.Dimensions{Size: image.Pt(w, h)}
}
