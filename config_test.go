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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func parseTestFlagsRaw(t *testing.T, args ...string) (*pflag.FlagSet, *cliFlags) {
	t.Helper()
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	cli := registerFlags(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatalf("fs.Parse(%v) unexpected error: %v", args, err)
	}
	return fs, cli
}

func parseTestFlags(t *testing.T, args ...string) (*pflag.FlagSet, *cliFlags) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return parseTestFlagsRaw(t, args...)
}

func writeTempYAML(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("writing temp yaml: %v", err)
	}
	return p
}

func TestDefaultConfig(t *testing.T) {
	got := defaultConfig()
	want := config{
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

	if got != want {
		t.Fatalf("defaultConfig() = %+v, want %+v", got, want)
	}
}

func TestResolveConfigDefaults(t *testing.T) {
	fs, cli := parseTestFlags(t)
	got, reloader, err := resolveConfig(fs, cli)
	if err != nil {
		t.Fatalf("resolveConfig() unexpected error: %v", err)
	}
	if reloader != nil {
		t.Fatalf("expected nil reloader when default config file is absent, got %+v", reloader)
	}
	if want := defaultConfig(); got != want {
		t.Fatalf("resolveConfig() = %+v, want %+v", got, want)
	}
}

func TestResolveConfigFullYAML(t *testing.T) {
	path := writeTempYAML(t, "full.yaml", `
align: "-6pt"
spacing: 2
fonts:
  default: "Monospace 10"
  number: "Symbola 12"
  icon: "Symbols Nerd Font 14"
colors:
  number: "#CCCCCC"
  peer: "#00FF00"
  inside: "#FF0000"
  outside: "#FFFF00"
icons:
  stacked-peer: "S"
  tabbed-peer: "T"
  splith-inside: "h"
  splith-outside: "H"
  splitv-inside: "v"
  splitv-outside: "V"
`)

	fs, cli := parseTestFlags(t, "-c", path)
	got, reloader, err := resolveConfig(fs, cli)
	if err != nil {
		t.Fatalf("resolveConfig() unexpected error: %v", err)
	}
	if reloader == nil || reloader.path != path {
		t.Fatalf("expected reloader for %q, got %+v", path, reloader)
	}

	want := config{
		Align:   "-6pt",
		Spacing: 2,
		Fonts: fontsConfig{
			Default: "Monospace 10",
			Number:  "Symbola 12",
			Icon:    "Symbols Nerd Font 14",
		},
		Colors: colorsConfig{
			Number:  "#CCCCCC",
			Peer:    "#00FF00",
			Inside:  "#FF0000",
			Outside: "#FFFF00",
		},
		Icons: iconsConfig{
			StackedPeer:   "S",
			TabbedPeer:    "T",
			SplithInside:  "h",
			SplithOutside: "H",
			SplitvInside:  "v",
			SplitvOutside: "V",
		},
	}

	if got != want {
		t.Fatalf("resolveConfig() = %+v, want %+v", got, want)
	}
}

func TestResolveConfigPartialYAMLAndExplicitEmpty(t *testing.T) {
	path := writeTempYAML(t, "partial.yaml", `
spacing: 0
fonts:
  number: "Symbola 12"
colors:
  peer: "#123456"
  inside: ""
icons:
  tabbed-peer: "X"
`)

	fs, cli := parseTestFlags(t, "--config", path)
	got, _, err := resolveConfig(fs, cli)
	if err != nil {
		t.Fatalf("resolveConfig() unexpected error: %v", err)
	}

	want := defaultConfig()
	want.Spacing = 0
	want.Fonts.Number = "Symbola 12"
	want.Colors.Peer = "#123456"
	want.Colors.Inside = ""
	want.Icons.TabbedPeer = "X"

	if got != want {
		t.Fatalf("resolveConfig() = %+v, want %+v", got, want)
	}
}

func TestResolveConfigEmptyYAML(t *testing.T) {
	path := writeTempYAML(t, "empty.yaml", "# comments only\n")
	fs, cli := parseTestFlags(t, "-c", path)
	got, reloader, err := resolveConfig(fs, cli)
	if err != nil {
		t.Fatalf("resolveConfig() unexpected error: %v", err)
	}
	if reloader == nil {
		t.Fatal("expected non-nil reloader for existing empty config file")
	}
	if want := defaultConfig(); got != want {
		t.Fatalf("resolveConfig() = %+v, want %+v", got, want)
	}
}

func TestResolveConfigPrecedence(t *testing.T) {
	path := writeTempYAML(t, "override.yaml", `
align: "-4pt"
spacing: 3
fonts:
  default: "Mono 10"
  number: "Symbola 12"
  icon: "Nerd 14"
colors:
  number: "#AAA"
  peer: "#BBB"
  inside: "#CCC"
icons:
  stacked-peer: "Y"
  splith-outside: "O"
`)

	// Override only a subset via CLI; untouched YAML fields must not be clobbered by CLI defaults.
	fs, cli := parseTestFlags(t,
		"-c", path,
		"-a", "-6pt",
		"-s", "2",
		"--number-color", "#FFF",
		"--icon-font-desc", "Custom Icon 16",
		"--stacked-peer-icon", "C",
	)
	got, _, err := resolveConfig(fs, cli)
	if err != nil {
		t.Fatalf("resolveConfig() unexpected error: %v", err)
	}

	want := config{
		Align:   "-6pt",
		Spacing: 2,
		Fonts: fontsConfig{
			Default: "Mono 10",
			Number:  "Symbola 12",
			Icon:    "Custom Icon 16",
		},
		Colors: colorsConfig{
			Number:  "#FFF",
			Peer:    "#BBB",
			Inside:  "#CCC",
			Outside: dfltOutsideColor,
		},
		Icons: iconsConfig{
			StackedPeer:   "C",
			TabbedPeer:    dfltTabbedPeer,
			SplithInside:  dfltSplithInside,
			SplithOutside: "O",
			SplitvInside:  dfltSplitvInside,
			SplitvOutside: dfltSplitvOutside,
		},
	}

	if got != want {
		t.Fatalf("resolveConfig() = %+v, want %+v", got, want)
	}
}

func TestResolveConfigErrors(t *testing.T) {
	yamlWithFont := writeTempYAML(t, "font.yaml", "fonts:\n  number: \"Symbola 12\"\n")
	yamlWithNegSpacing := writeTempYAML(t, "neg-spacing.yaml", "spacing: -1\n")
	yamlWithStrSpacing := writeTempYAML(t, "str-spacing.yaml", "spacing: \"two\"\n")
	yamlWithFloatSpacing := writeTempYAML(t, "float-spacing.yaml", "spacing: 1.5\n")
	invalidYAML := writeTempYAML(t, "invalid.yaml", "fonts: [unclosed\n")
	unknownField := writeTempYAML(t, "unknown.yaml", "colors:\n  bogus: \"#FFF\"\n")
	yamlWithOutput := writeTempYAML(t, "output.yaml", "output: DP-1\n")
	yamlWithOutputEnv := writeTempYAML(t, "output-env.yaml", "output-env: MONITOR\n")

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "missing file",
			args:    []string{"-c", filepath.Join(t.TempDir(), "does-not-exist.yaml")},
			wantErr: "no such file",
		},
		{
			name:    "invalid yaml syntax",
			args:    []string{"-c", invalidYAML},
			wantErr: "decoding config",
		},
		{
			name:    "unknown field",
			args:    []string{"-c", unknownField},
			wantErr: "bogus",
		},
		{
			name:    "output rejected in yaml",
			args:    []string{"-c", yamlWithOutput},
			wantErr: "output",
		},
		{
			name:    "output-env rejected in yaml",
			args:    []string{"-c", yamlWithOutputEnv},
			wantErr: "output-env",
		},
		{
			name:    "font-num conflicts with cli font-desc",
			args:    []string{"--font-num", "2", "--font-desc", "Mono 10"},
			wantErr: "--font-num",
		},
		{
			name:    "font-num conflicts with cli number-font-desc",
			args:    []string{"--font-num", "2", "--number-font-desc", "Mono 10"},
			wantErr: "--font-num",
		},
		{
			name:    "font-num conflicts with cli icon-font-desc",
			args:    []string{"--font-num", "2", "--icon-font-desc", "Mono 10"},
			wantErr: "--font-num",
		},
		{
			name:    "font-num conflicts with yaml font",
			args:    []string{"--font-num", "2", "-c", yamlWithFont},
			wantErr: "--font-num",
		},
		{
			name:    "cli negative spacing short flag",
			args:    []string{"-s", "-1"},
			wantErr: "non-negative",
		},
		{
			name:    "cli negative spacing long flag",
			args:    []string{"--spacing=-2"},
			wantErr: "non-negative",
		},
		{
			name:    "yaml negative spacing",
			args:    []string{"-c", yamlWithNegSpacing},
			wantErr: "non-negative",
		},
		{
			name:    "yaml string spacing",
			args:    []string{"-c", yamlWithStrSpacing},
			wantErr: "decoding config",
		},
		{
			name:    "yaml float spacing",
			args:    []string{"-c", yamlWithFloatSpacing},
			wantErr: "decoding config",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fs, cli := parseTestFlags(t, tc.args...)
			_, _, err := resolveConfig(fs, cli)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.wantErr)) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestDefaultConfigPath(t *testing.T) {
	t.Run("XDG_CONFIG_HOME set", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "/tmp/custom-xdg")
		t.Setenv("HOME", "/tmp/custom-home")
		want := filepath.Join("/tmp/custom-xdg", dfltConfigFile)
		if got := defaultConfigPath(); got != want {
			t.Fatalf("defaultConfigPath() = %q, want %q", got, want)
		}
	})

	t.Run("XDG_CONFIG_HOME unset falls back to HOME", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "")
		_ = os.Unsetenv("XDG_CONFIG_HOME")
		t.Setenv("HOME", "/tmp/custom-home")
		want := filepath.Join("/tmp/custom-home", ".config", dfltConfigFile)
		if got := defaultConfigPath(); got != want {
			t.Fatalf("defaultConfigPath() = %q, want %q", got, want)
		}
	})

	t.Run("XDG_CONFIG_HOME empty falls back to HOME", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", "/tmp/custom-home")
		want := filepath.Join("/tmp/custom-home", ".config", dfltConfigFile)
		if got := defaultConfigPath(); got != want {
			t.Fatalf("defaultConfigPath() = %q, want %q", got, want)
		}
	})

	t.Run("both unset", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "")
		_ = os.Unsetenv("XDG_CONFIG_HOME")
		t.Setenv("HOME", "")
		_ = os.Unsetenv("HOME")
		if got := defaultConfigPath(); got != "" {
			t.Fatalf("defaultConfigPath() = %q, want \"\"", got)
		}
	})
}

func TestResolveConfigDefaultFileAutoLoad(t *testing.T) {
	t.Run("absent default file uses defaults", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
		fs, cli := parseTestFlagsRaw(t)
		got, reloader, err := resolveConfig(fs, cli)
		if err != nil {
			t.Fatalf("resolveConfig() unexpected error: %v", err)
		}
		if reloader != nil {
			t.Fatalf("expected nil reloader, got %+v", reloader)
		}
		if want := defaultConfig(); got != want {
			t.Fatalf("resolveConfig() = %+v, want %+v", got, want)
		}
	})

	t.Run("present default file loads and caches mtime", func(t *testing.T) {
		xdg := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", xdg)
		p := filepath.Join(xdg, dfltConfigFile)
		if err := os.WriteFile(p, []byte("spacing: 3\ncolors:\n  number: \"#123\"\n"), 0o600); err != nil {
			t.Fatalf("writing default config: %v", err)
		}
		info, err := os.Stat(p)
		if err != nil {
			t.Fatalf("stat default config: %v", err)
		}

		fs, cli := parseTestFlagsRaw(t)
		got, reloader, err := resolveConfig(fs, cli)
		if err != nil {
			t.Fatalf("resolveConfig() unexpected error: %v", err)
		}
		if got.Spacing != 3 || got.Colors.Number != "#123" {
			t.Fatalf("unexpected loaded config: %+v", got)
		}
		if reloader == nil || reloader.path != p || !reloader.mtime.Equal(info.ModTime()) {
			t.Fatalf("unexpected reloader: %+v (want path=%q mtime=%v)", reloader, p, info.ModTime())
		}
	})

	t.Run("invalid default file returns error", func(t *testing.T) {
		xdg := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", xdg)
		p := filepath.Join(xdg, dfltConfigFile)
		if err := os.WriteFile(p, []byte("spacing: [bad\n"), 0o600); err != nil {
			t.Fatalf("writing invalid default config: %v", err)
		}

		fs, cli := parseTestFlagsRaw(t)
		if _, _, err := resolveConfig(fs, cli); err == nil {
			t.Fatal("expected error for invalid default config file, got nil")
		}
	})

	t.Run("empty --config disables default file", func(t *testing.T) {
		xdg := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", xdg)
		p := filepath.Join(xdg, dfltConfigFile)
		if err := os.WriteFile(p, []byte("spacing: 5\n"), 0o600); err != nil {
			t.Fatalf("writing default config: %v", err)
		}

		fs, cli := parseTestFlagsRaw(t, "-c", "")
		got, reloader, err := resolveConfig(fs, cli)
		if err != nil {
			t.Fatalf("resolveConfig() unexpected error: %v", err)
		}
		if reloader != nil {
			t.Fatalf("expected nil reloader when -c \"\" passed, got %+v", reloader)
		}
		if want := defaultConfig(); got != want {
			t.Fatalf("resolveConfig() = %+v, want %+v", got, want)
		}
	})
}

func TestCLINonIntegerSpacing(t *testing.T) {
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	registerFlags(fs)
	if err := fs.Parse([]string{"-s", "abc"}); err == nil {
		t.Fatal("expected error for non-integer --spacing, got nil")
	}
}

func TestResolveOutput(t *testing.T) {
	t.Run("neither set", func(t *testing.T) {
		_, cli := parseTestFlags(t)
		got, err := resolveOutput(cli)
		if err != nil || got != "" {
			t.Fatalf("resolveOutput() = (%q, %v), want (\"\", nil)", got, err)
		}
	})

	t.Run("output flag", func(t *testing.T) {
		_, cli := parseTestFlags(t, "-o", "DP-1")
		got, err := resolveOutput(cli)
		if err != nil || got != "DP-1" {
			t.Fatalf("resolveOutput() = (%q, %v), want (\"DP-1\", nil)", got, err)
		}
	})

	t.Run("output-env present", func(t *testing.T) {
		t.Setenv("TEST_I3_MONITOR", "HDMI-1")
		_, cli := parseTestFlags(t, "--output-env", "TEST_I3_MONITOR")
		got, err := resolveOutput(cli)
		if err != nil || got != "HDMI-1" {
			t.Fatalf("resolveOutput() = (%q, %v), want (\"HDMI-1\", nil)", got, err)
		}
	})

	t.Run("output-env missing", func(t *testing.T) {
		_, cli := parseTestFlags(t, "--output-env", "TEST_I3_UNSET_VAR_XYZ")
		if _, err := resolveOutput(cli); err == nil {
			t.Fatal("expected error for unset environment variable, got nil")
		}
	})

	t.Run("both set", func(t *testing.T) {
		_, cli := parseTestFlags(t, "-o", "DP-1", "--output-env", "MONITOR")
		if _, err := resolveOutput(cli); err == nil {
			t.Fatal("expected error when both --output and --output-env are set, got nil")
		}
	})
}

func TestConfigEmitterPangoActivation(t *testing.T) {
	tests := []struct {
		name      string
		cfg       config
		fontNum   int
		wantPango bool
	}{
		{
			name:      "defaults only",
			cfg:       defaultConfig(),
			wantPango: false,
		},
		{
			name:      "default font enables pango",
			cfg:       config{Fonts: fontsConfig{Default: "Mono 10"}},
			wantPango: true,
		},
		{
			name:      "number font enables pango",
			cfg:       config{Fonts: fontsConfig{Number: "Symbola 12"}},
			wantPango: true,
		},
		{
			name:      "icon font enables pango",
			cfg:       config{Fonts: fontsConfig{Icon: "Nerd 14"}},
			wantPango: true,
		},
		{
			name:      "number color enables pango",
			cfg:       config{Colors: colorsConfig{Number: "#CCC"}},
			wantPango: true,
		},
		{
			name:      "align enables pango",
			cfg:       config{Align: "-6pt"},
			wantPango: true,
		},
		{
			name:      "nonzero font-num disables pango",
			cfg:       config{Colors: colorsConfig{Number: "#CCC"}},
			fontNum:   1,
			wantPango: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.cfg.emitter(tc.fontNum)
			if got.pango != tc.wantPango {
				t.Fatalf("emitter.pango = %v, want %v", got.pango, tc.wantPango)
			}
		})
	}
}
