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
	"fmt"
	"strconv"

	"go.i3wm.org/i3"
)

const (
	dfltPeerColor    = "#6F6"
	dfltInsideColor  = "#F66"
	dfltOutsideColor = "#FF6"

	// dfltStackedPeer   = "" // \uF8CB
	// dfltTabbedPeer    = "" // \uF465
	dfltStackedPeer   = "" // \uF0C9
	dfltTabbedPeer    = "󰓩" // \UF04E9
	dfltSplithInside  = "󰞔" // \Uf0794
	dfltSplithOutside = "󰞘" // \UF0798
	dfltSplitvInside  = "󰞒" // \UF0792
	dfltSplitvOutside = "󰞖" // \UF0796

	// dfltNumberIcons = ""
	// dfltNumberIcons = "󰼎󰼏󰼐󰼑󰼒󰼓󰼔󰼕󰼖󰼗󰿪"
	dfltNumberIcons    = "🯰🯱🯲🯳🯴🯵🯶🯷🯸🯹"
	dfltNumberOverflow = "+"

	numBox = "\u20DE"
)

type fontsConfig struct {
	Default string
	Number  string
	Icon    string
}

type colorsConfig struct {
	Number  string
	Peer    string
	Inside  string
	Outside string
}

type iconsConfig struct {
	StackedPeer   icon
	TabbedPeer    icon
	SplithInside  icon
	SplithOutside icon
	SplitvInside  icon
	SplitvOutside icon
}

type emitter struct {
	pango   bool
	fontNum int
	fonts   fontsConfig
	colors  colorsConfig
	icons   iconsConfig
}

func (e *emitter) indicator(s *stack) indicator {
	lo, pl := s.nextLayout()

	return indicator{
		number: segment{
			text:  e.numberIcon(s),
			color: e.numberColor(pl),
			font:  e.numberFont(),
		},
		icon: segment{
			text:  e.icon(lo, pl),
			color: e.color(pl),
			font:  e.iconFont(),
		},
	}
}

func (e *emitter) format(s *stack) string {
	ind := e.indicator(s)
	if e.pango {
		return ind.pango()
	}
	return ind.polybar()
}

func (e *emitter) emit(s *stack) {
	fmt.Println(e.format(s))
}

func (e *emitter) numberIcon(s *stack) string {
	ni := []rune(dfltNumberIcons)
	cnt := s.peers() + 1
	if cnt < 0 {
		cnt = 0
	}
	if cnt < len(ni) {
		return string(ni[cnt]) + numBox
	}
	return dfltNumberOverflow + numBox
}

func (e *emitter) numberColor(pl placement) string {
	if e.colors.Number != "" {
		return e.colors.Number
	}
	return e.color(pl)
}

func (e *emitter) numberFont() string {
	if e.pango {
		if e.fonts.Number != "" {
			return e.fonts.Number
		}
		return e.fonts.Default
	}
	return strconv.Itoa(e.fontNum)
}

func (e *emitter) iconFont() string {
	if e.pango {
		if e.fonts.Icon != "" {
			return e.fonts.Icon
		}
		return e.fonts.Default
	}
	return strconv.Itoa(e.fontNum)
}

func (e *emitter) icon(lo i3.Layout, pl placement) string {
	switch {
	case lo == i3.Stacked && pl == peer:
		return e.icons.StackedPeer.String()
	case lo == i3.Tabbed && pl == peer:
		return e.icons.TabbedPeer.String()
	case lo == i3.SplitH && pl == inside:
		return e.icons.SplithInside.String()
	case lo == i3.SplitH && pl == outside:
		return e.icons.SplithOutside.String()
	case lo == i3.SplitV && pl == inside:
		return e.icons.SplitvInside.String()
	case lo == i3.SplitV && pl == outside:
		return e.icons.SplitvOutside.String()
	default:
		return ""
	}
}

func (e *emitter) color(pl placement) string {
	switch pl {
	case peer:
		return e.colors.Peer
	case inside:
		return e.colors.Inside
	case outside:
		return e.colors.Outside
	default:
		return ""
	}
}

type icon string

func (i *icon) ptr() *string {
	return (*string)(i)
}

func (i icon) String() string {
	if len(i) == 0 {
		return ""
	}

	return string([]rune(i)[0])
}
