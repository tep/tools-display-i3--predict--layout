package main

import (
	"fmt"
	"strings"
)

type segment struct {
	text  string
	color string
	font  string
	rise  string
}

type indicator struct {
	number  segment
	icon    segment
	spacing int
}

func (i *indicator) polybar() string {
	var parts []string
	if i.number.text != "" {
		parts = append(parts, i.number.text)
	}
	if i.icon.text != "" {
		parts = append(parts, i.icon.text)
	}
	out := strings.Join(parts, " ")

	if i.icon.color != "" {
		out = fmt.Sprintf("%%{F%s}%s%%{F-}", i.icon.color, out)
	}

	if i.icon.font != "" && i.icon.font != "0" {
		out = fmt.Sprintf("%%{T%s}%s%%{T-}", i.icon.font, out)
	}

	return out
}

func pangoSpan(seg segment) string {
	if seg.text == "" {
		return ""
	}

	var opts []string
	if seg.color != "" {
		opts = append(opts, fmt.Sprintf("color=%q", seg.color))
	}
	if seg.font != "" {
		opts = append(opts, fmt.Sprintf("font_desc=%q", seg.font))
	}
	if seg.rise != "" {
		opts = append(opts, fmt.Sprintf("rise=%q", seg.rise))
	}

	if len(opts) == 0 {
		return seg.text
	}

	return fmt.Sprintf("<span %s>%s</span>", strings.Join(opts, " "), seg.text)
}

func (i *indicator) pango() string {
	var parts []string
	if s := pangoSpan(i.number); s != "" {
		parts = append(parts, s)
	}
	if s := pangoSpan(i.icon); s != "" {
		parts = append(parts, s)
	}

	sep := ""
	if i.spacing > 0 {
		sep = strings.Repeat("&#xA0;", i.spacing)
	}
	return strings.Join(parts, sep)
}
