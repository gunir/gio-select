// SPDX-License-Identifier: MIT

package selects

import (
	"testing"
)

// owner is a popup of the test's own: the layer must work for anything that can be
// dismissed, not only for a Select.
type owner struct {
	name   string
	closes int
}

func (o *owner) Close() { o.closes++ }

func TestLayerKeepsOneOwner(t *testing.T) {
	var l Layer
	a, b := &owner{name: "a"}, &owner{name: "b"}

	l.Show(a)
	l.Show(a) // the same owner again must not be told to close itself
	if a.closes != 0 {
		t.Errorf("a closed itself %d times after being shown twice", a.closes)
	}
	l.Show(b)
	if a.closes != 1 {
		t.Errorf("a was closed %d times, want 1", a.closes)
	}
	if !l.Showing() {
		t.Error("the layer forgot it had a popup")
	}
	// Giving back is only yours to do while you hold it.
	l.GiveBack(a)
	if l.owner != Owner(b) {
		t.Error("giving back the wrong owner released the layer")
	}
	l.Clear()
	if l.Showing() || a.closes != 1 || b.closes != 1 {
		t.Errorf("clear closed the wrong widget: a %d, b %d, want 1 and 1", a.closes, b.closes)
	}
	l.Clear() // twice is not an error
}

// TestSelectGivesTheLayerBack: a select closed by its own Escape key, by picking an
// entry, or by the layer, must leave the slot empty either way. A leftover owner keeps a
// catch-all press area alive, which eats the next click.
func TestSelectGivesTheLayerBack(t *testing.T) {
	gtx := renderGtx(400, 300)
	var l Layer
	s := New(threeItems(), 0).InLayer(&l)
	s.openMenu(gtx)
	if l.owner != Owner(s) {
		t.Fatal("the menu did not take the layer")
	}
	s.Close()
	if l.Showing() {
		t.Fatal("Close left the layer claimed")
	}
	// The other two ways out: pick, and the layer itself.
	s.openMenu(gtx)
	s.pick(1)
	if l.Showing() || s.IsOpen() {
		t.Fatal("picking an entry left a menu showing")
	}
	s.openMenu(gtx)
	l.Clear()
	if s.IsOpen() {
		t.Fatal("the layer closed the select but the select still thinks it is open")
	}
	// A select with no layer is exclusive with nothing, and closing is still safe.
	free := New(threeItems(), 0)
	free.Close()
}

// TestMeasureIgnoresTheParentsWidth: measuring is how a menu finds out how wide its
// labels are, and the parent's constraint is the width the menu must not exceed — so
// measuring must never wrap. A label measured at 20px and at 2000px that came out equal
// would mean the measurement is a constant, which no shaper does; the point is that the
// narrow one is the full width.
func TestMeasureIgnoresTheParentsWidth(t *testing.T) {
	lk := testStyle().resolve()
	const txt = "a label long enough to wrap"
	narrow := renderGtx(20, 20)
	wide := renderGtx(2000, 200)
	if got := Measure(narrow, lk.label(txt, lk.text)).Size.X; got <= 0 {
		t.Errorf("measuring in a 20px box gave %d", got)
	}
	n := Measure(narrow, lk.label(txt, lk.text)).Size.X
	w := Measure(wide, lk.label(txt, lk.text)).Size.X
	if n != w {
		t.Errorf("the label measured %d at 20px and %d at 2000px; it wrapped", n, w)
	}
	// And a widget's size, not the caller's: textWidth is a width the menu is drawn to.
	if tw := lk.textWidth(wide, txt); tw != w {
		t.Errorf("textWidth returned %d, the measured label %d", tw, w)
	}
}
