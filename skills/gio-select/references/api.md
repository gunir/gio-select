# The surface, symbol by symbol

What each call is for, and the one thing about it that is not obvious from its name. For
signatures read the source or godoc; the comments there carry the reasoning.

## Contents

- [Select](#select) — construction, entries, value, requests, drawing
- [Layer](#layer) — the window's one popup slot
- [Style and Colors](#style-and-colors) — what a select draws with
- [Popup primitives](#popup-primitives) — the same floating for your own menus and tooltips
- [Order of calls in a frame](#order-of-calls-in-a-frame)

## Select

**Construction.** `New(items, idx)` returns a ready select: `MaxVisible` is 7, the menu scrolls
vertically, an `idx` out of range leaves entry 0 chosen. `InLayer(&popups)` puts it in the
window's popup slot and returns the select, so construction reads as one expression. A select
with no layer works too; it is simply not exclusive with anything.

**Entries.** `Item{Label, Value, Disabled, Removable}`. `Label` is what the box and the menu
show, `Value` is what your code wants — both are `string`. Nothing requires two entries to
differ in `Value`, but a quiet set picks the first match, so duplicates make a value ambiguous.
`Disabled` greys the row, eats its press without closing the menu, and the keys walk past it.
`Removable` adds the cross; the deletion it offers is decided apart from `Disabled`.

`SetItems` replaces the entries and keeps the choice when its `Value` survives, else falls back
to entry 0. It makes fresh click targets, so a press already on its way to an old target is
lost — which is why the caller compares before calling it. `Items` returns what the widget
holds, which is the thing to compare against.

**Value.** `Selected` reports the chosen `Item` (the zero `Item` over an empty list) and
`Index` its position. `SetValue`/`SetIndex` move the choice *and* report it as a user choice,
so the next `Update` says the user chose. `SetValueQuiet`/`SetIndexQuiet` move it alone and
return whether anything moved: use these to reflect state. A quiet set of a value that is not
among the entries does nothing at all — the box keeps showing the previous entry, which reads
as the wrong choice rather than as an empty box. Set the entries first.

**Requests.** `Update(gtx) bool` drains the frame's presses and keys, applies what was clicked,
and reports whether the user chose an entry — consuming the flag as it does so. Call it once
per frame, and read it as the only report of a choice. `Changed` reports the same flag *without*
consuming it: for greying out a Save button, not for a second read of the choice. `Removed`
reports the entry whose cross was pressed and consumes that request; a deletion never moves the
selection and closes the menu. `IsOpen` reports the menu; `Close` hides it and hands the popup
slot back.

**Keys.** While the menu is up the widget answers Up, Down, Home, End, Return, Space, on the
box's own keyboard focus — which the widget asks for as the menu opens, and which lands on the
frame *after* the open, so a key pressed in the same frame as the click that opened the menu is
not the menu's. Return chooses an entry and does not also toggle the box, because the keys are
read first and both halves of every key are drained. `Escape` is left to the application.

**Drawing.** `Layout(gtx, style)` draws the box and, while open, the menu, and returns the size
of the box alone: the menu is not in the layout tree. It also reads the press that missed the
menu, which is what closes it — so a select that stops being drawn stops hearing about presses.
`LayoutFunc(style)` wraps it as a `layout.Widget` for a flex child. Both must come after
`Update` in the frame, or the click is spent in their own event drain.

**`MaxVisible`** caps the menu in rows before it scrolls; zero lifts the cap. The room the
parent left under the box caps it too.

## Layer

One window's popup slot. `Show(o)` makes `o` the menu on screen, closing the previous owner;
`GiveBack(o)` releases a claim; `Showing()` answers before an application shortcut that a menu
would rather have eaten; `Clear()` closes whatever is showing. The zero value is ready. Keep one
per window in the state struct that owns the window, so its life is the window's.

Implement `Owner` (a single `Close()`) to share the slot with a tooltip, a context menu or a
floating panel of your own, so that two kinds of popup cannot both hold a catch-all press area.

## Style and Colors

A `Style` is a value, built from your theme and passed per layout call rather than owned by the
widget — which is what lets a live theme switch work without rebuilding widgets. `Theme` is the
only required field; a nil one panics in `resolve`, because the alternative is a nil shaper
three frames later. `TextSize` zero means the theme's. `Placeholder` is what the box shows when
the chosen entry has no label — in practice, when the list is empty; the zero value is an empty
box, which reads as a drawing mistake rather than as a field waiting for a value.

`Colors` names seven slots after what they are:

| Slot | What it paints |
| :-- | :-- |
| `Field` | the face of a closed box: an input, pressed into the page |
| `Surface` | the raised face: the menu lying over the page |
| `Line` | the hairline edge of box and menu alike |
| `Text` | any label that can be picked |
| `Muted` | the placeholder, a disabled entry, the arrow at rest |
| `Accent` | the box the interface is answering, and the tick of the chosen entry |
| `Remove` | the cross of a deletable entry; quiet until hovered |

A zero colour is derived from material's four-colour palette, which is how an unset `Surface`
comes out the same colour as the page it floats over. Name all seven.

`Colors.BoxFace()` and `Colors.MenuFace()` are the two faces the widget derives on its own — a
live box and a hovered row, each a measured wash of the accent over a face. They are exported
so a contract test can measure them for every theme, which is how a hovered row that nobody can
read is caught before a user finds it.

## Popup primitives

The mechanism under the widget, exported because nothing about it is specific to a combo box:

- `Popup(gtx, w)` lays `w` out at the caller's position and defers it to the end of the frame:
  drawn over everything, hit-tested where it was laid out, absent from the layout tree.
- `CatchPresses(gtx, tag)` makes `tag` the receiver of presses anywhere in the window, for as
  long as the enclosing scope lasts. Call it inside `Popup` and before the popup's own areas, so
  the popup answers first and the page behind answers to neither. Pass the address of a
  `struct{ _ byte }` field of yours: a handler's identity is the value handed to `event.Op`, and
  the blank field makes it a distinct address rather than a shared empty one.
- `Measure(gtx, w)` lays `w` out into a macro that is thrown away and reports its dimensions —
  the only way to know how wide a label will come out, since Gio text has no metrics to ask. It
  ignores the parent's width, so nothing wraps.

Those three are how a combo box gets a menu that floats, and the same three give a tooltip, a
context menu or a rename-on-double-click box one.

## Order of calls in a frame

```go
// once, at construction
s := selects.New(items, i).InLayer(&popups)

// each frame, in this order
if listChanged   { s.SetItems(items) }        // state in: before the read, so a fresh
s.SetValueQuiet(currentFromState)              // press is not aimed at a dead target
if s.Update(gtx) { /* the user chose */ }      // the only consumer of the choice
if gone, ok := s.Removed(); ok { /* the user deleted */ }
layout.Rigid(s.LayoutFunc(style))              // draw last: it drains the click queue

// on Escape, and from every place a page changes
popups.Clear()
```
