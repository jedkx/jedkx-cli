# jedkx-cli

A terminal app that lists every Claude Code and Codex chat on your machine and lets you jump back into one.

<img src="docs/screenshots/list.svg" alt="jedkx-cli: chats grouped by project" width="100%">

I use Claude Code and Codex across a lot of folders, and `--resume` only shows the chats of the folder
you're in. After a while I couldn't find anything, so I wrote this: one list, grouped by project,
with search. Press Enter and the chat opens next to the list.

It doesn't keep a copy of your chats. It reads the files the tools already write
(`~/.claude/projects`, `~/.codex/sessions`) and runs `claude --resume <id>` or `codex resume <id>`
in the right folder. The only thing it stores is your own names, pins and archive.

## Features

- Claude Code and Codex chats in one list, grouped by project, pinned ones on top
- Open a chat beside the list (`enter`), full screen (`o`) or in a new tab (`t`); `n` starts a new chat in that folder, in a new tab
- A chat that is already open is not opened twice: `enter` / `t` switches to its tab
- Search titles, first prompts, folders and branches; `ctrl+f` searches inside the chats too
- Preview the last few messages with `space`
- Rename, pin, archive, delete; select several (`x`, `ctrl+a`) and act on all of them
- Export a chat to Markdown (`e`), copy its resume command (`c`), open its folder (`f`)
- A **skills & md** tab with your skills, agents, commands and `CLAUDE.md` / `AGENTS.md` files
- Optional **share**: Claude Code and Codex use the same skills and the same global `AGENTS.md`, and
  each app can list, read and search the other's chats (see [Share](#share))
- `jedkx-cli stats` for token use per day (Claude Code)
- A Claude Code status line
- Which account Claude Code and Codex are signed in with, shown quietly in the list header and the status line
- Optional: my Claude Code theme and a Windows Terminal profile (see [Setup](#setup))

Big log files are never read whole: only the start and end of each file, and unchanged files are
cached, so a few hundred chats load in about 0.1 s.

## Screenshots

Rendered from the real UI with fake data (`internal/ui/shots_test.go`).

Preview of the selected chat:

<img src="docs/screenshots/preview.svg" alt="Preview of the last messages" width="100%">

Selecting a whole folder:

<img src="docs/screenshots/select.svg" alt="Chats selected across two projects" width="100%">

Skills and instruction files:

<img src="docs/screenshots/library.svg" alt="Skills, CLAUDE.md, agents and commands" width="100%">

As a narrow pane next to a chat:

<img src="docs/screenshots/narrow.svg" alt="The list as a narrow pane" width="340">

The status line (folder, branch, context use, lines changed, model):

<img src="docs/screenshots/statusline.svg" alt="The status line" width="100%">

Keys (`?`):

<img src="docs/screenshots/help.svg" alt="Help screen" width="100%">

## Install

**Windows:** download `jedkx-cli_windows_amd64.exe` from
[Releases](https://github.com/jedkx/jedkx-cli/releases/latest) and run it. It asks what to install
(one number, or several like `2 4`):

| Choice | Lists | Also changes |
|---|---|---|
| everything | Claude Code + Codex | Claude Code theme, Windows Terminal profile |
| Claude only | Claude Code | Claude Code theme |
| Codex only | Codex | nothing |
| terminal only | both | Windows Terminal profile |
| just the app | both | nothing |

Before changing any settings file it copies it into a backup folder next to the exe. If it's already
installed, the same exe offers to update or uninstall it.

**PowerShell / shell:**

```powershell
irm https://raw.githubusercontent.com/jedkx/jedkx-cli/main/scripts/install.ps1 | iex
```

```sh
curl -fsSL https://raw.githubusercontent.com/jedkx/jedkx-cli/main/scripts/install.sh | sh
```

No admin or sudo needed. Downloads are checked against the release's SHA-256 checksums.
Open a new terminal and run `jedkx-cli`.

## Usage

```
jedkx-cli                     the chat list
jedkx-cli .                   only chats from this folder
jedkx-cli last                continue the latest chat in this folder
jedkx-cli stats [--days 7]    token use per day and in the last 5 hours (each chat's tokens are also shown in the list, left of the time)
jedkx-cli sessions [query]    print chats (--json, --tool claude|codex, --all)
jedkx-cli clean               free disk: caches, snapshots, file history (--older 30: old chats)
jedkx-cli plugins             Claude Code plugins and MCP servers (enable|disable|update|remove <id>)
jedkx-cli share [on|off]      shared skills + AGENTS.md, chats seen from both apps (--only skills,md,mcp, --dry-run)
jedkx-cli login [codex]       sign in with another account
jedkx-cli setup               theme and terminal profile (--only claude|terminal, --undo)
jedkx-cli config [key [on|off]]   update.check, update.auto, animation, claude, codex, mouse, claude.deck
jedkx-cli update [--check]    install the latest release
jedkx-cli uninstall           remove it (--dry-run, --purge, --yes)
```

| Key | Action |
|---|---|
| `enter` | open beside the list (Windows Terminal / tmux); on a project: fold / unfold |
| `o` `t` `n` | full screen, new tab, new chat in the same folder (new tab) |
| `space` `s` | preview, change sort |
| `i` | read messages with line breaks and code blocks. Use `←` / `→` to change messages, `↑` / `↓` to scroll and `c` to copy the current message |
| `,` | settings, also under `m` → Settings |
| `/` `ctrl+f` | search, search inside chats |
| `←` `→` `z` `v` | fold / unfold, fold all, flat list |
| `x` `ctrl+a` | select, select all |
| `p` `r` `a` | pin, rename, archive (`a` in the archived tab brings it back) |
| `c` `f` `e` | copy resume command, open folder, export to Markdown |
| `d` | delete the chat's files (asks first) |
| `/` | search: words in any order, typos forgiven, `"exact words"`, `-leave-out`, filters `tool:codex` `p:project` `b:branch` `#tag` `since:3d` `older:30d` `is:pinned`; best matches first; when nothing matches it looks inside the chats by itself (`ctrl+f` does it at once; typos forgiven there too, most hits first) |
| `m` | more, a panel on the right (the list stays in view) with everything else — pin, rename, archive, tags, delete, full screen, Codex / Claude, compact, export, copy, folder, VS Code, sort, groups, refresh, free disk, old chats, account, notifications; each line shows its key, which works without `m` too |
| `tab` | … │ skills & md │ plugins & mcp (enter on/off, u update, d remove) |
| `tab` | all, claude, codex, archived, skills & md |
| `!` | notifications: what happened, with the time |
| `ctrl+r` `?` `q` | refresh chats + check for an update (chats also when you come back), help, quit |

## Setup

`jedkx-cli setup` is optional. It sets:

- **Claude Code:** the black and red jedkx Classic theme by default, the status line, spinner words and tips,
  and (Windows) a project tab color with a separate color when the chat is ready for you
  (in `~/.claude/settings.json`, other keys left as they are)
- **Windows Terminal:** a `jedkx-cli` profile using the matching palette and Consolas, plus a window theme
  whose tabs, tab strip and supported window borders follow the selected palette.
  Your profiles and your default profile stay as they are; to open new terminals in the jedkx look,
  pick it yourself: Settings › Startup › Default profile → jedkx-cli. Type `jedkx-cli` there for the list.

In **Settings**, enter an RGB hex color to change the app accent and the installed jedkx Claude
Code theme. **Claude Code colors** overrides individual theme colors such as message text,
prompt backgrounds, selection, and diffs. Hover and selection colors apply in Claude's fullscreen
renderer. Press `r` on a color to use the inherited value. The Windows Terminal finished-tab
color has its own setting. Claude supplies the title and status for new Claude tabs and panes by
default. Choose **Fixed jedkx title** if you use the name from the session list to identify and
focus the tab.

**Settings › Theme** offers jedkx Classic by default, Classic Cyan, Classic Violet, Classic Amber
and the charcoal-and-teal jedkx palette. The palette applies immediately in the
launcher and to new Claude tabs when the Claude and Windows Terminal integrations are installed.
Individual color overrides carry across palettes.

Claude opens in its native interface. jedkx manages session navigation and live status from its own screen.
While a Claude chat opened from jedkx works, a small animation sits above Claude's prompt
and beside "Claude working" in the list: **Shimmer** (a light sweeping across "working…",
the default), **Pulse** (rolling bars), **Wave** (a thin line), **Equalizer** (bouncing bars)
or **Off**. Pick it in Settings (`,` → Claude working animation) or with
`jedkx-cli config claude.animation <name>`. It applies to chats opened after the change and
rests when the window loses focus, under reduced motion, or with `animation` off.

The jedkx session list shows a **Live sessions** summary. Click **Working**, **Waiting**
or **Ready** to filter the list, and click again or press Escape to clear the filter.
Claude Code reports live status through its local session list. Chats tracked by the
launcher without detailed status appear as open. Live status is read when the list opens,
when you come back to it and on a rescan. While a session works and the list has the focus, the
**◉ Live** strip shows a moving trace and reads the status again every few seconds; otherwise
nothing runs in the background. Press **F6** to focus Live Sessions,
use **↑ / ↓** to move through the sessions, and press **Enter** to switch to the
running chat or attach to its background session. **Esc** goes back to the chat list.

With the mouse (on by default; `jedkx-cli config mouse off` gives the terminal its own text
selection back), click a chat to preview it, double-click to open it, and right-click or click **···**
for chat actions. Click a project heading to fold or expand it. On wide terminals,
drag the preview divider to resize it. In a narrow pane the preview opens under the
list. The mouse wheel scrolls the list or preview under the pointer. The `animation`
setting controls selection, preview and drawer transitions.

When resuming a Claude chat, jedkx also checks Claude's active-session list for a session
already open in another client. Older Claude versions continue to use jedkx's own tab markers.

`jedkx-cli setup --undo` (and uninstall) puts the old values back. If you changed one of them yourself
after setup, undo leaves your value alone.

Only want the status line?

```json
"statusLine": { "type": "command", "command": "jedkx-cli statusline" }
```

## Share

`jedkx-cli share on` (or `S` in the skills & md tab, or the **share** choice of the installer) keeps
one copy of what both tools read, so a change made in Claude Code shows up in Codex and the other way
round — in the terminal, the desktop apps and the IDE extensions alike:

| Part | How |
|---|---|
| `skills` | `~/.claude/skills` and `~/.codex/skills` become links (a junction on Windows) to one folder |
| `md` | `~/.codex/AGENTS.md` links to one shared `AGENTS.md`; `~/.claude/CLAUDE.md` gets one marked `@…/AGENTS.md` import line |
| `mcp` | a small MCP server, `jedkx-cli _mcp`, added with the tools' own `claude mcp add` / `codex mcp add`: ask either app to list, search or read a chat of the other one and carry on |

The shared folder is `%APPDATA%\jedkx-cli\share` (`~/.config/jedkx-cli/share`). Before anything moves,
both tools' files are copied into its `backup` folder. Skills with the same name and different content
stop it before anything changes. `share status` shows what is shared; if an editor replaced the linked
`AGENTS.md` with a new file, `share on` again takes the newer text and links it back.

`jedkx-cli share off` (and uninstall) gives each tool real files again holding the shared content,
so nothing is lost. If the `claude` / `codex` command is not on PATH (desktop app only), share prints
the one `mcp add` line to run yourself.

## Uninstall

```
jedkx-cli uninstall --dry-run     # show what would be removed
jedkx-cli uninstall
```

or Settings › Apps › jedkx-cli. Install writes down everything it adds; uninstall removes exactly that:
the program folder, its user PATH entry, the Apps entry, the cache and the setup changes.
Your names and pins are only deleted if you say so (or pass `--purge`).

## Privacy

No telemetry or account. Chats are only read on your machine. The signed-in e-mail is read from `~/.claude.json` and `~/.codex/auth.json` only to show it; tokens are never kept. The only network call is to GitHub to
check for a new release (turn off with `jedkx-cli config update.check off`, or keep the check and stop
auto-download with `update.auto off`).

## Development

Go 1.27, Bubble Tea and Lip Gloss.

```sh
go test ./...
go build -trimpath -ldflags "-s -w" ./cmd/jedkx-cli
JEDKX_SHOTS=docs/screenshots go test ./internal/ui -run TestScreenshots -count=1   # screenshots
```

```
cmd/jedkx-cli        entry point, installer, subcommands
internal/source      reading sessions (claude/, codex/), cache
internal/catalog     scan, merge, search, sort
internal/meta        names, pins, archive
internal/library     skills and instruction files
internal/share       one set of skills / AGENTS.md for both tools (share on|off)
internal/mcp         the read-only MCP server both tools start (jedkx-cli _mcp)
internal/ui          the TUI
internal/statusline  Claude Code status line
internal/setup       theme / terminal profile and undo
internal/update      release check and self-update
internal/install     install / uninstall
```

Adding another tool means one package implementing `source.Adapter` and one line in `catalog.Adapters()`.
Platform notes: [`docs/PLATFORMS.md`](docs/PLATFORMS.md).

Releases are built by GoReleaser when a `v*` tag is pushed.

Codex token stats aren't there yet; the Codex logs I had didn't contain usage data.

## License

MIT, Caner Coşkun. Claude Code and Codex belong to their makers; this only reads their files.
