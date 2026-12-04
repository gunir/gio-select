// SPDX-License-Identifier: MIT

package selects

import (
	"testing"
)

func profileItems() []Item {
	return []Item{
		{Label: "Daily", Value: "daily"},
		{Label: "Work", Value: "work", Removable: true},
		{Label: "Scratch", Value: "scratch", Removable: true},
	}
}

// TestRemovalIsNotAChoice is the promise the cross makes to the user: pressing it throws
// an entry away, it does not choose it. Choosing the profile a click deleted would be a
// switch to a file that is on its way out of the list.
func TestRemovalIsNotAChoice(t *testing.T) {
	s := New(profileItems(), 0)
	s.open = true

	s.remove(2)
	if s.Selected().Value != "daily" {
		t.Errorf("deleting Scratch moved the choice to %q", s.Selected().Value)
	}
	if s.changed {
		t.Error("a removal set the change flag, so Update would report a choice")
	}
	if s.IsOpen() {
		t.Error("the menu stayed open over a list that just lost an entry")
	}
	if s.Update(layoutGtx(200, 100)) {
		t.Error("Update reported a choice for a press of the cross")
	}

	gone, ok := s.Removed()
	if !ok {
		t.Fatal("the removal went unreported")
	}
	if gone.Value != "scratch" {
		t.Errorf("removed %q, want scratch", gone.Value)
	}
	// Consumed exactly once, like the change flag: one press is one deletion, and a
	// deletion retried on every frame would fail on the second try at best and remove
	// an innocent entry at worst.
	if _, ok := s.Removed(); ok {
		t.Error("the second Removed reported the deletion again")
	}
}

// TestNothingPendingIsReportedAsNothing: the zero Item is a legal entry, so "no removal"
// needs its own flag rather than an empty value to test against.
func TestNothingPendingIsReportedAsNothing(t *testing.T) {
	s := New(profileItems(), 0)
	if got, ok := s.Removed(); ok {
		t.Errorf("a widget that was never touched reports the removal of %q", got.Label)
	}
}

// TestAnEntryWithoutACrossCannotBeRemoved: the cross is the only way to ask, so an entry
// the caller did not mark removable is not deletable by any press, and out of range is
// not either.
func TestAnEntryWithoutACrossCannotBeRemoved(t *testing.T) {
	s := New(profileItems(), 0)
	s.remove(0)
	if _, ok := s.Removed(); ok {
		t.Error("Daily is not removable, yet its removal was reported")
	}
	s.remove(len(profileItems()))
	s.remove(-1)
	if _, ok := s.Removed(); ok {
		t.Error("an index outside the list reported a removal")
	}
}

// TestAnUnavailableEntryCanStillBeRemoved: being too stale to choose is not a reason to
// keep it, which is why Removable and Disabled are decided separately.
func TestAnUnavailableEntryCanStillBeRemoved(t *testing.T) {
	s := New([]Item{{Label: "broken", Value: "broken", Disabled: true, Removable: true}}, 0)
	s.remove(0)
	if gone, ok := s.Removed(); !ok || gone.Value != "broken" {
		t.Errorf("a disabled entry could not be removed (%q, %v)", gone.Value, ok)
	}
}

// TestCrossColumnIsSharedAndScaled pins the geometry: a menu of plain entries reserves
// nothing, and one with something to delete pays for the column in dp, so a window that
// scales its metrics scales the cross with its labels.
func TestCrossColumnIsSharedAndScaled(t *testing.T) {
	plain := []Item{{Label: "a"}, {Label: "b"}}
	if got := crossColumn(renderGtx(200, 200), plain); got != 0 {
		t.Errorf("a menu with nothing to delete reserved %d px", got)
	}
	if got := crossColumn(renderGtx(200, 200), nil); got != 0 {
		t.Errorf("an empty menu reserved %d px", got)
	}
	want := renderGtx(200, 200).Dp(menuBar + menuRemove + menuRemoveGap)
	if got := crossColumn(renderGtx(200, 200), profileItems()); got != want {
		t.Errorf("the column is %d px, want %d", got, want)
	}
	scaled := renderGtx(200, 200)
	scaled.Metric.PxPerDp = 2
	if got := crossColumn(scaled, profileItems()); got != 2*want {
		t.Errorf("at two px per dp the column is %d px, want %d", got, 2*want)
	}
}

// TestARemovableMenuStillFloats is the regression the whole overlay exists for, drawn
// again with the cross in it: the extra column and the marks are recorded inside the
// popup's macro, so the box must report the size of its closed state and the page under
// the menu must not move.
func TestARemovableMenuStillFloats(t *testing.T) {
	st := testStyle()
	gtx := renderGtx(600, 400)
	s := New(profileItems(), 0)

	closed := s.Layout(gtx, st)
	s.openMenu(gtx)
	if !s.IsOpen() {
		t.Fatal("the menu did not open")
	}
	open := s.Layout(gtx, st)
	if open.Size != closed.Size {
		t.Errorf("a showing menu changed the box from %v to %v", closed.Size, open.Size)
	}
	// The cross is laid out inside the deferred macro, so a transform left pushed would
	// move the rest of the frame rather than fail here; drawing the menu twice is how
	// that shows up as a test.
	if again := s.Layout(gtx, st); again.Size != closed.Size {
		t.Errorf("the second frame moved the box to %v", again.Size)
	}
}

// TestTheCrossIsNotWiderThanItsColumn: the menu grows by exactly the column it reserved,
// which is the arithmetic at the call site of crossColumn.
func TestTheCrossColumnIsPaidForOnce(t *testing.T) {
	st := testStyle()
	lk := st.resolve()
	gtx := renderGtx(600, 400)
	label := "a very long profile name"
	g := menuGeom{row: gtx.Dp(menuRow), padX: gtx.Dp(menuPadX), tick: gtx.Dp(menuTick), tickGap: gtx.Dp(menuTickGap)}
	wide := lk.textWidth(gtx, label) + g.indent() + g.padX

	plain := menuFit{wide: wide, row: g.row, min: gtx.Dp(menuMinW)}.size(1, 1)
	g.remove = crossColumn(gtx, profileItems())
	with := menuFit{wide: wide + g.remove, row: g.row, min: gtx.Dp(menuMinW)}.size(1, 1)

	if got := with.X - plain.X; got != g.remove {
		t.Errorf("the column cost %d px, want %d", got, g.remove)
	}
	if with.Y != plain.Y {
		t.Errorf("the column changed the menu's height: %d -> %d", plain.Y, with.Y)
	}
}
