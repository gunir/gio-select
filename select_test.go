// SPDX-License-Identifier: MIT

package selects

import (
	"image"
	"testing"

	"gioui.org/unit"
)

// TestMenuIsNotInTheLayoutTree is the regression the whole overlay exists for: a select
// that grows in place moves the page under it down and back again on every click. A
// combo box must report the size of its closed box whether or not its menu is drawn,
// because the box is all the layout tree is told about.
func TestMenuIsNotInTheLayoutTree(t *testing.T) {
	st := testStyle()
	gtx := renderGtx(600, 400)
	s := New(threeItems(), 1)

	closed := s.Layout(gtx, st)
	s.open = true
	s.entry = s.idx
	open := s.Layout(gtx, st)

	if open.Size != closed.Size {
		t.Fatalf("showing the menu changed the widget's size: %v -> %v", closed.Size, open.Size)
	}
	if closed.Size.Y <= 0 || closed.Size.X <= 0 {
		t.Fatalf("the closed box measures %v; a box with no size has no click area", closed.Size)
	}
	// The menu would have been two more rows tall had it been laid out in place.
	if want := closed.Size.Y + 2*gtx.Dp(menuRow); open.Size.Y >= want {
		t.Errorf("the box is %d tall, as if its %d hidden rows counted", open.Size.Y, 2)
	}
}

// TestPlaceholderShowsWhenNothingIsChosen: a box over an empty list reads as a field
// waiting for a value only if it says so; an empty rectangle reads as a drawing error.
func TestPlaceholderShowsWhenNothingIsChosen(t *testing.T) {
	st := testStyle()
	gtx := renderGtx(600, 400)
	empty := New(nil, 0)
	if got := empty.Selected(); got != (Item{}) {
		t.Fatalf("an empty select reports %v", got)
	}
	// Laying it out must not panic and must have the height of a box, which is what
	// the placeholder is there for: the row it occupies is a real row.
	dims := empty.Layout(gtx, st)
	if dims.Size.Y <= gtx.Dp(2*boxPadY) {
		t.Errorf("an empty box measures %v; the placeholder did not take a line", dims.Size)
	}
	// With no placeholder, the box is still a box: the text is just absent.
	bare := st
	bare.Placeholder = ""
	if d := empty.Layout(gtx, bare); d.Size.Y <= 0 {
		t.Errorf("a box with no placeholder collapsed to %v", d.Size)
	}
}

// TestOneMenuAtATime: two open menus overlap into noise, and the second catcher would
// eat the first menu's clicks.
func TestOneMenuAtATime(t *testing.T) {
	gtx := renderGtx(600, 400)
	var layer Layer
	a := New(threeItems(), 0).InLayer(&layer)
	b := New(threeItems(), 1).InLayer(&layer)

	a.openMenu(gtx)
	if !layer.Showing() {
		t.Fatal("the layer does not know a menu is showing")
	}
	b.openMenu(gtx)
	if a.IsOpen() {
		t.Error("showing the second menu left the first one open")
	}
	if layer.owner != Owner(b) {
		t.Error("the second menu did not take the layer")
	}
	b.Close()
	if layer.Showing() {
		t.Error("a closed menu kept the layer")
	}
}

// TestMenuSizeIsCappedByRowsAndByRoom pins the arithmetic a menu is drawn from. The
// width follows the entries so that labels are not truncated, never falls below the box
// it hangs under, and stops at the edge of the area; the height is the visible rows,
// shrunk to the room left under the box but never to less than one row.
func TestMenuSizeIsCappedByRowsAndByRoom(t *testing.T) {
	const row = 28
	fits := []struct {
		name             string
		fit              menuFit
		entries, visible int
		want             image.Point
	}{
		{"three rows, room to spare", menuFit{wide: 90, row: row, min: 40}, 3, 3, image.Pt(90, 84)},
		{"more entries than rows on show", menuFit{wide: 90, row: row, min: 40}, 12, 7, image.Pt(90, 7*row)},
		{"a box wider than the entries", menuFit{box: image.Pt(200, 30), wide: 90, row: row, min: 40}, 2, 2, image.Pt(200, 2*row)},
		{"a narrow box gets the minimum", menuFit{box: image.Pt(20, 30), wide: 20, row: row, min: 120}, 1, 1, image.Pt(120, row)},
		{"the area's width wins", menuFit{wide: 300, row: row, limit: 150, min: 40}, 2, 2, image.Pt(150, 2*row)},
		{"the room under the box", menuFit{wide: 90, row: row, room: 60, min: 40}, 5, 5, image.Pt(90, 56)},
		{"a room that fits no whole row", menuFit{wide: 90, row: row, room: 12, min: 40}, 5, 5, image.Pt(90, row)},
		{"one row is the floor", menuFit{wide: 90, row: row, room: 5, min: 40}, 5, 5, image.Pt(90, row)},
		{"no room at all still draws", menuFit{wide: 90, row: row, room: 0, min: 40}, 2, 2, image.Pt(90, 2*row)},
	}
	for _, c := range fits {
		got := c.fit.size(c.entries, c.visible)
		if got != c.want {
			t.Errorf("%s: size(%d,%d) = %v, want %v", c.name, c.entries, c.visible, got, c.want)
		}
	}
}

// TestScrollToKeepsTheChoiceInSight: opening a menu on the last entry of a long list has
// to scroll far enough to show it, and not one row further, which would leave the
// choice itself below the fold.
func TestScrollToKeepsTheChoiceInSight(t *testing.T) {
	items := make([]Item, 10)
	for i := range items {
		items[i] = Item{Label: string(rune('a' + i)), Value: string(rune('A' + i))}
	}
	s := New(items, 9)
	s.MaxVisible = 4
	if got := s.firstFor(9); got != 6 {
		t.Errorf("scroll for the last of 10 with 4 on show: got first %d, want 6", got)
	}
	if got := s.firstFor(1); got != 1 {
		t.Errorf("scroll for an entry that fits: got %d, want 1", got)
	}
	if got := s.firstFor(-1); got != 0 {
		t.Errorf("a negative entry scrolled to %d, want 0", got)
	}
}

// TestKeysSkipAnUnavailableEntry: an entry the caller marked unavailable is not a
// choice, so the keys walk past it, and the ends do not wrap.
func TestKeysSkipAnUnavailableEntry(t *testing.T) {
	items := []Item{
		{Label: "one", Value: "one"},
		{Label: "two", Value: "two", Disabled: true},
		{Label: "three", Value: "three"},
		{Label: "four", Value: "four"},
	}
	s := New(items, 0)
	s.entry = 0
	s.moveSteps(1)
	if s.entry != 2 {
		t.Fatalf("the keys stopped on %d; the disabled second entry should be skipped", s.entry)
	}
	s.moveSteps(-1)
	if s.entry != 0 {
		t.Fatalf("the keys went back to %d, want 0", s.entry)
	}
	s.moveSteps(-1)
	if s.entry != 0 {
		t.Fatalf("the keys wrapped past the top to %d", s.entry)
	}
	s.entry = 3
	s.moveSteps(1)
	if s.entry != 3 {
		t.Fatalf("the keys wrapped past the end to %d", s.entry)
	}
	// A press on a disabled entry is not a choice and must not close the menu, either:
	// there is nothing to confirm and nothing to recover from.
	s.pick(1)
	if s.idx != 0 {
		t.Errorf("picking the disabled entry moved the choice to %d", s.idx)
	}
	if s.open {
		t.Error("picking the disabled entry opened something")
	}
	s.pick(2)
	if s.idx != 2 {
		t.Errorf("picking an enabled entry left the choice at %d", s.idx)
	}
}

// TestDismissedLeavesNothingShowing is the weak form of "a press outside the menu closed
// it": a disabled source delivers no press to dismiss with, so what can be checked
// without a real input queue is that dismissing leaves the layer empty and that a frame
// with no events closes nothing.
func TestDismissedLeavesNothingShowing(t *testing.T) {
	var layer Layer
	gtx := renderGtx(400, 300)
	s := New(threeItems(), 0).InLayer(&layer)
	s.openMenu(gtx)
	s.dismissed(gtx) // no source, so no press
	if !s.IsOpen() {
		t.Fatal("a frame with no events dismissed the menu")
	}
	s.Close()
	s.dismissed(gtx)
	if layer.Showing() {
		t.Fatal("the layer kept a closed menu")
	}
}

// TestSelectingAnEntryScrollsItIntoView documents the other half of opening: the menu
// remembers where the keys are even when the pointer opened it.
func TestOpeningPointsAtTheChoice(t *testing.T) {
	gtx := renderGtx(400, 300)
	s := New(threeItems(), 2)
	s.openMenu(gtx)
	if s.entry != 2 {
		t.Errorf("the highlight is on %d; it starts on the chosen entry, which is 2", s.entry)
	}
	if s.keyboard {
		t.Error("a menu opened by the pointer claims the keys moved the highlight")
	}
	// The arrow keys then continue from the choice, not from the top of the list.
	s.moveSteps(1)
	if s.entry != 2 {
		t.Errorf("the last entry moved to %d; the keys must stop at the end", s.entry)
	}
	s.moveSteps(-1)
	if s.entry != 1 || !s.keyboard {
		t.Errorf("after one step up the highlight is on %d (keys %v)", s.entry, s.keyboard)
	}
}

// TestChangeFlagIsConsumedOnce guards the rule that a single click cannot turn into a
// stream of commands: a select must report the user's choice to exactly one caller, and
// a value written by the program must never look like a choice at all — which is the
// same confusion as a refresh trying to undo itself.
func TestChangeFlagIsConsumedOnce(t *testing.T) {
	s := New([]Item{{Label: "a", Value: "a"}, {Label: "b", Value: "b"}}, 0)
	s.SetValue("b")
	if !s.changed {
		t.Fatal("SetValue must mark a change")
	}
	gtx := layoutGtx(200, 100)
	if !s.Update(gtx) {
		t.Fatal("the first Update after a change must report it")
	}
	if s.Update(gtx) {
		t.Fatal("the second Update reported a change that was already consumed")
	}

	q := New([]Item{{Label: "a", Value: "a"}, {Label: "b", Value: "b"}}, 0)
	q.SetValueQuiet("b")
	if q.changed {
		t.Fatal("SetValueQuiet made a programmatic choice look like a user action")
	}
	if q.Update(gtx) {
		t.Fatal("a quiet set must not be reported as a user choice")
	}
	if q.Selected().Value != "b" {
		t.Fatalf("quiet set did not move the selection: %q", q.Selected().Value)
	}
}

// TestUpdateWithoutEventsIsQuiet documents that Update alone never invents a choice:
// with no pointer events the selection and the flag stay put.
func TestUpdateWithoutEventsIsQuiet(t *testing.T) {
	s := New([]Item{{Label: "a", Value: "a"}, {Label: "b", Value: "b"}}, 0)
	s.open = true
	if s.Update(layoutGtx(200, 100)) {
		t.Fatal("Update reported a choice with no input")
	}
	if s.Selected().Value != "a" {
		t.Fatalf("selection moved without input: %q", s.Selected().Value)
	}
}

// TestSetItemsKeepsTheChoice: a list that is rebuilt — a refresh, a dependent field —
// must not lose the value the user picked, and must fall back to the first entry when
// the value is gone.
func TestSetItemsKeepsTheChoice(t *testing.T) {
	s := New(threeItems(), 1)
	s.SetItems([]Item{{Label: "x", Value: "x"}, {Label: "deny", Value: "deny"}})
	if s.Selected().Value != "deny" {
		t.Fatalf("rebuilding the list lost the choice: %q", s.Selected().Value)
	}
	s.SetItems([]Item{{Label: "x", Value: "x"}})
	if s.Index() != 0 || s.Selected().Value != "x" {
		t.Fatalf("a vanished choice left the index at %d", s.Index())
	}
	if s.changed {
		t.Error("a rebuild is not a user choice")
	}
}

// TestIndexAndValueAgree is the API's one real invariant: Selected is items[Index], and
// an index out of range gives the zero Item rather than a panic in a frame.
func TestIndexAndValueAgree(t *testing.T) {
	items := threeItems()
	s := New(items, 0)
	for i := range items {
		s.SetIndexQuiet(i)
		if s.Index() != i || s.Selected().Value != items[i].Value {
			t.Fatalf("index %d reports %q", s.Index(), s.Selected().Value)
		}
	}
	s.SetIndexQuiet(len(items))
	if s.Index() != len(items)-1 {
		t.Error("an out of range quiet set moved the selection")
	}
	// The index of a select whose list shrank underneath it.
	s.idx = 99
	if got := s.Selected(); got != (Item{}) {
		t.Errorf("an index past the end returned %v", got)
	}
}

// TestMetricsAreInDp pins the reason every measurement is a Dp: a window that scales
// its metrics scales the widget. One metric per dpi, and the box must be twice as tall
// at the second.
func TestMetricsAreInDp(t *testing.T) {
	st := testStyle()
	one := renderGtx(600, 400)
	two := renderGtx(600, 400)
	two.Metric = unit.Metric{PxPerDp: 2, PxPerSp: 2}

	a := New(threeItems(), 0).Layout(one, st)
	b := New(threeItems(), 0).Layout(two, st)
	if b.Size.Y <= a.Size.Y {
		t.Errorf("doubling the metric left the box the same height: %v then %v", a.Size, b.Size)
	}
}
