// SPDX-License-Identifier: MIT

package selects

import (
	"image/color"
	"testing"

	"gioui.org/unit"
	"gioui.org/widget/material"
)

// TestStyleFallsBackToTheMaterialTheme is the promise Style makes: a caller that sets
// nothing still gets a visible widget, because every zero colour has a derivation.
func TestStyleFallsBackToTheMaterialTheme(t *testing.T) {
	m := material.NewTheme()
	m.Bg = hex(0xffffff)
	m.Fg = hex(0x1b2126)
	m.ContrastBg = hex(0x3f7fbf)
	m.TextSize = unit.Sp(14)
	lk := Style{Theme: m}.resolve()

	if lk.text != m.Fg {
		t.Errorf("text is %v, material's foreground %v", lk.text, m.Fg)
	}
	if lk.accent != m.ContrastBg {
		t.Errorf("accent is %v, material's contrast background %v", lk.accent, m.ContrastBg)
	}
	if lk.colors.Field != m.Bg || lk.colors.Surface != m.Bg {
		t.Errorf("faces are %v and %v, material's background %v",
			lk.colors.Field, lk.colors.Surface, m.Bg)
	}
	for name, c := range map[string]color.NRGBA{"line": lk.line, "muted": lk.muted, "remove": lk.remove} {
		if c == (color.NRGBA{}) {
			t.Errorf("%s fell back to the invisible colour", name)
		}
		if c.A != 0xff {
			t.Errorf("%s is translucent: %v", name, c)
		}
	}
	if lk.size != unit.Sp(14) {
		t.Errorf("text size is %v, the theme's 14sp", lk.size)
	}
}

// TestStyleOverridesAreHonoured: nothing a caller named may be replaced by a fallback,
// which is the difference between a palette and a guess.
func TestStyleOverridesAreHonoured(t *testing.T) {
	want := Colors{
		Field:   hex(0x010203),
		Surface: hex(0x040506),
		Line:    hex(0x070809),
		Text:    hex(0x0a0b0c),
		Muted:   hex(0x0d0e0f),
		Accent:  hex(0x101112),
		Remove:  hex(0x131415),
	}
	lk := Style{Theme: newTestTheme(), Colors: want, TextSize: unit.Sp(18)}.resolve()
	if lk.colors != want {
		t.Errorf("resolve changed the palette: %+v", lk.colors)
	}
	if lk.size != unit.Sp(18) {
		t.Errorf("text size is %v, the style's 18sp", lk.size)
	}
	if lk.boxFace == want.Field {
		t.Error("a live box has the same face as a resting one")
	}
	if lk.menuFace == want.Surface {
		t.Error("a hovered entry has the same face as the menu it sits on")
	}
}

// TestFacesAreWashesOfTheirOwnBase pins how the two derived faces are made, because
// contrast is measured against them: the live box is the field's face and the hovered
// entry is the menu's, each with the accent over it. The menu takes the heavier wash,
// being the briefer of the two states.
func TestFacesAreWashesOfTheirOwnBase(t *testing.T) {
	c := Colors{
		Field:   hex(0x191d21),
		Surface: hex(0x383f47),
		Accent:  hex(0x66a3d9),
	}
	box, menu := c.BoxFace(), c.MenuFace()
	if got, want := box, wash(c.Field, tint(c.Accent, boxWash)); got != want {
		t.Errorf("box face is %v, want %v", got, want)
	}
	if got, want := menu, wash(c.Surface, tint(c.Accent, menuWash)); got != want {
		t.Errorf("menu face is %v, want %v", got, want)
	}
	if menuWash <= boxWash {
		t.Errorf("menuWash %#x is not heavier than boxWash %#x", menuWash, boxWash)
	}
	// A wash is a blend, so it moves each channel toward the accent and no further:
	// between the two, and opaque, so that it can be read as a background.
	for _, f := range []struct {
		name      string
		got, base color.NRGBA
	}{{"box", box, c.Field}, {"menu", menu, c.Surface}} {
		if f.got.A != 0xff {
			t.Errorf("%s face is translucent: %v", f.name, f.got)
		}
		for i, ch := range []struct {
			g, b, a uint8
		}{
			{channel(f.got, 0), channel(f.base, 0), channel(c.Accent, 0)},
			{channel(f.got, 1), channel(f.base, 1), channel(c.Accent, 1)},
			{channel(f.got, 2), channel(f.base, 2), channel(c.Accent, 2)},
		} {
			if !between(ch.g, ch.b, ch.a) {
				t.Errorf("%s face channel %d is %d, outside %d and %d", f.name, i, ch.g, ch.b, ch.a)
			}
		}
	}
}

// TestNilThemePanics: the alternative is a nil-pointer panic inside the shaper, in a
// frame, far from the missing field.
func TestNilThemePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a style with no theme resolved quietly")
		}
	}()
	Style{}.resolve()
}

func channel(c color.NRGBA, i int) uint8 {
	return [4]uint8{c.R, c.G, c.B, c.A}[i]
}

func between(v, a, b uint8) bool {
	lo, hi := a, b
	if lo > hi {
		lo, hi = hi, lo
	}
	return v >= lo && v <= hi
}
