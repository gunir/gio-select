# gio-select

A combo box for [Gio](https://gioui.org) whose menu **floats over the page instead of
pushing it down** — plus the little overlay layer that makes that possible, which is
reusable on its own.

![The menu floats: the box keeps the size of its closed state, the tabs and the table
under the menu did not move, and the live box has the accent edge.](docs/select.png)

```go
policy := selects.New(items, 0).InLayer(&popups)

// update pass
if policy.Update(gtx) {
    submit(policy.Selected().Value)
}
// draw pass
layout.Rigid(policy.LayoutFunc(style))
```

## The problem it solves

gioui lays a widget out where it sits in the layout tree, so a widget that grows makes
the tree grow with it. A combo box may not do that: a menu that shoves the rules table
(or a form, or a log view) down and back again on every click is worse than no menu.
gioui v0.10 ships no overlay, no popup and no absolutely positioned anything.

`op.Defer` supplies all three. The menu is laid out at the box's position into an op
macro, and the macro is deferred to the end of the frame, so:

- the transformation of the recording site is saved and restored, so the menu lands
  exactly under its box with no coordinate arithmetic;
- the input router resolves hit areas recorded inside the macro with that same saved
  transformation, so what you can click is what you see;
- the tree keeps the size of the closed box, so the page does not move.

Drawing last also means drawing on top, and a hit area added last is *searched* first —
which is why a catch-all area registered before the menu swallows the presses that miss
it. A press outside the menu dismisses it and does **not** press the control underneath:
in an editor of anything destructive, a dismissed menu's click must not become a deleted
row.

## Features

- menu outside the layout tree: zero reflow, no jitter, no scrollbar dance
- dismiss on click outside, without firing what was clicked
- one popup per window: a [`Layer`] is the slot, and only one menu may hold it
- keyboard: <kbd>↑</kbd>/<kbd>↓</kbd>, <kbd>Home</kbd>/<kbd>End</kbd>,
  <kbd>Return</kbd>/<kbd>Space</kbd> choose, and the highlight follows the pointer
- a menu that cannot be dismissed by its own Return (the key is read before the box is)
- width follows the widest entry (never `en0`, `en1`, `en…`), height follows the room
  left under the box, rounded down to whole rows
- disabled entries: greyed, unclickable, skipped by the keys
- every measurement in `dp`/`sp`, so a window that scales its metrics scales the widget
- drawn caret, tick and cross, not glyphs: a missing U+2713 would silently drop the only mark
  distinguishing the chosen entry, and a missing U+00D7 the only sign an entry can go
- change flag consumed exactly once, so one click is one command; quiet setters for
  reflecting state, so a refresh never looks like a user action
- removable entries: a cross at the end of a row that asks for a deletion instead of a
  choice, for the lists an interface can also forget (profiles, filter lists, devices)

## Theme

A [`Style`] is a value built from your own theme and passed per layout call. Only
`Theme` is required — a colour left zero is derived from material's palette — but a
designed interface sets all seven:

```go
style := selects.Style{
    Theme:       th,           // *material.Theme: shaper, fallbacks, text size
    Colors: selects.Colors{
        Field:   th.Field,     // face of a closed box
        Surface: th.Surface,   // face of the raised menu
        Line:    th.FieldLine, // hairline edge of box and menu
        Text:    th.Fg,
        Muted:   th.Muted,     // placeholder, disabled entry, arrow at rest
        Accent:  th.Accent,    // the live box, the tick of the chosen entry
        Remove:  th.Danger,    // the cross of a removable entry; zero means Muted
    },
    Placeholder: "none available",
}
```

`Colors.BoxFace` and `Colors.MenuFace` are the two derived faces: the field and the menu
with a measured wash of the accent over them. They are exported so a contrast test can
measure what the widget actually paints.

## Entries the user can delete

An entry marked `Removable` gets a cross at the end of its row. Pressing it is *not* a
choice: the selection does not move and `Update` reports nothing — the request waits in
`Removed`, which the caller asks after `Update` in the same pass:

```go
if profile.Update(gtx) {
    load(profile.Selected().Value) // a choice, as before
}
if gone, ok := profile.Removed(); ok {
    deleteProfile(gone.Value) // a deletion, and the menu closed on its own
}
```

The cross has a click area of its own, laid out beside its row rather than inside it: a press
reaches the area under the pointer and every area enclosing that one, so a nested button would
hear its row's choice as well. As siblings, the cross — registered last — answers alone, and a
deletion never also selects the entry it deletes. Its column sits clear of the band the scroll
indicator occupies, so the whole mark is a target. Removal is offered whether or not the entry
is `Disabled`: a profile too broken to load may still be worth throwing away.

## Escape

Left to the application, which knows whether the key belongs to a dialog or to a menu:

```go
case key.NameEscape:
    if popups.Showing() {
        popups.Clear() // or policy.Close()
    }
```

Also call `Layer.Clear()` when the page underneath a menu goes away — a dialog opening,
a tab changing — because a leftover owner keeps a catch-all area alive, which eats the
next click.

## Tests

    go test ./...

The tests that matter are the ones a screenshot cannot tell you about: that the box
reports the same size open and closed, that the menu's width comes from its entries and
its height from the room under the box, that a disabled entry is skipped and its press
eaten, that a press on a cross is routed to the cross alone — driven through a real pointer
queue, not by calling the internals — that two menus cannot be open at once, that a
programmatic value never reports as a user choice, and that a change is reported exactly once.

## Agent skill

[`skills/gio-select/SKILL.md`](skills/gio-select/SKILL.md) teaches an agent to use this
package from the other side of the API: who owns what, the wiring steps with their completion
criteria, the four facts that explain the rest, and — in `references/` — the surface symbol by
symbol and a symptom-first troubleshooting table. It is a standard skill directory, so a skills
collection can symlink or copy it (`~/.claude/skills/gio-select`), and the copy in the
collection stays a link to this one, so the prose travels with the code it documents.

## Used by

- **zen-ufw** — a Gio front end for `ufw`; the widget was written for its policy and
  logging selects, and its `internal/ui` imports this module
- **zen-valkyrie** — a Gio front end for the zen proxy; its profile switcher is a
  select over the saved profiles, each row but the built-in one removable

## License

[MIT](LICENSE). The code came out of zen-ufw, which is GPL-3.0-only, and is relicensed
here so that any Gio program may link it. If you would rather the copyleft travelled with
the widget, change `LICENSE`, the SPDX headers and this section to `LGPL-3.0-only` (usable
by a non-GPL program with relinking duties) or `GPL-3.0-only` (GPL programs only) — every
header carries the same identifier, so it is a `sed` away.

[`Style`]: https://pkg.go.dev/github.com/gunir/gio-select#Style
[`Layer`]: https://pkg.go.dev/github.com/gunir/gio-select#Layer
[`Colors.BoxFace`]: https://pkg.go.dev/github.com/gunir/gio-select#Colors.BoxFace
[`Colors.MenuFace`]: https://pkg.go.dev/github.com/gunir/gio-select#Colors.MenuFace
