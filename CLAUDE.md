# CLAUDE.md — jedkx-cli

Go CLI/TUI that lists and resumes Claude Code + Codex sessions. Public repo `github.com/jedkx/jedkx-cli`, English code/docs.
Architecture map: `README.md › Development`; platforms: `docs/PLATFORMS.md`.

## Rules

- **Read-only toward other tools.** Adapters (`internal/source/*`) never write to `~/.claude`, `~/.codex`, etc. Only exception: `Delete`, after an explicit y/n, through `source.RemoveUnder` (refuses paths outside the tool's session root). `internal/clean` empties only the folders it lists (caches, snapshots, file history — never `plugins/cache`, sessions or settings), after a yes. Plugins / MCP / login go through the tools' own commands (`claude plugin …`), never their files.
- **`setup` is the only other writer**: it sets a few keys in `~/.claude/settings.json` (statusLine, theme, spinnerVerbs, spinnerTipsOverride, companyAnnouncements, and on Windows a `hooks.SessionStart` entry `jedkx-cli _tabcolor` that greys the WT tab per project — it replaces other tab colourers, keeps other hooks; order-preserving), writes `~/.claude/themes/jedkx.json`, a Windows Terminal fragment (scheme + `jedkx-cli` profile = PowerShell in the jedkx colours, never auto-starts the list) and one WT key (`theme` + a `jedkx` themes entry). Never the user's default profile or other profiles' colours — the installer tells them in red how to pick the jedkx-cli profile; keys older versions set are given back by `RefreshTerminal` on start — opt-in, state in `setup.json`, reversed by `setup.Undo` (called by uninstall).
- **`share` is the third writer**, same contract as setup (opt-in, state in `share.json`, reversed by `share.Undo`, called by uninstall): links `~/.claude/skills` + `~/.codex/skills` to `paths.ShareDir()/skills` (junction on Windows), links `~/.codex/AGENTS.md` to the shared `AGENTS.md` (symlink, else hard link — write it in place, never rename over it) and adds one marked import block to `~/.claude/CLAUDE.md`. It copies both tools' files into `share/backup` first and refuses on a skill name conflict. MCP goes through `claude mcp add` / `codex mcp add` only. Undo always leaves real files holding the shared content. `jedkx-cli _mcp` (`internal/mcp`) is read-only and lives only as long as the tool that started it.
- **Platforms:** see `docs/PLATFORMS.md`; build tags only in `internal/install` and `internal/launch` (process checks).
- **Owned panes:** panes opened beside the list run via `jedkx-cli _pane <pid> -- …` and close when the list exits; one at a time (a new one closes the old via a stop file, `closePane`); tabs stay independent.
- **Light.** No new dependency without a reason; no background goroutines that outlive a command; no fixed-rate tickers (exceptions: an owned pane polls its owner process once a second, `internal/launch/pane.go`; the live strip steps every 120 ms and re-reads live status every ~5 s only while a listed session is working, the window has the focus and `animation` is on, `internal/ui/activity.go`). Nox follows J-Portfolio's scheduler 1:1 (`HiddenResident.tsx`, `residentAnimation.ts`, `art/resident/sheet.json` durations): "notice" once on open, rest 2.2–4.6 s then the staggered `residentBlink`; without a key ≥6.5 s "search", ≥22 s "sleepy" (sleeps until a key, then "wake"), one cue per 14 s; errors play "surprised" — one timer per frame, never a frame loop.
- **Clean uninstall.** Anything new that install creates on the machine must be a manifest `Item` in
  `internal/install` and be removed + verified by `Uninstall`. Paths come only from `internal/paths`.
- **Identity in one place:** product name, repo, mascot → `internal/app`; shared palettes → `internal/config/palette.go`; terminal styles → `internal/ui/theme.go`.
- Release asset names (`jedkx-cli_<os>_<arch>[.exe]`) must match `internal/update.AssetName()`, `.goreleaser.yaml` and `scripts/install.*`.
- Every rendered line must fit the terminal width (`internal/ui/view_test.go`).

## Commands

Needs Go 1.27+ on PATH (a per-user SDK install works).

```bash
gofmt -l . ; go vet ./... ; go test ./...
go build -trimpath -ldflags "-s -w -X github.com/jedkx/jedkx-cli/internal/app.Version=v0.1.0" -o dist/jedkx-cli.exe ./cmd/jedkx-cli
```

Before a release, by hand on Windows: run the exe → pick a choice → new terminal → `jedkx-cli` works; `uninstall --dry-run` lists only existing items; after uninstall the user PATH is unchanged and Settings › Apps has no entry; `update` from an older tag swaps the binary.
