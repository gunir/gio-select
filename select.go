// SPDX-License-Identifier: MIT

package selects

import (
	"image"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// The measurements of a combo box and of the menu that hangs under it. All dp and sp,
// so a window that scales its metrics scales the widget the way it scales text.
const (
	// boxCorner rounds the closed box and the menu, so the two read as one control in
	// two states.
	boxCorner = unit.Dp(5)
	boxPadY   = unit.Dp(5)
	boxPadX   = unit.Dp(9)
	// menuRow is one entry's height; menuGap is the air between the box and the menu,
	// which is what makes the menu look like it is resting on the page.
	menuRow     = unit.Dp(28)
	menuGap     = unit.Dp(3)
	menuPadX    = unit.Dp(8)
	menuTick    = unit.Dp(11)
	menuTickGap = unit.Dp(5)
	menuMinW    = unit.Dp(120)
	// menuRemove is the square a removable entry's cross is drawn in, menuRemoveGap the
	// air between it and the label, and menuRemoveSide the width of the cross itself.
	menuRemove     = unit.Dp(20)
	menuRemoveGap  = unit.Dp(6)
	menuRemoveSide = unit.Dp(8)
	// menuBar is the band the menu leaves to material's scroll indicator, which is its own
	// drag area: a cross drawn inside it would be pressed by the bar, not by the entry.
	menuBar = unit.Dp(10)
)

// Item is one entry of a Select.
type Item struct {
	Label string
	// Value carries whatever the caller needs; a Select does not interpret it and does
	// not require that the values be distinct, although SetValue picks the first entry
	// that matches.
	Value string
	// Disabled greys the entry out, for a choice the application cannot honour — an
	// option a version of the tool behind the interface does not understand, say. A
	// disabled entry cannot be clicked and the keys walk past it.
	Disabled bool
	// Removable marks an entry the caller can also forget, not merely choose: a saved
	// profile, a filter list, a device. The menu draws a cross at the end of such an
	// entry, and pressing it is reported by [Select.Removed] instead of moving the
	// choice. It is offered independently of Disabled: an entry too stale to select may
	// still deserve deletion.
	Removable bool
}

// Select is a combo box: a closed box showing the choice, and a menu that floats over
// the page when the box is clicked.
//
// Only the box is in the layout tree; the menu is recorded at the box's position and
// deferred to the end of the frame (see popup.go). Opening a menu therefore moves
// nothing but the menu, and a press that misses it closes it without also pressing
// whatever was underneath.
//
// A Select holds the state of one control: the entries, the chosen one, the highlight,
// the change flag. It is not safe for use from two goroutines, like every gioui widget,
// and one Select must be laid out by exactly one caller per frame.
type Select struct {
	items []Item
	// layer is the popup slot the menu borrows, and the reason two selects cannot be
	// open at once. A select with no layer still works; it is simply not exclusive with
	// anything.
	layer *Layer

	// box is the closed control: the only part of the widget in the layout tree.
	box widget.Clickable
	// panel is the menu's frame, an area of its own so that a press on the air between
	// two entries belongs to the menu rather than to the page underneath.
	panel widget.Clickable
	// catch is the tag of the invisible catcher that dismisses the menu. A handler's
	// identity in gioui is the value handed to event.Op, so this is addressed rather
	// than read; the byte is so that it is a distinct address, not a shared empty one.
	catch struct{ _ byte }
	// rows holds one click target per entry, made by SetItems.
	rows []widget.Clickable
	// removers holds one click target per entry as well, used only by the entries that are
	// [Item.Removable]. Each is a sibling of its row rather than a child of it, which is
	// what makes a press on the cross a deletion alone: gioui hands a press to the area it
	// hit and to every area enclosing that one, so a nested button would hear its row too.
	removers []widget.Clickable
	list     widget.List

	idx int
	// entry is the row the menu points at; keyboard says whether the keys or the
	// pointer moved it last.
	entry    int
	keyboard bool
	open     bool
	changed  bool
	// removal is the entry whose cross was pressed, and wantRemoval says there is one:
	// the zero Item may be a real entry, so it cannot stand for "nothing pending".
	removal     Item
	wantRemoval bool
	// MaxVisible caps the height of the menu in rows. Below that many entries the menu
	// scrolls. Zero means no cap.
	MaxVisible int
}

// New builds a select showing items with idx chosen.
func New(items []Item, idx int) *Select {
	s := &Select{MaxVisible: 7}
	s.list.Axis = layout.Vertical // the zero Axis is horizontal
	s.SetItems(items)
	if idx >= 0 && idx < len(items) {
		s.idx = idx
	}
	return s
}

// InLayer puts the select in a window's popup slot, so that opening this menu closes
// the one that was open. It returns the select, so a construction site reads as one
// expression: New(items, 0).InLayer(&popups).
func (s *Select) InLayer(l *Layer) *Select {
	s.layer = l
	return s
}

// SetItems replaces the entries, keeping the selection when it still exists.
func (s *Select) SetItems(items []Item) {
	keep := s.Selected().Value
	s.items = items
	s.rows = make([]widget.Clickable, len(items))
	s.removers = make([]widget.Clickable, len(items))
	s.idx = 0
	for i, it := range items {
		if it.Value == keep {
			s.idx = i
		}
	}
}

// Items returns the entries.
func (s *Select) Items() []Item { return s.items }

// Selected reports the chosen entry (the zero Item when the list is empty).
func (s *Select) Selected() Item {
	if s.idx < 0 || s.idx >= len(s.items) {
		return Item{}
	}
	return s.items[s.idx]
}

// Index returns the chosen position.
func (s *Select) Index() int { return s.idx }

// SetIndex chooses an entry programmatically (used when a form is prefilled).
// Choosing this way is a user action only when the widget already had focus, which the
// callers above are responsible for; the quiet variants below are for reflecting state.
func (s *Select) SetIndex(i int) {
	if s.SetIndexQuiet(i) {
		s.changed = true
	}
}

// SetIndexQuiet moves the selection without making it look as if the user did it. This
// matters: a refresh that lands a new value in a select must not turn into a mutation
// the application then tries to undo.
func (s *Select) SetIndexQuiet(i int) bool {
	if i >= 0 && i < len(s.items) && i != s.idx {
		s.idx = i
		return true
	}
	return false
}

// SetValue chooses the entry with the given value, ignoring values not present.
func (s *Select) SetValue(v string) {
	if s.SetValueQuiet(v) {
		s.changed = true
	}
}

// SetValueQuiet chooses an entry without marking it as a user choice.
func (s *Select) SetValueQuiet(v string) bool {
	for i, it := range s.items {
		if it.Value == v {
			return s.SetIndexQuiet(i)
		}
	}
	return false
}

// Removed reports the entry whose cross was pressed since the previous Update, and
// consumes the request. A removal is not a choice: Update says nothing about it and the
// selection does not move, so a caller that offers removable entries has to ask here as
// well as about the choice.
func (s *Select) Removed() (Item, bool) {
	if !s.wantRemoval {
		return Item{}, false
	}
	it := s.removal
	s.removal, s.wantRemoval = Item{}, false
	return it, true
}

// Changed reports a user selection that Update has not consumed yet. It does not
// clear: Update is the single consumer, so a widget cannot be asked twice.
func (s *Select) Changed() bool { return s.changed }

// IsOpen reports whether the menu is showing.
func (s *Select) IsOpen() bool { return s.open }

// Close hides the menu, which is what an application's Escape key calls, and what the
// layer calls when another widget takes the slot. A menu belongs to the page it was
// asked for, so also call it when that page goes away.
func (s *Select) Close() {
	if !s.open {
		return
	}
	s.open = false
	// A menu that hides itself also gives the slot back.
	if s.layer != nil {
		s.layer.GiveBack(s)
	}
}

// openMenu shows the menu pointing at the current choice, and puts the keyboard focus
// on the box: a menu that answers the arrow keys has to know which widget to take them
// from, and a box that is not drawn as focused is a menu nobody can reach.
func (s *Select) openMenu(gtx layout.Context) {
	if s.layer != nil {
		s.layer.Show(s)
	}
	gtx.Execute(key.FocusCmd{Tag: &s.box})
	s.open = true
	s.entry = s.idx
	s.keyboard = false
	// The chosen entry has to be on screen, not merely in the list.
	s.list.ScrollTo(s.firstFor(s.idx))
}

// firstFor returns the row the menu should scroll to so that entry i is visible.
func (s *Select) firstFor(i int) int {
	if s.MaxVisible > 0 && i > len(s.items)-s.MaxVisible {
		i = len(s.items) - s.MaxVisible
	}
	if i < 0 {
		i = 0
	}
	return i
}

// pick takes entry i as the choice, unless the entry is one the caller marked
// unavailable. A disabled entry eats the press without choosing anything and without
// closing the menu: the click was not a mistake to recover from.
func (s *Select) pick(i int) {
	if i < 0 || i >= len(s.items) || s.items[i].Disabled {
		return
	}
	if i != s.idx {
		s.idx = i
		s.changed = true
	}
	s.Close()
}

// remove takes the press of entry i's cross as a request to delete it. It is the one
// press that must not become a choice: the entry being thrown away is not the entry the
// user wants to use, so the selection stays where it was. The menu closes all the same,
// because the list it shows just changed underneath it.
func (s *Select) remove(i int) {
	if i < 0 || i >= len(s.items) || !s.items[i].Removable {
		return
	}
	s.removal, s.wantRemoval = s.items[i], true
	s.Close()
}

// moveSteps slides the highlight by delta, over the entries that cannot be chosen, and
// stops at both ends rather than wrapping: a menu that wraps is a menu whose end you
// cannot find.
func (s *Select) moveSteps(delta int) {
	i := s.entry
	for n := 0; n < len(s.items); n++ {
		next := i + delta
		if next < 0 || next >= len(s.items) {
			return
		}
		i = next
		if !s.items[i].Disabled {
			break
		}
	}
	s.entry, s.keyboard = i, true
}

// keys answers the keys a showing menu owns, and reports whether it took one.
//
// Reading a key here, before the box is asked, is what keeps Enter from choosing an
// entry and then toggling the box: widget.Clickable turns a focused Return or Space into
// a click, and the first reader of a key event is the only one that sees it.
func (s *Select) keys(gtx layout.Context) bool {
	if !s.open {
		return false
	}
	handled := false
	for _, n := range []key.Name{key.NameDownArrow, key.NameUpArrow, key.NameHome, key.NameEnd,
		key.NameReturn, key.NameSpace} {
		for {
			ev, ok := gtx.Event(key.Filter{Focus: &s.box, Name: n})
			if !ok {
				break
			}
			k, isKey := ev.(key.Event)
			if !isKey {
				continue
			}
			handled = true
			// A key moving the highlight answers on the way down, and both halves of
			// every key are read: leaving the release for the box would turn the Return
			// that chose an entry into a click that opens the menu again.
			if k.State != key.Press {
				continue
			}
			switch n {
			case key.NameDownArrow:
				s.moveSteps(1)
			case key.NameUpArrow:
				s.moveSteps(-1)
			case key.NameHome:
				s.entry, s.keyboard = 0, true
			case key.NameEnd:
				s.entry, s.keyboard = len(s.items)-1, true
			default:
				s.pick(s.entry)
			}
		}
	}
	return handled
}

// Update consumes pointer events and reports whether the user chose an entry since the
// previous call. It is the only place the change flag is cleared.
func (s *Select) Update(gtx layout.Context) bool {
	// Keys while the menu shows, pointer and keys-to-open otherwise.
	s.keys(gtx)
	if s.box.Clicked(gtx) {
		if s.open {
			s.Close()
		} else {
			s.openMenu(gtx)
		}
	}
	// Drained and discarded: a press on the menu's frame is the menu's business.
	s.panel.Clicked(gtx)
	for i := range s.rows {
		if s.rows[i].Clicked(gtx) {
			s.pick(i)
		}
	}
	for i := range s.removers {
		if s.removers[i].Clicked(gtx) {
			s.remove(i)
		}
	}
	// Consumed here: the flag must report one choice once, not on every frame.
	// Returning it uncleared turned a single click into a stream of commands and filled
	// the application's queue, which is the failure this widget was written to avoid.
	c := s.changed
	s.changed = false
	return c
}

// LayoutFunc adapts Layout to a layout.Widget, the shape a Flex child wants.
func (s *Select) LayoutFunc(st Style) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return s.Layout(gtx, st) }
}

// Layout draws the box, and the menu over the page while it is open. The returned size
// is the box alone: the menu is not in the layout tree, which is the whole point.
func (s *Select) Layout(gtx layout.Context, st Style) layout.Dimensions {
	lk := st.resolve()
	s.dismissed(gtx)
	dims := s.layoutBox(gtx, lk)
	if s.open && len(s.items) > 0 {
		s.layoutMenu(gtx, lk, dims.Size)
	}
	return dims
}

// dismissed closes the menu when a press landed outside it. The catcher's area only
// exists while the menu is drawn, so this sees the press one frame after it happened,
// which is how every gioui widget sees its events.
func (s *Select) dismissed(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &s.catch, Kinds: pointer.Press})
		if !ok {
			return
		}
		if _, isPress := ev.(pointer.Event); !isPress {
			continue
		}
		s.Close()
		// The press went somewhere else, so the keyboard goes with it: a box left edged
		// in accent after a click elsewhere would claim an attention the click took.
		gtx.Execute(key.FocusCmd{})
		return
	}
}

// layoutBox draws the closed control.
//
// It is drawn rather than material.Button'd on purpose. A combo box is an input, and an
// input has a face and an edge; a borderless grey rectangle with a caret in it is
// indistinguishable from a push button, which is what a naive implementation draws.
func (s *Select) layoutBox(gtx layout.Context, lk look) layout.Dimensions {
	txt := s.Selected().Label
	if txt == "" {
		txt = lk.placeholder
	}
	edge, face, fg, arrow := lk.line, lk.colors.Field, lk.text, lk.muted
	// An open or focused box is the one the interface is answering, so it takes the
	// accent edge and a face washed with the accent: still a field, because a field
	// that changes colour class when it wakes up stops reading as an input.
	focused := gtx.Enabled() && gtx.Focused(&s.box)
	switch {
	case !gtx.Enabled():
		edge, face, fg, arrow = lk.line, lk.face, lk.muted, lk.muted
	case s.open || focused:
		edge, face, arrow = lk.accent, lk.boxFace, lk.accent
	case s.box.Hovered():
		face, arrow = lk.boxFace, lk.text
	}
	return s.box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		padX, padY := gtx.Dp(boxPadX), gtx.Dp(boxPadY)
		inner := gtx
		inner.Constraints = layout.Constraints{
			Max: gtx.Constraints.Max.Sub(image.Pt(2*padX, 2*padY)),
		}
		// The label is recorded, the box painted behind it, and the label drawn last:
		// the box's size comes from its content, and paint order is the other way round.
		m := op.Record(gtx.Ops)
		body := layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(5)}.Layout(inner,
			layout.Rigid(lk.label(txt, fg)),
			layout.Rigid(caret{col: arrow, up: s.open, side: unit.Dp(9)}.Layout),
		)
		call := m.Stop()
		size := body.Size.Add(image.Pt(2*padX, 2*padY))
		paintBox(gtx, size, edge, face, boxCorner)
		defer op.Offset(image.Pt(padX, padY)).Push(gtx.Ops).Pop()
		call.Add(gtx.Ops)
		return layout.Dimensions{Size: size, Baseline: body.Baseline + padY}
	})
}

// menuGeom is the geometry every entry of a showing menu is drawn to.
type menuGeom struct {
	// width is the menu's, row one entry's height, and the rest the columns inside an
	// entry. remove is the whole right-hand column — cross and the air before it — and
	// is zero when no entry of this menu can be deleted.
	width, row, padX, tick, tickGap, remove int
}

// indent is where an entry's label starts.
func (g menuGeom) indent() int { return g.padX + g.tick + g.tickGap }

// menuFit is what a menu's size is decided from: the box it hangs under, the widest
// entry, and the room the box's parent left it.
type menuFit struct {
	box   image.Point
	wide  int // the widest entry, including the columns in front of its label
	row   int // one entry's height
	room  int // px under the box; 0 means the parent set no limit
	limit int // px the parent allows across; 0 means no limit
	min   int // the narrowest menu worth drawing
}

// size returns the menu for entries rows, of which at most visible are on show at once.
// The width follows the entries, never the box alone: a menu narrower than its own
// labels is a menu that truncates them, which is how a device list ends up reading
// "en0", "en1", "en…".
func (f menuFit) size(entries, visible int) image.Point {
	if visible > entries {
		visible = entries
	}
	if visible < 1 {
		visible = 1
	}
	w := f.wide
	if w < f.box.X {
		w = f.box.X
	}
	if w < f.min {
		w = f.min
	}
	if f.limit > 0 && w > f.limit {
		w = f.limit
	}
	h := visible * f.row
	if f.room > 0 && h > f.room {
		// Whole rows only: a menu that shows half an entry reads as a drawing mistake,
		// so the room is rounded down to the rows that fit inside it.
		h = f.room / f.row * f.row
	}
	// One row is the smallest thing worth drawing; below that the menu would be a line
	// under the box rather than a menu.
	if h < f.row {
		h = f.row
	}
	return image.Pt(w, h)
}

// layoutMenu draws the menu over the page, hanging below the box of size box.
//
// The menu is measured before it is drawn: an entry has to know the menu's width so its
// highlight spans the menu instead of hugging its label, and the list has to know its
// own height so it knows which rows fit. gioui offers no measurement of text, so this
// lays the labels out into macros and throws the macros away.
func (s *Select) layoutMenu(gtx layout.Context, lk look, box image.Point) {
	// The room under the box, measured in the box's own coordinate space, which is the
	// space the menu will be drawn into because the popup is recorded here. A
	// constraint of zero means the parent set no limit.
	room := gtx.Constraints.Max.Y
	if room > 0 {
		room -= box.Y + gtx.Dp(menuGap)
		if room < 0 {
			room = 0
		}
	}
	g := menuGeom{
		row:     gtx.Dp(menuRow),
		padX:    gtx.Dp(menuPadX),
		tick:    gtx.Dp(menuTick),
		tickGap: gtx.Dp(menuTickGap),
	}
	// One removable entry is enough to reserve the column for the whole menu.
	g.remove = crossColumn(gtx, s.items)
	// As wide as the widest entry that fits on screen, at least as wide as the box, and
	// never wider than the window.
	visible := len(s.items)
	if s.MaxVisible > 0 && visible > s.MaxVisible {
		visible = s.MaxVisible
	}
	wide := 0
	for i := 0; i < visible; i++ {
		if w := lk.textWidth(gtx, s.items[i].Label); w > wide {
			wide = w
		}
	}
	fit := menuFit{
		box:   box,
		wide:  wide + g.indent() + g.padX + g.remove,
		row:   g.row,
		room:  room,
		limit: gtx.Constraints.Max.X,
		min:   gtx.Dp(menuMinW),
	}
	size := fit.size(len(s.items), visible)
	g.width = size.X
	height := size.Y

	Popup(gtx, func(gtx layout.Context) layout.Dimensions {
		// Registered before the menu, and therefore searched after it: the menu's
		// entries win, and the page behind loses to both. This is what keeps a click
		// that dismisses a menu from also pressing the control under it.
		CatchPresses(gtx, &s.catch)
		// The menu hangs below the box, in the space the popup was recorded at.
		defer op.Offset(image.Pt(0, box.Y+gtx.Dp(menuGap))).Push(gtx.Ops).Pop()
		return s.panel.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(g.width, height)
			gtx.Constraints = layout.Exact(size)
			// The panel is the theme's raised face with an edge, which is how it reads
			// as something lying on top of the page rather than part of it.
			paintBox(gtx, size, lk.line, lk.face, boxCorner)
			if s.keyboard {
				// Keep the row the keys are on in view while they move it.
				s.list.ScrollTo(s.firstFor(s.entry))
			}
			lst := material.List(lk.th, &s.list)
			// The indicator floats instead of taking a gutter, so the entries span the menu
			// and the band it would reserve stays free for the crosses.
			lst.AnchorStrategy = material.Overlay
			lst.Layout(gtx, len(s.items),
				func(lgtx layout.Context, i int) layout.Dimensions {
					return s.layoutRow(lgtx, lk, g, i)
				})
			return layout.Dimensions{Size: size}
		})
	})
}

// crossColumn is the width a menu reserves at the end of its rows for the crosses of
// its removable entries, and zero when nothing in it can be deleted. One removable
// entry reserves it for all of them: crosses that wander from row to row read as
// decoration rather than as buttons.
func crossColumn(gtx layout.Context, items []Item) int {
	for _, it := range items {
		if it.Removable {
			return gtx.Dp(menuBar) + gtx.Dp(menuRemove) + gtx.Dp(menuRemoveGap)
		}
	}
	return 0
}

// crossX is where a removable entry's cross column starts: clear of the band the scroll
// indicator occupies at the right edge of the menu.
func crossX(gtx layout.Context, g menuGeom) int {
	return g.width - gtx.Dp(menuBar) - gtx.Dp(menuRemove)
}

// layoutRow draws one entry of a showing menu: the mark of the current choice, the
// label, the cross of an entry that can be deleted, and the highlight of the entry the
// pointer or the keys are on.
//
// The row and the cross are laid out as siblings rather than one inside the other, and the
// cross second. That order is what makes a press on the cross a deletion alone: gioui hands
// a press to the area hit and to every area enclosing it, so a button nested in a row would
// hear the row's choice as well, while a sibling lower than the topmost hit is passed over.
func (s *Select) layoutRow(gtx layout.Context, lk look, g menuGeom, i int) layout.Dimensions {
	removable := s.items[i].Removable && i < len(s.removers)
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return s.rows[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return s.layoutRowBody(gtx, lk, g, i, removable)
			})
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			if !removable {
				return layout.Dimensions{}
			}
			return s.layoutRemover(gtx, lk, g, i)
		}),
	)
}

// layoutRowBody draws the entry inside its row: the tick, the label and the highlight.
func (s *Select) layoutRowBody(gtx layout.Context, lk look, g menuGeom, i int, removable bool) layout.Dimensions {
	it := s.items[i]
	// The cross is a sibling of the row, so a pointer over it leaves the row cold; ask
	// both, or the highlight would go out from under the cursor as it reaches the cross.
	hot := s.rows[i].Hovered() || (removable && s.removers[i].Hovered())
	if hot {
		// The pointer leads the keys while it moves, so an arrow key continues from
		// wherever the mouse left the menu.
		s.entry, s.keyboard = i, false
	}
	on := hot || (s.keyboard && i == s.entry)
	chosen := i == s.idx
	fg, mark := lk.text, lk.muted
	switch {
	case it.Disabled:
		fg, mark = lk.muted, lk.muted
	case chosen:
		mark = lk.accent
	}
	m := op.Record(gtx.Ops)
	inner := gtx
	// A menu clamped to a narrow window can leave less room behind the entry's own
	// columns than a label needs; keep two characters' worth rather than hand the
	// shaper a negative width to wrap inside.
	across := g.width - g.indent() - g.padX
	if removable {
		across -= g.remove
	}
	if least := gtx.Dp(unit.Dp(24)); across < least {
		across = least
	}
	inner.Constraints = layout.Constraints{
		Max: image.Pt(across, g.row),
	}
	body := layout.Flex{Alignment: layout.Middle, Gap: g.tickGap}.Layout(inner,
		layout.Rigid(checkMark{col: mark, on: chosen, size: g.tick}.Layout),
		layout.Rigid(lk.label(it.Label, fg)),
	)
	call := m.Stop()
	if on && !it.Disabled {
		// The highlight is painted before the label is added, so the label ends up on
		// top of it.
		paintFill(gtx, image.Pt(g.width, g.row), lk.menuFace, boxCorner)
	}
	dy := (g.row - body.Size.Y) / 2
	if dy < 0 {
		dy = 0
	}
	shift := op.Offset(image.Pt(g.indent(), dy)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	shift.Pop()
	return layout.Dimensions{Size: image.Pt(g.width, g.row), Baseline: body.Baseline + dy}
}

// layoutRemover draws the cross at the end of a removable entry, in the column the menu
// reserved for it and clear of the scroll indicator's band.
func (s *Select) layoutRemover(gtx layout.Context, lk look, g menuGeom, i int) layout.Dimensions {
	box := gtx.Dp(menuRemove)
	size := image.Pt(box, g.row)
	shift := op.Offset(image.Pt(crossX(gtx, g), 0)).Push(gtx.Ops)
	defer shift.Pop()
	return s.removers[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(size)
		col := lk.remove
		if s.removers[i].Pressed() {
			col = lk.accent
		} else if s.removers[i].Hovered() {
			col = lk.text
		}
		side := gtx.Dp(menuRemoveSide)
		mark := op.Offset(image.Pt((box-side)/2, (g.row-side)/2)).Push(gtx.Ops)
		crossMark{col: col, size: side}.Layout(gtx)
		mark.Pop()
		return layout.Dimensions{Size: size}
	})
}
