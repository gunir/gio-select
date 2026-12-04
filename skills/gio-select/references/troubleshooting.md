# Troubleshooting a Gio combo box

Symptom first, then cause, then the fix. Every cause is one of the five facts in `SKILL.md`
— *a press goes down, not across*; *once*; *read before draw*; *one frame late*; *room*.

## Contents

- [The page moves when the menu opens](#the-page-moves-when-the-menu-opens)
- [A click is ignored, or needs two tries](#a-click-is-ignored-or-needs-two-tries)
- [A click goes to the wrong place](#a-click-goes-to-the-wrong-place)
- [The value is wrong](#the-value-is-wrong)
- [The entries are wrong](#the-entries-are-wrong)
- [The menu is the wrong size](#the-menu-is-the-wrong-size)
- [The keys do nothing](#the-keys-do-nothing)
- [The colours are wrong](#the-colours-are-wrong)
- [There is no box at all](#there-is-no-box-at-all)

## The page moves when the menu opens

| Symptom | Cause | Fix |
| :-- | :-- | :-- |
| Content below jumps down, then back | The list being drawn is not the widget's: its menu is deferred, so it cannot resize the tree. Look for a hand-rolled dropdown, or a `layout.Stacked` child still drawing the old one | Let `LayoutFunc` be the only draw call for that select, and delete the extra drawing |
| The box changes width as the value changes, and the buttons beside it slide | The box is as wide as the label it shows, which is what it reports to the layout | Reserve room: take the returned dimensions' width up to a minimum of your own, so the slot is stable |

## A click is ignored, or needs two tries

| Symptom | Cause | Fix |
| :-- | :-- | :-- |
| The first press after opening does nothing; the second works | `Update` is called after `Layout` in the same frame. A `Clickable` drains its own events as it lays itself out, so by the time anyone asks, the click is gone | Read (`Update`, `Removed`) before drawing. In an app with a separate update pass, put them in that pass |
| Nothing happens on the frame the menu was opened | Normal, and harmless: the areas an open registers are the ones the next frame's presses are routed against | Draw the frame; the menu answers from the one after |

## A click goes to the wrong place

| Symptom | Cause | Fix |
| :-- | :-- | :-- |
| One menu's entries stop answering while another is open | Two catch-all press areas in one window; the later one takes the earlier's clicks | Give every select the same `selects.Layer` through `InLayer`, which closes the previous menu |
| The click after a tab or dialog change is swallowed, or the old menu reappears | The menu stayed open when its page went away. The press that would have closed it is seen a frame late, and only by a widget that is drawn | Call `popups.Clear()` from every place a page changes |
| The box keeps its accent edge after you clicked elsewhere | Same cause, caught earlier: the widget was not drawn on the frame that would have noticed | Same fix, and make sure the select's own `Layout` runs while it is visible |
| Pressing a cross deleted the entry *and* switched to it | gio-select ≤ v0.2.0 nested the cross's area inside its row's, and a press reaches the area hit plus every area enclosing it | Update to v0.2.1, where the two are siblings and only the cross answers |

## The value is wrong

| Symptom | Cause | Fix |
| :-- | :-- | :-- |
| A refresh of the state writes the setting back | `SetValue`/`SetIndex` report the move as a user choice | `SetValueQuiet`/`SetIndexQuiet` to reflect state |
| One click submits the change several times | The choice was consumed twice: two `Update` calls in a frame, or `Changed` — which reports without consuming — read in both the update and the draw pass | Let `Update`'s return value be the only read of a choice; keep `Changed` for a Save button's enabled state |
| The box shows an entry other than the one in the state | A quiet set of a value that is not among the entries does nothing, so the box keeps the previous entry | Set the entries before the value, and keep the value in the list — one in use belongs in the menu even when the source has dropped it |
| The box snaps back a frame after a click | The state had not caught up (or the operation failed), and the box follows the state | Expected when the work is asynchronous. To show the request while it is in flight, hold it and drop it as soon as the state contradicts it |

## The entries are wrong

| Symptom | Cause | Fix |
| :-- | :-- | :-- |
| A newly created entry is missing from the menu | The entries came from a snapshot taken before the write | Rebuild from the source when it changes; if the source is read lazily, read it as the menu opens (`IsOpen`, rising edge) |
| A row will not answer a press, right after the list was refreshed | `SetItems` made fresh click targets, and the press aimed at an old one | Compare before setting — over every field you set, not just the value — so a frame that changed nothing leaves the widget alone |
| A cross appears on a greyed-out entry | `Removable` and `Disabled` are decided apart: too stale to choose is no reason to keep | Set `Removable` only where deletion is a real request |

## The menu is the wrong size

| Symptom | Cause | Fix |
| :-- | :-- | :-- |
| One row shows although there are ten entries | *Room*: the height is what the parent has left under the box, rounded down to whole rows | Give the box a parent that still has the height — earlier in a vertical `Flex`, before the content that consumes it |
| The menu runs off the bottom of the window | The parent reported no limit (`Max.Y == 0`), which is not the same as no room: nothing clamped the menu | Lay the box out where the constraints are real, or accept the clamp by giving the parent a finite height |
| `MaxVisible` raised and still one row appears | The limiter was room, not the cap | Fix the height, not the cap |
| Labels truncated, or the menu narrower than its widest entry | The width is the widest entry on show, clamped by the parent's `Max.X` | Give the box's parent its natural width; the box itself only ever widens the menu, never narrows it below 120dp |
| In a test, text measures zero and the box collapses | A zero `unit.Metric` makes one dp zero px, which is what a bare `layout.Context` in a test has | `Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}` in any test that measures |

## The keys do nothing

| Symptom | Cause | Fix |
| :-- | :-- | :-- |
| Arrows do not move the highlight | The keys are read on the box's focus, which the widget asks for as the menu opens — and which arrives on the following frame. Anything taking focus in between wins | Let the open stand; check what else moves focus on that frame |
| Return does nothing while a menu is up | The application's own shortcut filter caught it. A filter that names no `Focus` matches *any* focused widget, including the box | Gate application shortcuts on `popups.Showing()`, or scope their filters so they cannot collide |
| Escape closes the menu and the dialog behind it | The widget leaves Escape to the application, so both handlers ran | Ask `popups.Showing()` first, `Clear()`, and only then fall through |

## The colours are wrong

| Symptom | Cause | Fix |
| :-- | :-- | :-- |
| The menu is the same colour as the page | An unset `Surface` is *derived*, and its derivation is the material background | Name all seven colours of the style |
| A live box or a hovered row is unreadable | Those two faces are the accent washed over `Field` and `Surface`; a heavy accent or a light face can close the gap | Set the accent for the wash, and measure `Colors.BoxFace()` and `Colors.MenuFace()` in a contract test |
| One theme of many is wrong, the rest fine | The resting colours were checked and the derived ones were not | Test every theme against the derived faces, since a wash is where two themes collide |

## There is no box at all

| Symptom | Cause | Fix |
| :-- | :-- | :-- |
| No box, no size, no panic | `Layout` is never reached — an early return above it, or the select built into one struct and drawn from a copy of it | Build the `*Select` in the struct the draw path reads, once |
| The box is there but a click never opens it | The requests were read after the draw, so the draw drained them | Read before draw: `Update`, then `Layout` |
