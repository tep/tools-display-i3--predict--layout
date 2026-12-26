// Copyright © 2018 Timothy E. Peoples <eng@toolman.org>
//
// This program is free software; you can redistribute it and/or
// modify it under the terms of the GNU General Public License
// as published by the Free Software Foundation; either version 2
// of the License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with this program. If not, see <http://www.gnu.org/licenses/>.

package main

import (
	"testing"

	"go.i3wm.org/i3"
)

func makeStack(parentLayout, grandparentLayout i3.Layout, siblingCount int) *stack {
	var children []*i3.Node
	if siblingCount >= 0 {
		children = make([]*i3.Node, siblingCount)
	}
	return &stack{
		nodes: []*i3.Node{
			{Type: i3.Con},
			{Type: i3.Con, Layout: parentLayout, Nodes: children},
			{Type: i3.Con, Layout: grandparentLayout},
		},
	}
}

func testDefaultEmitter() emitter {
	e := defaultConfig().emitter(0)
	e.pango = true
	return e
}

func TestEmitterSeparateNumberColorAndFonts(t *testing.T) {
	e := testDefaultEmitter()
	e.fonts = fontsConfig{
		Number: "Symbola 12",
		Icon:   "Nerd 14",
	}
	e.colors.Number = "#CCCCCC"

	tests := []struct {
		name string
		s    *stack
		want string
	}{
		{
			name: "stacked peer",
			s:    makeStack(i3.Stacked, i3.SplitH, 2),
			want: `<span color="#CCCCCC" font_desc="Symbola 12">🯲` + numBox + `</span>&#xA0;<span color="` + dfltPeerColor + `" font_desc="Nerd 14">` + dfltStackedPeer + `</span>`,
		},
		{
			name: "tabbed peer",
			s:    makeStack(i3.Tabbed, i3.SplitH, 3),
			want: `<span color="#CCCCCC" font_desc="Symbola 12">🯳` + numBox + `</span>&#xA0;<span color="` + dfltPeerColor + `" font_desc="Nerd 14">` + dfltTabbedPeer + `</span>`,
		},
		{
			name: "splith inside",
			s:    makeStack(i3.SplitH, i3.SplitV, 1),
			want: `<span color="#CCCCCC" font_desc="Symbola 12">🯱` + numBox + `</span>&#xA0;<span color="` + dfltInsideColor + `" font_desc="Nerd 14">` + dfltSplithInside + `</span>`,
		},
		{
			name: "splith outside",
			s:    makeStack(i3.SplitH, i3.SplitV, 2),
			want: `<span color="#CCCCCC" font_desc="Symbola 12">🯲` + numBox + `</span>&#xA0;<span color="` + dfltOutsideColor + `" font_desc="Nerd 14">` + dfltSplithOutside + `</span>`,
		},
		{
			name: "splitv inside",
			s:    makeStack(i3.SplitV, i3.Tabbed, 2),
			want: `<span color="#CCCCCC" font_desc="Symbola 12">🯲` + numBox + `</span>&#xA0;<span color="` + dfltInsideColor + `" font_desc="Nerd 14">` + dfltSplitvInside + `</span>`,
		},
		{
			name: "splitv outside",
			s:    makeStack(i3.SplitV, i3.SplitH, 2),
			want: `<span color="#CCCCCC" font_desc="Symbola 12">🯲` + numBox + `</span>&#xA0;<span color="` + dfltOutsideColor + `" font_desc="Nerd 14">` + dfltSplitvOutside + `</span>`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := e.format(tc.s); got != tc.want {
				t.Fatalf("format() =\n  %q\nwant:\n  %q", got, tc.want)
			}
		})
	}
}

func TestEmitterNumberColorFallbackToIconColor(t *testing.T) {
	e := testDefaultEmitter()
	e.fonts = fontsConfig{
		Number: "Symbola 12",
		Icon:   "Nerd 14",
	}

	tests := []struct {
		name      string
		s         *stack
		wantColor string
		wantIcon  string
	}{
		{"peer", makeStack(i3.Stacked, i3.SplitH, 2), dfltPeerColor, dfltStackedPeer},
		{"inside", makeStack(i3.SplitH, i3.SplitV, 1), dfltInsideColor, dfltSplithInside},
		{"outside", makeStack(i3.SplitV, i3.SplitH, 2), dfltOutsideColor, dfltSplitvOutside},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			want := `<span color="` + tc.wantColor + `" font_desc="Symbola 12">🯲` + numBox + `</span>&#xA0;<span color="` + tc.wantColor + `" font_desc="Nerd 14">` + tc.wantIcon + `</span>`
			if tc.name == "inside" {
				want = `<span color="` + tc.wantColor + `" font_desc="Symbola 12">🯱` + numBox + `</span>&#xA0;<span color="` + tc.wantColor + `" font_desc="Nerd 14">` + tc.wantIcon + `</span>`
			}
			if got := e.format(tc.s); got != want {
				t.Fatalf("format() =\n  %q\nwant:\n  %q", got, want)
			}
		})
	}
}

func TestEmitterFontFallbacks(t *testing.T) {
	s := makeStack(i3.Stacked, i3.SplitH, 1)

	tests := []struct {
		name  string
		fonts fontsConfig
		want  string
	}{
		{
			name:  "default font shared by both",
			fonts: fontsConfig{Default: "Mono 10"},
			want:  `<span color="` + dfltPeerColor + `" font_desc="Mono 10">🯱` + numBox + `</span>&#xA0;<span color="` + dfltPeerColor + `" font_desc="Mono 10">` + dfltStackedPeer + `</span>`,
		},
		{
			name:  "default plus icon override",
			fonts: fontsConfig{Default: "Mono 10", Icon: "Nerd 14"},
			want:  `<span color="` + dfltPeerColor + `" font_desc="Mono 10">🯱` + numBox + `</span>&#xA0;<span color="` + dfltPeerColor + `" font_desc="Nerd 14">` + dfltStackedPeer + `</span>`,
		},
		{
			name:  "number only omits icon font_desc",
			fonts: fontsConfig{Number: "Symbola 12"},
			want:  `<span color="` + dfltPeerColor + `" font_desc="Symbola 12">🯱` + numBox + `</span>&#xA0;<span color="` + dfltPeerColor + `">` + dfltStackedPeer + `</span>`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := testDefaultEmitter()
			e.fonts = tc.fonts
			if got := e.format(s); got != tc.want {
				t.Fatalf("format() =\n  %q\nwant:\n  %q", got, tc.want)
			}
		})
	}
}

func TestEmitterEmptyIconOmitsSpaceAndSecondSpan(t *testing.T) {
	e := testDefaultEmitter()
	e.fonts = fontsConfig{Number: "Symbola 12", Icon: "Nerd 14"}
	e.colors.Number = "#CCC"

	// Unknown layout yields empty icon and empty placement color.
	s := &stack{nodes: []*i3.Node{{Type: i3.Con}}}
	want := `<span color="#CCC" font_desc="Symbola 12">🯱` + numBox + `</span>`
	if got := e.format(s); got != want {
		t.Fatalf("format() = %q, want %q", got, want)
	}
}

func TestPangoSpan(t *testing.T) {
	tests := []struct {
		name string
		seg  segment
		want string
	}{
		{"empty text", segment{color: "#FFF", font: "Mono 10"}, ""},
		{"bare text", segment{text: "A"}, "A"},
		{"color only", segment{text: "A", color: "#FFF"}, `<span color="#FFF">A</span>`},
		{"font only", segment{text: "A", font: "Mono 10"}, `<span font_desc="Mono 10">A</span>`},
		{"rise only", segment{text: "A", rise: "-6pt"}, `<span rise="-6pt">A</span>`},
		{"color and font", segment{text: "A", color: "#FFF", font: "Mono 10"}, `<span color="#FFF" font_desc="Mono 10">A</span>`},
		{"color font and rise", segment{text: "A", color: "#FFF", font: "Mono 10", rise: "-6pt"}, `<span color="#FFF" font_desc="Mono 10" rise="-6pt">A</span>`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := pangoSpan(tc.seg); got != tc.want {
				t.Fatalf("pangoSpan(%+v) = %q, want %q", tc.seg, got, tc.want)
			}
		})
	}
}

func TestEmitterAlignOnlyOnIconSpan(t *testing.T) {
	s := makeStack(i3.Stacked, i3.SplitH, 1)

	cfg := defaultConfig()
	cfg.Fonts = fontsConfig{Number: "Symbola 12", Icon: "Nerd 14"}
	cfg.Colors.Number = "#CCC"

	eNoAlign := cfg.emitter(0)
	wantNoAlign := `<span color="#CCC" font_desc="Symbola 12">🯱` + numBox + `</span>&#xA0;<span color="` + dfltPeerColor + `" font_desc="Nerd 14">` + dfltStackedPeer + `</span>`
	if got := eNoAlign.format(s); got != wantNoAlign {
		t.Fatalf("without align: format() =\n  %q\nwant:\n  %q", got, wantNoAlign)
	}

	cfg.Align = "-6pt"
	eAligned := cfg.emitter(0)
	wantAligned := `<span color="#CCC" font_desc="Symbola 12">🯱` + numBox + `</span>&#xA0;<span color="` + dfltPeerColor + `" font_desc="Nerd 14" rise="-6pt">` + dfltStackedPeer + `</span>`
	if got := eAligned.format(s); got != wantAligned {
		t.Fatalf("with align: format() =\n  %q\nwant:\n  %q", got, wantAligned)
	}
}

func TestEmitterSpacing(t *testing.T) {
	s := makeStack(i3.Stacked, i3.SplitH, 1)

	tests := []struct {
		name    string
		spacing int
		wantSep string
	}{
		{"zero spaces", 0, ""},
		{"one space", 1, "&#xA0;"},
		{"two spaces", 2, "&#xA0;&#xA0;"},
		{"four spaces", 4, "&#xA0;&#xA0;&#xA0;&#xA0;"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := defaultConfig()
			cfg.Spacing = tc.spacing
			cfg.Fonts = fontsConfig{Number: "Symbola 12", Icon: "Nerd 14"}
			cfg.Colors.Number = "#CCC"
			e := cfg.emitter(0)

			want := `<span color="#CCC" font_desc="Symbola 12">🯱` + numBox + `</span>` + tc.wantSep + `<span color="` + dfltPeerColor + `" font_desc="Nerd 14">` + dfltStackedPeer + `</span>`
			if got := e.format(s); got != want {
				t.Fatalf("format() = %q, want %q", got, want)
			}
		})
	}

	t.Run("empty icon omits trailing spaces", func(t *testing.T) {
		cfg := defaultConfig()
		cfg.Spacing = 4
		cfg.Fonts = fontsConfig{Number: "Symbola 12", Icon: "Nerd 14"}
		cfg.Colors.Number = "#CCC"
		e := cfg.emitter(0)

		emptyIconStack := &stack{nodes: []*i3.Node{{Type: i3.Con}}}
		want := `<span color="#CCC" font_desc="Symbola 12">🯱` + numBox + `</span>`
		if got := e.format(emptyIconStack); got != want {
			t.Fatalf("format() = %q, want %q", got, want)
		}
	})
}

func TestEmitterNumberIconBounds(t *testing.T) {
	e := testDefaultEmitter()

	tests := []struct {
		name         string
		siblingCount int
		want         string
	}{
		{"peers -1 clamped to 0", 0, "🯰" + numBox},
		{"peers 0 -> 1", 1, "🯱" + numBox},
		{"peers 8 -> 9", 9, "🯹" + numBox},
		{"peers 9 -> overflow", 10, dfltNumberOverflow + numBox},
		{"peers 25 -> overflow", 26, dfltNumberOverflow + numBox},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := makeStack(i3.Stacked, i3.SplitH, tc.siblingCount)
			if got := e.numberIcon(s); got != tc.want {
				t.Fatalf("numberIcon() = %q, want %q", got, tc.want)
			}
		})
	}
}
