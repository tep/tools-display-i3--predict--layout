package main

import (
	"fmt"
	"strings"
)

type indicator struct {
	number string
	icon   string
	color  string
	font   string
}

func (i *indicator) polybar() string {
	out := i.number
	if i.icon != "" {
		out += fmt.Sprintf("%s", i.icon)
	}

	if i.color != "" {
		out = fmt.Sprintf("%%{F%s}%s%%{F-}", i.color, out)
	}

	if i.font != "0" {
		out = fmt.Sprintf("%%{T%s}%s%%{T-}", i.font, out)
	}

	return out
}

func (i *indicator) pango() string {
	out := i.number

	if i.icon != "" {
		out += fmt.Sprintf("%s", i.icon)
	}

	// opts := []string{"letter_spacing=\"-2500\""}
	opts := []string{}

	if i.color != "" {
		opts = append(opts, fmt.Sprintf("color=%q", i.color))
	}

	if i.font != "0" {
		opts = append(opts, fmt.Sprintf("font_desc=%q", i.font))
	}

	return fmt.Sprintf("<span %s>%s</span>", strings.Join(opts, " "), out)
}
