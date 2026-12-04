// SPDX-License-Identifier: MIT

// Package selects provides a combo box for Gio: a closed box showing the choice, and
// a menu that floats over the page when the box is clicked.
//
// Usage is three steps. Build the widget once, alongside the state it owns:
//
//	policy := selects.New(items, 0).InLayer(&popups)
//
// ask it for the user's choice in the update pass, and lay it out in the draw pass:
//
//	if policy.Update(gtx) {
//		submit(policy.Selected().Value)
//	}
//	inFlex(layout.Rigid(policy.LayoutFunc(style)))
//
// # Why the menu is not in the layout tree
//
// gioui lays a widget out where it sits in the tree, so a widget that grows makes the
// tree grow with it. A combo box may not do that — a menu that shoves the page down
// and pulls it back on every click is worse than no menu at all — and gioui (v0.10.1)
// ships no overlay, no popup and no absolutely positioned anything. The missing layer
// is what popup.go is, and the trick it is built on is op.Defer.
//
// A popup is laid out at its trigger's position into an op macro, and the macro is
// deferred to the end of the frame. Three things follow, and the widget depends on
// all three:
//
//   - op.Defer saves the transformation of the recording site and restores it before
//     running the macro, so the menu is drawn exactly where its trigger put it, with
//     no coordinate arithmetic anywhere.
//   - The input router resolves the hit areas recorded inside the macro with that same
//     saved transformation (io/input collects TypeSave/TypeLoad just for this), so
//     what you can click is what you see.
//   - Because the menu is laid out inside the macro and never in the tree, the tree
//     keeps the size of the closed box: the page does not move.
//
// Drawing at the end of the frame also means drawing on top, which is what a menu is
// for. It has a second use: pointerQueue walks the hit tree from the end backwards, and a
// press is answered by the first area found that contains the point, together with the areas
// enclosing that one; the areas below it are skipped. So a catch-all area registered before
// the menu, and not enclosing it, answers the presses that miss it before the page does.
// That is the whole of dismiss-on-click-outside, and it is why clicking past the edge of a
// menu closes it without also firing the control underneath. In an editor of anything
// destructive that matters: a dismissed menu's press must not become a deleted row. Read the
// rule the other way and it says why a button in a menu row is laid out beside that row
// rather than within it: nested, the row would hear the press too.
//
// # What the widget owns and what the caller owns
//
// A Select owns its click targets, its list, its highlight, its change flag and the one
// deletion request outstanding. The caller owns the entries (SetItems), the value the box
// stands for (Selected) and the moment the choice is consumed (Update, which clears the
// flag exactly once). Keys are
// split the same way: the menu answers arrows, Home, End, Return and Space, and
// Escape is left to the application, which knows whether the key belongs to a dialog
// or to a menu. Call Close from that Escape handler.
//
// An entry marked Removable is offered for deletion as well as for choice: the menu
// draws a cross at the end of its row, and pressing it is reported by Removed instead of
// by a change of value. The entry being thrown away is not the entry being used, and one
// press must not be both.
package selects
