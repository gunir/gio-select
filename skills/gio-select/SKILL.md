---
name: gio-select
description: "Use github.com/gunir/gio-select (package `selects`) — a Gio combo box whose menu floats over the page instead of reflowing it. Use when adding or fixing a Gio dropdown, combo box or filter picker; when opening a menu moves the table, log or form beneath it; when a click that dismisses a menu also fires the control behind it; when a click needs two tries or submits several commands; or when a select must reflect application state without the application mistaking the refresh for a user edit."
framework: gio
triggers: gio-select, combo box, combobox, dropdown, selects.Select, selects.Layer, popup layer
---

# Gio combo box: github.com/gunir/gio-select

gioui lays a widget out where it sits in the tree, so a widget that grows grows the tree: a
dropdown that opens in place shoves the content below it down, and pulls it back on the next
click. `gio-select` is a combo box whose menu **floats**. The closed box is the only thing in
the layout tree; the menu is recorded at the box's position into an op macro deferred to the
end of the frame, so it draws over everything and moves nothing.

Import it as `"github.com/gunir/gio-select"`, and refer to it as `selects`: the package name is
not the last element of the path. `Item.Value` and every setter take `string`.

## Who owns what

| Owner | What |
| :-- | :-- |
| the widget | its click targets, open and closed, the highlight, the menu scroll, the change flag, the deletion request, the arrow/Home/End/Return/Space keys |
| you | the entries, the value the box stands for, where a choice is consumed, `Escape`, the page the box lives on, the `Style` |

Hand the widget a **Layer** (`selects.Layer`) and it owns the window's one popup slot as well:
showing this menu closes the one that was open. Two menus on screen is noise, and a second
catch-all press area steals the first menu's clicks.

## The four lines

```go
// built once, beside the state it stands for
var popups selects.Layer                          // one per window
profile := selects.New(items, 0).InLayer(&popups) // items: []selects.Item

// read the frame's requests, then draw. Never the other way round.
if profile.Update(gtx) {                          // one click, reported once
    load(profile.Selected().Value)
}
if gone, ok := profile.Removed(); ok {            // a deletion is not a choice
    forget(gone.Value)
}
layout.Rigid(profile.LayoutFunc(style))            // returns the size of the closed box
```

Read before you draw: a `widget.Clickable` consumes its own events while it is being laid
out, so an `Update` called after `Layout` finds an empty queue and the click has to be pressed
again. Apps with a separate update pass get this right by construction; apps that handle
events inside `Layout` must keep the order of the snippet above within the function.

## Wire it into an existing app

Each step says what the code looks like when it is done. Do them in order.

1. **One layer per window.** Declare `popups selects.Layer` in the struct holding the
   window's UI state and pass `&popups` to every `InLayer` in that window. Done when each
   `selects.New` call site can be named and every one of them ends in `.InLayer`.
2. **One select, built once, where its state lives.** A field of the widget or form struct
   that shows it, set in the constructor or an `Init…`. Done when the only `selects.New` in
   the package is in a constructor.
3. **Map the palette once, completely.** One function returning `selects.Style`, naming all
   seven colours — an unset one is *derived* from material's four, and the derivation makes
   the menu the colour of the page it floats over. `references/api.md` gives the seven slots.
   Done when the function assigns every field of `selects.Colors`.
4. **Feed the entries only when they differ.** Compare the current `Items()` against the list
   you would build — value, and any field you set — and call `SetItems` only on a difference.
   Done when the comparison is a named function you can test, and no `SetItems` runs on a
   frame where nothing changed.
5. **Reflect the state quietly.** `SetValueQuiet`/`SetIndexQuiet` move the box; `SetValue` and
   `SetIndex` additionally report the move as a user choice, which asks the application to
   write the setting it just read. Done when a refresh leaves `Changed()` false.
6. **Ask both requests, every frame.** A press is either a choice or a deletion, reported on
   separate once-only channels: after `Update` says false, still ask `Removed`. Done when
   deleting an entry cannot change which entry is current.
7. **Take Escape, and take the page away.** The widget leaves `Escape` to the application,
   which alone knows whether the key belongs to a menu or a dialog. Call `popups.Clear()` on
   Escape and from every place that changes page, tab or dialog. Done when you have listed
   those places and each one calls it.

## Why the rules hold — five facts

- **A press goes down, not across.** A press is answered by the area under the pointer and by
  every area *enclosing* it; areas merely *below* it in the draw order are skipped. That is
  why a menu's rows answer rather than the page behind, why a press that misses the menu
  reaches the catch-all instead of the control under it — a dismissed menu cannot delete the
  row it was covering — and why the cross of a removable entry is a *sibling* of its row: a
  button nested in a row hears the row's click too.
- **Once.** `Update` clears the change flag; `Removed` the deletion request. Each reports one
  press once, because a flag left standing turns a single click into a stream of commands.
- **Read before draw.** A `Clickable` drains its events as it lays itself out. `Update`
  before `Layout`, in the same frame, or the click is spent before anyone asks.
- **One frame late.** The areas a frame registers are the ones the *next* frame's presses are
  routed against, so a press that dismisses a menu is noticed on the frame after the press —
  which means the widget has to be drawn on that frame to see it. A select hidden by its
  parent while its menu is up never learns, and stays the layer's owner.
- **Room.** The menu's height is the space its parent still has under the box, rounded down
  to whole rows, with one row as the floor, and `MaxVisible` (7 by default) as a cap; a
  parent that reports no limit (`Max.Y == 0`) is no constraint at all. Its width is the
  widest entry on show, at least the box, at least 120dp, clamped to the parent's width.

## Entries the user can delete

`Item.Removable` draws a cross at the end of an entry's row, and one removable entry reserves
the column for the whole menu so the crosses line up. Pressing it is reported by `Removed` and
leaves the selection alone: the entry being thrown away is not the entry being used. The
request closes the menu, since the list it shows just lost a line.

Deletability is decided apart from `Disabled`: too corrupt to use is no reason to keep.

## Verify

| Check | What it proves |
| :-- | :-- |
| `grep -rn "selects.New(" --include=*.go .` | lists the construction sites — open each and confirm it is a constructor, per step 2 |
| `grep -rn "InLayer" --include=*.go .` | every select got the window's slot |
| `go build ./... && go vet ./...` | the calls exist with the shapes you wrote |
| open a menu and watch what is under it | nothing moved: the box reports the size of its closed state |
| open a menu, click the page beside it | the menu closes and the control under the pointer stays put |
| press a cross on an entry that is not current | `Removed` fires, `Update` does not, and the box still shows the old entry |
| in the widget function that shows a select, read the lines above its `Layout` | the requests are consumed before the draw, not after |
| `go test github.com/gunir/gio-select/...` | the library's own contracts, including a cross press routed through gioui's pointer queue |

## When something misbehaves

`references/troubleshooting.md`: the page jumps, a click needs two tries, the next click is
eaten after a tab change, the menu shows one row, a refresh submits a setting, `SetItems`
drops an in-flight press. `references/api.md`: every symbol, and the one thing about each that
is not obvious. For signatures, read the source — the package is small and its comments carry
the reasoning.

General Gio layout, scroll and theming rules are in `gio-design`; the application icon for a
Gio window is in `gio-icon`.
