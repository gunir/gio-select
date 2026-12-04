// SPDX-License-Identifier: MIT

// The overlay layer: menus that float over the interface instead of pushing it down.
// See the package documentation for why the mechanism is op.Defer and what three
// properties of it this package's widget depends on.

package selects

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// catchAll is the hit area of a press catcher: a rectangle far larger than any window,
// reaching in every direction. A popup is recorded at its trigger's position, so the
// area has to reach up and left of the trigger as well as down and right of it.
var catchAll = clip.Rect{
	Min: image.Pt(-(1 << 20), -(1 << 20)),
	Max: image.Pt(1<<20, 1<<20),
}

// huge is the space a measurement pass is allowed to assume: text is measured by
// laying it out with room to spare, never wrapped.
var huge = image.Point{X: 1 << 20, Y: 1 << 20}

// Owner is what the layer needs from a widget able to show a popup: a way to tell it
// to go away, because only one popup may be on screen at a time. A [Select] is an
// Owner; so is anything else that can be dismissed, such as a tooltip or a menu of
// your own.
type Owner interface {
	// Close hides the widget's popup.
	Close()
}

// Layer is the popup slot of one window. Only one menu may be on screen at a time,
// both because two menus overlap into noise and because a second catch-all area would
// eat the first menu's clicks.
//
// Its zero value is ready to use, and a widget that is never given a layer still
// works — it is simply not exclusive with anything, which is how a widget built by a
// test behaves.
type Layer struct {
	owner Owner
}

// Show makes o the popup on screen, closing whichever one was there before.
func (l *Layer) Show(o Owner) {
	if prev := l.owner; prev != nil && prev != o {
		prev.Close()
	}
	l.owner = o
}

// GiveBack releases o's claim, so a widget closing itself leaves the layer empty.
func (l *Layer) GiveBack(o Owner) {
	if l.owner == o {
		l.owner = nil
	}
}

// Showing reports whether any popup is on screen. An application asks this before it
// handles a shortcut that a menu would rather have eaten.
func (l *Layer) Showing() bool { return l.owner != nil }

// Clear closes the popup on screen. Call it when the page underneath a menu goes away
// — a dialog opening, a tab changing — because a popup belongs to the widget that
// asked for it, and a leftover owner keeps a catch-all area alive, which eats the
// next click.
func (l *Layer) Clear() {
	if l.owner != nil {
		l.owner.Close()
		l.owner = nil
	}
}

// Popup lays out w as a popup: at the position of the caller, but drawn over the whole
// frame and hit-tested where it was laid out.
//
// The dimensions w measures are returned to nobody; a popup is not in the layout tree,
// which is the point.
func Popup(gtx layout.Context, w layout.Widget) {
	m := op.Record(gtx.Ops)
	w(gtx)
	op.Defer(gtx.Ops, m.Stop())
}

// CatchPresses makes tag the receiver of presses anywhere in the window, for as long
// as the enclosing scope lasts. Call it inside Popup, before the popup's own areas, so
// the popup wins over the catcher and anything behind the popup loses.
func CatchPresses(gtx layout.Context, tag event.Tag) {
	defer catchAll.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
}

// Measure lays out w and reports its dimensions, drawing nothing. Text has no metrics
// to ask, so measuring means shaping it once into a macro that is thrown away.
func Measure(gtx layout.Context, w layout.Widget) layout.Dimensions {
	gtx.Constraints = layout.Constraints{Max: huge}
	m := op.Record(gtx.Ops)
	dims := w(gtx)
	m.Stop()
	return dims
}
