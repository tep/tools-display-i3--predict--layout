# AGENTS.md

`i3-predict-layout` is a single-package Go CLI (`package main`, module `toolman.org/tools/display/i3-predict-layout`, GPLv2+) that subscribes to i3 IPC events, predicts the container layout and placement for the next opened window, and prints a formatted status-bar indicator line to stdout (Polybar by default, or Pango markup with `--font-desc`).

## Repository Structure

Flat single-package layout at the repo root (no subpackages, Makefile, CI config, or `*_test.go` files yet):

- `main.go` — CLI flag registration (`pflag`), initialization via `toolman.Init(toolman.Quiet())`, i3 event loop (`run`), event filtering (`eventProc`), and dispatch (`predictLayout`).
- `active.go` — Resolves the active leaf node on a specific output at startup (`activeOutputNode`, `activeNode`) using `i3.GetWorkspaces()` and `i3.GetTree()`.
- `stack.go` — Builds the focused/target window's container ancestry stack (`windowStack`) and computes peer count (`peers`), floating check (`isFloating`), and layout prediction (`nextLayout`, `nextLayoutString`).
- `emitter.go` — Output configuration (`emitter`), default colors/icons (`dflt*`), mapping of `(i3.Layout, placement)` to icon/color, boxed count formatting (`numberIcon`), and stdout emission (`emit`).
- `indicator.go` — Formats an `indicator` struct as Polybar tags (`%{F...}`, `%{T...}`) or Pango `<span ...>` markup.
- `go.mod` / `go.sum` — Go module (`go 1.12`); dependencies: `github.com/spf13/pflag`, `go.i3wm.org/i3`, `toolman.org/base/log/v2`, `toolman.org/base/toolman/v2`.
- `.gitignore` — Ignores the built `./i3-predict-layout` binary.
- `COPYING` — GPLv2 license text.

## Build, Test, and Lint Commands

- **Build**: `go build .` (writes `./i3-predict-layout`, which is gitignored) or `go build -o /dev/null .` for a dry check.
- **Test**: `go test ./...` (no test files exist yet; add `*_test.go` in `package main`).
- **Vet / Lint**: `go vet ./...`
- **Format**: `gofmt -l .` (check) / `gofmt -w .` (apply)

No third-party linter configuration exists in this repo; rely on `go vet` and `gofmt`.

## Architecture & Data Flow

1. **Startup & CLI flags (`main.go`)**:
   - `init()` binds flags to package globals (`output`/`-o`, `output-env`, and `emitr` fields: `font-num`, `font-desc`, `peer-color`, `inside-color`, `outside-color`, and six `*-icon` flags).
   - `main()` calls `toolman.Init(toolman.Quiet())` (which parses `pflag` flags and configures `toolman.org/base/log/v2`), rejects conflicting flag pairs (`--output` with `--output-env`; `--font-num` with `--font-desc`), enables Pango mode when `--font-desc != ""`, and calls `run(oname)`.
2. **Event loop (`main.go`, `active.go`)**:
   - `run()` subscribes to `i3.WindowEventType` and `i3.BindingEventType`.
   - When scoped to an output (`oname != ""`), `activeOutputNode(oname)` locates the visible workspace on that output and follows `Focus[0]` down `Nodes` to emit an initial prediction before blocking on events.
   - `eventProc()` filters to `*i3.WindowEvent` with `Change == "focus"` and `*i3.BindingEvent` with `Change == "run"` whose command starts with `split`, `layout`, or `focus`.
3. **Tree traversal & prediction (`stack.go`)**:
   - `windowStack(window)` queries `i3.GetTree()` and walks from root via `FindFocused` (`window == 0`) or `FindChild` (`window != 0`), prepending nodes from `WorkspaceNode` down so `s.nodes[0]` is the target node, `s.nodes[1]` is its parent, and `s.nodes[2]` is its grandparent.
   - `predictLayout()` skips windows on other outputs (`oname != "" && s.output != oname`) and floating containers (`s.nodes[1].Type == i3.FloatingCon`).
   - `nextLayout()` predicts `(i3.Layout, placement)` where `placement` is `peer`, `inside`, or `outside`:
     - Parent `Stacked` or `Tabbed` -> `(parentLayout, peer)`.
     - Parent `SplitH` or `SplitV` -> `inside` if `s.peers() == 0` or grandparent is `Stacked`/`Tabbed`; otherwise `outside`.
     - Fallback -> `(s.ancestorLayout(0), outside)` if non-empty, else `("", "")`.
4. **Formatting & emission (`emitter.go`, `indicator.go`)**:
   - `emitter.emit(s)` builds an `indicator` (boxed `peers()+1` glyph, first rune of the layout icon via `icon.String()`, color, font) and prints either `ind.pango()` or `ind.polybar()` to stdout.

## Conventions & Gotchas

- **Initialization & logging**: Do not call `pflag.Parse()` directly; `toolman.Init(toolman.Quiet())` handles flag parsing and logging setup (`toolman.org/base/log/v2`, including leveled `log.V(1)`).
- **Formatting & imports**: Standard `gofmt`. Imports are grouped into stdlib, third-party (`github.com/...`), `go.i3wm.org/i3`, and `toolman.org/...`.
- **License header**: `main.go`, `active.go`, `stack.go`, and `emitter.go` include the GPLv2+ header (`Copyright © 2018 Timothy E. Peoples <eng@toolman.org>`); `indicator.go` currently omits it. Match the existing header on new source files.
- **Package-private scope**: All symbols are unexported in `package main`; runtime formatting state lives in the package-level `emitr` variable.
- **Go version compatibility**: `go.mod` targets `go 1.12`. Avoid relying on newer Go language/stdlib features unless intentionally bumping the `go` directive.
- **Unit testing without i3**: `windowStack` and `activeOutputNode` call `i3.GetTree()` / `i3.GetWorkspaces()` directly, while `stack` methods (`nextLayout`, `peers`, `isFloating`), `emitter` helpers, and `indicator` (`polybar`, `pango`) are pure and can be tested directly with synthetic `i3.Node` / `stack` values.
- **Known edge cases in existing code**:
  - `emitter.numberIcon()` (`emitter.go`): `dfltNumberIcons` currently contains 10 runes (indices `0..9`), so `ni[10]` will panic if `s.peers()+1 >= 10`.
  - `icon.String()` (`emitter.go`): Always truncates icon strings to their first rune (`[]rune(i)[0]`).
  - `indicator.pango()` (`indicator.go`): Guards `font_desc` with `i.font != "0"` rather than `i.font != ""`.
