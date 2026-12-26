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
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

const dfltConfigFile = "i3-predict-layout.yaml"

func defaultConfigPath() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		if home := os.Getenv("HOME"); home != "" {
			dir = filepath.Join(home, ".config")
		}
	}
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, dfltConfigFile)
}

type config struct {
	Align   string       `yaml:"align"`
	Spacing int          `yaml:"spacing"`
	Fonts   fontsConfig  `yaml:"fonts"`
	Colors  colorsConfig `yaml:"colors"`
	Icons   iconsConfig  `yaml:"icons"`
}

type fontsConfig struct {
	Default string `yaml:"default"`
	Number  string `yaml:"number"`
	Icon    string `yaml:"icon"`
}

type colorsConfig struct {
	Number  string `yaml:"number"`
	Peer    string `yaml:"peer"`
	Inside  string `yaml:"inside"`
	Outside string `yaml:"outside"`
}

type iconsConfig struct {
	StackedPeer   icon `yaml:"stacked-peer"`
	TabbedPeer    icon `yaml:"tabbed-peer"`
	SplithInside  icon `yaml:"splith-inside"`
	SplithOutside icon `yaml:"splith-outside"`
	SplitvInside  icon `yaml:"splitv-inside"`
	SplitvOutside icon `yaml:"splitv-outside"`
}

func defaultConfig() config {
	return config{
		Spacing: dfltSpacing,
		Colors: colorsConfig{
			Peer:    dfltPeerColor,
			Inside:  dfltInsideColor,
			Outside: dfltOutsideColor,
		},
		Icons: iconsConfig{
			StackedPeer:   dfltStackedPeer,
			TabbedPeer:    dfltTabbedPeer,
			SplithInside:  dfltSplithInside,
			SplithOutside: dfltSplithOutside,
			SplitvInside:  dfltSplitvInside,
			SplitvOutside: dfltSplitvOutside,
		},
	}
}

type yamlSpacing int

func (s *yamlSpacing) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode || value.Tag != "!!int" {
		return fmt.Errorf("spacing must be an integer, got %q", value.Value)
	}
	var v int
	if err := value.Decode(&v); err != nil {
		return err
	}
	*s = yamlSpacing(v)
	return nil
}

func (c *config) loadYAML(path string) (time.Time, error) {
	f, err := os.Open(path)
	if err != nil {
		return time.Time{}, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return time.Time{}, err
	}

	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)

	raw := struct {
		Align   string       `yaml:"align"`
		Spacing yamlSpacing  `yaml:"spacing"`
		Fonts   fontsConfig  `yaml:"fonts"`
		Colors  colorsConfig `yaml:"colors"`
		Icons   iconsConfig  `yaml:"icons"`
	}{
		Align:   c.Align,
		Spacing: yamlSpacing(c.Spacing),
		Fonts:   c.Fonts,
		Colors:  c.Colors,
		Icons:   c.Icons,
	}

	if err := dec.Decode(&raw); err != nil {
		if errors.Is(err, io.EOF) {
			return info.ModTime(), nil
		}
		return time.Time{}, fmt.Errorf("decoding config %q: %w", path, err)
	}

	c.Align = raw.Align
	c.Spacing = int(raw.Spacing)
	c.Fonts = raw.Fonts
	c.Colors = raw.Colors
	c.Icons = raw.Icons

	return info.ModTime(), nil
}

type cliFlags struct {
	config    string
	output    string
	outputEnv string
	fontNum   int
	align     string
	spacing   int

	fontDesc       string
	numberFontDesc string
	iconFontDesc   string

	numberColor  string
	peerColor    string
	insideColor  string
	outsideColor string

	stackedPeerIcon   string
	tabbedPeerIcon    string
	splithInsideIcon  string
	splithOutsideIcon string
	splitvInsideIcon  string
	splitvOutsideIcon string
}

func registerFlags(fs *pflag.FlagSet) *cliFlags {
	cli := new(cliFlags)

	fs.StringVarP(&cli.config, "config", "c", defaultConfigPath(), "Path to YAML configuration file")
	fs.StringVarP(&cli.output, "output", "o", "", "Only process events for the given output")
	fs.StringVar(&cli.outputEnv, "output-env", "", "Process events only for output specified in given environment variable")
	fs.IntVar(&cli.fontNum, "font-num", 0, "Polybar font number")
	fs.StringVarP(&cli.align, "align", "a", "", "Pango rise attribute for icon vertical alignment")
	fs.IntVarP(&cli.spacing, "spacing", "s", dfltSpacing, "Number of non-breaking spaces between number and icon spans")

	fs.StringVar(&cli.fontDesc, "font-desc", "", "Default Pango Font Description")
	fs.StringVar(&cli.numberFontDesc, "number-font-desc", "", "Pango Font Description for number")
	fs.StringVar(&cli.iconFontDesc, "icon-font-desc", "", "Pango Font Description for icon")

	fs.StringVar(&cli.numberColor, "number-color", "", "Constant color for number (defaults to active icon color)")
	fs.StringVar(&cli.peerColor, "peer-color", dfltPeerColor, "Color for Stacked or Tabbed Peers")
	fs.StringVar(&cli.insideColor, "inside-color", dfltInsideColor, "Color for Inside SplitH or SplitV")
	fs.StringVar(&cli.outsideColor, "outside-color", dfltOutsideColor, "Color for Outside SplitH or SplitV")

	fs.StringVar(&cli.stackedPeerIcon, "stacked-peer-icon", dfltStackedPeer, "Icon for Stacked Peer Prediction")
	fs.StringVar(&cli.tabbedPeerIcon, "tabbed-peer-icon", dfltTabbedPeer, "Icon for Tabbed Peer Prediction")
	fs.StringVar(&cli.splithInsideIcon, "splith-inside-icon", dfltSplithInside, "Icon for SplitH Inside Prediction")
	fs.StringVar(&cli.splithOutsideIcon, "splith-outside-icon", dfltSplithOutside, "Icon for SplitH Outside Prediction")
	fs.StringVar(&cli.splitvInsideIcon, "splitv-inside-icon", dfltSplitvInside, "Icon for SplitV Inside Prediction")
	fs.StringVar(&cli.splitvOutsideIcon, "splitv-outside-icon", dfltSplitvOutside, "Icon for SplitV Outside Prediction")

	return cli
}

type configReloader struct {
	path    string
	mtime   time.Time
	fs      *pflag.FlagSet
	cli     *cliFlags
	warnOut io.Writer
}

func (r *configReloader) warn(format string, args ...any) {
	w := r.warnOut
	if w == nil {
		w = os.Stderr
	}
	fmt.Fprintf(w, "WARNING: "+format+" (keeping previous configuration)\n", args...)
}

func applyCLIOverrides(cfg *config, fs *pflag.FlagSet, cli *cliFlags) error {
	if fs.Changed("align") {
		cfg.Align = cli.align
	}
	if fs.Changed("spacing") {
		cfg.Spacing = cli.spacing
	}

	if fs.Changed("font-desc") {
		cfg.Fonts.Default = cli.fontDesc
	}
	if fs.Changed("number-font-desc") {
		cfg.Fonts.Number = cli.numberFontDesc
	}
	if fs.Changed("icon-font-desc") {
		cfg.Fonts.Icon = cli.iconFontDesc
	}

	if fs.Changed("number-color") {
		cfg.Colors.Number = cli.numberColor
	}
	if fs.Changed("peer-color") {
		cfg.Colors.Peer = cli.peerColor
	}
	if fs.Changed("inside-color") {
		cfg.Colors.Inside = cli.insideColor
	}
	if fs.Changed("outside-color") {
		cfg.Colors.Outside = cli.outsideColor
	}

	if fs.Changed("stacked-peer-icon") {
		cfg.Icons.StackedPeer = icon(cli.stackedPeerIcon)
	}
	if fs.Changed("tabbed-peer-icon") {
		cfg.Icons.TabbedPeer = icon(cli.tabbedPeerIcon)
	}
	if fs.Changed("splith-inside-icon") {
		cfg.Icons.SplithInside = icon(cli.splithInsideIcon)
	}
	if fs.Changed("splith-outside-icon") {
		cfg.Icons.SplithOutside = icon(cli.splithOutsideIcon)
	}
	if fs.Changed("splitv-inside-icon") {
		cfg.Icons.SplitvInside = icon(cli.splitvInsideIcon)
	}
	if fs.Changed("splitv-outside-icon") {
		cfg.Icons.SplitvOutside = icon(cli.splitvOutsideIcon)
	}

	if cfg.Spacing < 0 {
		return fmt.Errorf("spacing must be non-negative: %d", cfg.Spacing)
	}

	if cli.fontNum != 0 && (cfg.Fonts.Default != "" || cfg.Fonts.Number != "" || cfg.Fonts.Icon != "") {
		return errors.New("Only one of --font-num or Pango font descriptions is allowed")
	}

	return nil
}

func resolveConfig(fs *pflag.FlagSet, cli *cliFlags) (config, *configReloader, error) {
	cfg := defaultConfig()
	var reloader *configReloader

	if cli.config != "" {
		mtime, err := cfg.loadYAML(cli.config)
		if err != nil {
			if !fs.Changed("config") && errors.Is(err, os.ErrNotExist) {
				// Default config path is optional when absent.
			} else {
				return config{}, nil, err
			}
		} else {
			reloader = &configReloader{
				path:    cli.config,
				mtime:   mtime,
				fs:      fs,
				cli:     cli,
				warnOut: os.Stderr,
			}
		}
	}

	if err := applyCLIOverrides(&cfg, fs, cli); err != nil {
		return config{}, nil, err
	}

	return cfg, reloader, nil
}

func resolveOutput(cli *cliFlags) (string, error) {
	switch {
	case cli.output != "" && cli.outputEnv != "":
		return "", errors.New("Only one of --output or --output-env may be specified")
	case cli.output != "":
		return cli.output, nil
	case cli.outputEnv != "":
		oname, ok := os.LookupEnv(cli.outputEnv)
		if !ok {
			return "", fmt.Errorf("No such environment variable: %s", cli.outputEnv)
		}
		return oname, nil
	default:
		return "", nil
	}
}

func (c config) emitter(fontNum int) emitter {
	pango := fontNum == 0 && (c.Fonts.Default != "" || c.Fonts.Number != "" || c.Fonts.Icon != "" || c.Colors.Number != "" || c.Align != "")
	return emitter{
		pango:   pango,
		fontNum: fontNum,
		align:   c.Align,
		spacing: c.Spacing,
		fonts:   c.Fonts,
		colors:  c.Colors,
		icons:   c.Icons,
	}
}
