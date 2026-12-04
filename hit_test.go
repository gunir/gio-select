// SPDX-License-Identifier: MIT

package selects

import (
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

// outcome is what one press asked of the widget.
type outcome struct {
	chose      bool
	removed    Item
	gotRemove  bool
	dismissed  bool
	underFired bool
}

func (o outcome) String() string {
	switch {
	case o.chose && o.gotRemove:
		return "choice AND removal (double!)"
	case o.chose:
		return "choice"
	case o.gotRemove:
		return "removal " + o.removed.Value
	case o.underFired:
		return "fired what was underneath"
	case o.dismissed:
		return "dismissed"
	default:
		return "nothing"
	}
}

// press drives the widget the way a window does. One frame lays the widget out and hands
// its operations to the router; the press is queued against that frame's areas; the next
// frame reads the requests before drawing again, which is the order gioui widgets require
// — a Clickable consumes its own events while it is being laid out.
//
// under, when given, is laid out first: the page the menu floats over.
func press(t *testing.T, s *Select, st Style, p f32.Point, under *widget.Clickable, open bool) outcome {
	t.Helper()
	var r input.Router
	var ops op.Ops
	mk := func() layout.Context {
		g := renderGtx(600, 400)
		g.Ops = &ops
		g.Source = r.Source()
		return g
	}
	page := func(gtx layout.Context) {
		if under != nil {
			under.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: gtx.Constraints.Max}
			})
		}
	}

	f1 := mk()
	if open && !s.IsOpen() {
		s.openMenu(f1)
	}
	page(f1)
	s.Layout(f1, st)
	r.Frame(&ops)

	r.Queue(
		pointer.Event{Kind: pointer.Press, Position: p, Buttons: pointer.ButtonPrimary, Source: pointer.Mouse},
		pointer.Event{Kind: pointer.Release, Position: p, Source: pointer.Mouse},
	)

	ops.Reset()
	f2 := mk()
	out := outcome{}
	out.chose = s.Update(f2)
	out.removed, out.gotRemove = s.Removed()
	if under != nil {
		out.underFired = under.Clicked(f2)
	}
	// Drawing again is where a press that missed the menu is noticed.
	s.Layout(f2, st)
	r.Frame(&ops)
	out.dismissed = !s.IsOpen()
	return out
}

// menuRows returns the y of the middle of each row of a showing menu, given the height the
// closed box measured: the menu hangs menuGap below the box.
func menuRows(gtx layout.Context, box, count int) []int {
	row := gtx.Dp(menuRow)
	top := box + gtx.Dp(menuGap)
	out := make([]int, count)
	for i := range out {
		out[i] = top + i*row + row/2
	}
	return out
}

// TestPressingACrossAsksForDeletionAlone is the contract the cross rests on, drawn through
// a real pointer queue rather than by calling the internals: a press on the cross must not
// also choose the entry it deletes, because the entry being thrown away is not the entry
// the user wants to use. The scan across the row's width is what catches a cross nested
// inside its row, where the press would reach both areas.
func TestPressingACrossAsksForDeletionAlone(t *testing.T) {
	st := testStyle()
	gtx := renderGtx(600, 400)
	items := []Item{
		{Label: "Daily", Value: "daily"},
		{Label: "Work", Value: "work", Removable: true},
		{Label: "Scratch", Value: "scratch", Removable: true},
	}
	box := New(items, 0).Layout(gtx, st)
	y := menuRows(gtx, box.Size.Y, len(items))[1] // the middle of "Work"

	var removals, choices, doubles int
	for x := 0; x < 200; x++ {
		got := press(t, New(items, 0), st, f32.Pt(float32(x), float32(y)), nil, true)
		switch {
		case got.chose && got.gotRemove:
			doubles++
			t.Errorf("x=%d: one press asked for a choice AND a deletion", x)
		case got.gotRemove:
			removals++
			if got.removed.Value != "work" {
				t.Errorf("x=%d: removal of %q, want work", x, got.removed.Value)
			}
		case got.chose:
			choices++
		}
	}
	if doubles > 0 {
		t.FailNow() // already reported, per x
	}
	// The cross has to answer somewhere on the row, and across a band wide enough to be
	// worth aiming at: a couple of pixels would be a target nobody can hit.
	if removals < gtx.Dp(menuRemove)/2 {
		t.Errorf("the cross answered at %d of %d px: too narrow, or dead", removals, gtx.Dp(menuRemove))
	}
	if choices == 0 {
		t.Error("nothing on the row chose the entry: the label is not a target")
	}
	t.Logf("cross answered at %d px, label at %d px", removals, choices)
}

// TestPressOutsideAMenuFiresNothingElse is the other half of the overlay: a press that
// dismisses a menu must not become a click on the control under it, or dismissing a menu in
// a destructive editor deletes a row.
func TestPressOutsideAMenuFiresNothingElse(t *testing.T) {
	st := testStyle()
	items := []Item{{Label: "Work", Value: "work", Removable: true}}

	var under widget.Clickable
	got := press(t, New(items, 0), st, f32.Pt(400, 300), &under, true)
	if got.underFired {
		t.Error("the press dismissed the menu and clicked the page under it")
	}
	if !got.dismissed {
		t.Error("a press far outside the menu left it open")
	}

	// And with no menu showing, the same press does reach the page: the catcher exists for
	// as long as the menu does, and not one frame longer.
	var again widget.Clickable
	if o := press(t, New(items, 0), st, f32.Pt(400, 300), &again, false); !o.underFired {
		t.Errorf("with no menu showing, the page did not get its press: %v", o)
	}
}

// TestPressOnARowChoosesAlone covers the plain case, so the cross test above cannot pass by
// the rows having stopped working altogether. Each press aims at a row other than the one
// already chosen, because choosing the entry that is chosen is not a change.
func TestPressOnARowChoosesAlone(t *testing.T) {
	st := testStyle()
	gtx := renderGtx(600, 400)
	items := []Item{
		{Label: "Daily", Value: "daily", Removable: true},
		{Label: "Work", Value: "work", Removable: true},
	}
	box := New(items, 0).Layout(gtx, st)
	x := gtx.Dp(menuPadX) + gtx.Dp(menuTick) + gtx.Dp(menuTickGap) + 2 // over the label
	for i, want := range []string{"daily", "work"} {
		y := menuRows(gtx, box.Size.Y, len(items))[i]
		s := New(items, 1-i) // start on the other entry
		got := press(t, s, st, f32.Pt(float32(x), float32(y)), nil, true)
		if !got.chose {
			t.Errorf("row %d: press chose nothing (%v)", i, got)
		}
		if got.gotRemove {
			t.Errorf("row %d: a press on the label asked for a deletion", i)
		}
		if got := s.Selected().Value; got != want {
			t.Errorf("row %d: chose %q, want %q", i, got, want)
		}
	}
}
