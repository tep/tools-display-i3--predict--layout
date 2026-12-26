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
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func TestEmitterSeparateNumberColorAndFonts(t *testing.T) {
	cfg := defaultConfig()
	cfg.Fonts = fontsConfig{
		Number: "Symbola 12",
		Icon:   "Nerd 14",
	}
	cfg.Colors.Number = "#CCCCCC"
	e := cfg.emitter(0)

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
	cfg := defaultConfig()
	cfg.Fonts = fontsConfig{
		Number: "Symbola 12",
		Icon:   "Nerd 14",
	}
	e := cfg.emitter(0)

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
			cfg := defaultConfig()
			cfg.Fonts = tc.fonts
			e := cfg.emitter(0)
			if got := e.format(s); got != tc.want {
				t.Fatalf("format() =\n  %q\nwant:\n  %q", got, tc.want)
			}
		})
	}
}

func TestEmitterEmptyIconOmitsSpaceAndSecondSpan(t *testing.T) {
	cfg := defaultConfig()
	cfg.Fonts = fontsConfig{Number: "Symbola 12", Icon: "Nerd 14"}
	cfg.Colors.Number = "#CCC"
	e := cfg.emitter(0)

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

func TestEmitterConfigHotReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	writeWithTime := func(content string, mtime time.Time) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("writing config: %v", err)
		}
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatalf("chtimes config: %v", err)
		}
	}

	t0 := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	writeWithTime(`
align: "-4pt"
spacing: 2
fonts:
  number: "Symbola 12"
  icon: "Nerd 14"
colors:
  number: "#111"
  peer: "#0F0"
`, t0)

	fs, cli := parseTestFlags(t, "-c", path, "--number-color", "#FFF")
	cfg, reloader, err := resolveConfig(fs, cli)
	if err != nil {
		t.Fatalf("resolveConfig() unexpected error: %v", err)
	}
	var warnBuf bytes.Buffer
	reloader.warnOut = &warnBuf

	e := cfg.emitter(cli.fontNum)
	e.reloader = reloader
	s := makeStack(i3.Stacked, i3.SplitH, 1)

	want1 := `<span color="#FFF" font_desc="Symbola 12">🯱` + numBox + `</span>&#xA0;&#xA0;<span color="#0F0" font_desc="Nerd 14" rise="-4pt">` + dfltStackedPeer + `</span>`
	if got := e.format(s); got != want1 {
		t.Fatalf("initial format() =\n  %q\nwant:\n  %q", got, want1)
	}
	if warnBuf.Len() != 0 {
		t.Fatalf("unexpected warning: %q", warnBuf.String())
	}

	// Valid reload: new YAML values apply while CLI --number-color persists.
	writeWithTime(`
align: "-6pt"
spacing: 3
fonts:
  number: "Symbola 13"
  icon: "Nerd 15"
colors:
  number: "#000"
  peer: "#00F"
`, t0.Add(2*time.Second))

	want2 := `<span color="#FFF" font_desc="Symbola 13">🯱` + numBox + `</span>&#xA0;&#xA0;&#xA0;<span color="#00F" font_desc="Nerd 15" rise="-6pt">` + dfltStackedPeer + `</span>`
	if got := e.format(s); got != want2 {
		t.Fatalf("reloaded format() =\n  %q\nwant:\n  %q", got, want2)
	}
	if warnBuf.Len() != 0 {
		t.Fatalf("unexpected warning after valid reload: %q", warnBuf.String())
	}

	// Removing keys resets them back to defaults (spacing=1, align="").
	writeWithTime(`
fonts:
  number: "Symbola 13"
  icon: "Nerd 15"
colors:
  peer: "#00F"
`, t0.Add(4*time.Second))

	want3 := `<span color="#FFF" font_desc="Symbola 13">🯱` + numBox + `</span>&#xA0;<span color="#00F" font_desc="Nerd 15">` + dfltStackedPeer + `</span>`
	if got := e.format(s); got != want3 {
		t.Fatalf("reset-to-default format() =\n  %q\nwant:\n  %q", got, want3)
	}
	if warnBuf.Len() != 0 {
		t.Fatalf("unexpected warning after reset reload: %q", warnBuf.String())
	}

	// Invalid YAML syntax: warn to stderr and keep previous config.
	writeWithTime("fonts: [broken\n", t0.Add(6*time.Second))
	if got := e.format(s); got != want3 {
		t.Fatalf("after invalid reload: format() = %q, want previous %q", got, want3)
	}
	if !strings.Contains(warnBuf.String(), "WARNING:") {
		t.Fatalf("expected warning on invalid reload, got %q", warnBuf.String())
	}

	// Calling again without changing the broken file must not spam duplicate warnings.
	warnBuf.Reset()
	if got := e.format(s); got != want3 {
		t.Fatalf("repeat call on broken file: format() = %q, want previous %q", got, want3)
	}
	if warnBuf.Len() != 0 {
		t.Fatalf("expected no duplicate warning for unchanged broken file, got %q", warnBuf.String())
	}

	// Negative spacing in YAML: warn and keep previous config.
	writeWithTime("spacing: -1\n", t0.Add(8*time.Second))
	if got := e.format(s); got != want3 {
		t.Fatalf("after negative spacing reload: format() = %q, want previous %q", got, want3)
	}
	if !strings.Contains(warnBuf.String(), "WARNING:") {
		t.Fatalf("expected warning on negative spacing reload, got %q", warnBuf.String())
	}

	// Recover with valid YAML.
	warnBuf.Reset()
	writeWithTime(`
spacing: 0
fonts:
  number: "Mono 10"
  icon: "Icon 12"
colors:
  peer: "#ABC"
`, t0.Add(10*time.Second))

	want4 := `<span color="#FFF" font_desc="Mono 10">🯱` + numBox + `</span><span color="#ABC" font_desc="Icon 12">` + dfltStackedPeer + `</span>`
	if got := e.format(s); got != want4 {
		t.Fatalf("recovered format() =\n  %q\nwant:\n  %q", got, want4)
	}
	if warnBuf.Len() != 0 {
		t.Fatalf("unexpected warning after recovery: %q", warnBuf.String())
	}

	// Deleting the config file: warn and keep previous config.
	if err := os.Remove(path); err != nil {
		t.Fatalf("removing config: %v", err)
	}
	if got := e.format(s); got != want4 {
		t.Fatalf("after delete: format() = %q, want previous %q", got, want4)
	}
	if !strings.Contains(warnBuf.String(), "WARNING:") {
		t.Fatalf("expected warning after deleting config file, got %q", warnBuf.String())
	}
}

func TestEmitterNumberIconBounds(t *testing.T) {
	e := defaultConfig().emitter(0)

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
