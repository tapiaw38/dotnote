# Dotnote

A local-first Markdown notes app for Linux (Wayland and X11) and Windows, built with Go, Vue 3 and [Wails](https://wails.io). Your notes live in a SQLite database on your machine.

## Features

- **Organization:** nested notebooks with icons, tags, statuses (Active, On hold, Completed, Dropped), pinned notes, trash that empties after 30 days, and revisions compared with the current note.
- **Workspaces:** focus the whole window on one notebook and the notebooks inside it.
- **Note list:** task progress and highlighted search matches.
- **Editor:** Markdown with edit, split and preview views; focus mode; optional Vim mode; several cursors; list indentation with `Tab`; tables, task lists, alerts, `$$…$$` math, Mermaid diagrams and emoji. Click an image, or a diagram in the preview, to change its size.
- **Pasting links:** on request, a link with the page title or the code of a GitHub line range.
- **Links:** between notes with `dotnote:<id>`, also to a heading or specific lines, with the list of notes that link to the open one.
- **Templates** for notes and notebooks.
- **Import and export:** Markdown files or folders, HTML export and publishing as a GitHub Gist.
- **Folder sync:** keep a notebook and a folder of `.md` files in step, both ways.
- **Cloud Sync (free beta):** keep notes and attachments on several devices, encrypted before they leave yours. It needs a Dotnote account, which is optional.
- **Agents over MCP** (Claude Code, Codex and others), with change approval.
- **Optional AI:** suggestions and editing with Anthropic, OpenAI, an OpenAI-compatible provider or Dotnote AI. `Tab` accepts a suggestion; in the Android beta, tap it. Linked notes are only used as context if you turn it on.
- **Backups**, manual and automatic.

## Install

On Linux (x86-64, glibc 2.35 or newer, GTK 3 and WebKitGTK 4.1):

```sh
curl -fsSL https://raw.githubusercontent.com/tapiaw38/dotnote/main/install.sh | sh
dotnote
```

It downloads the latest [release](https://github.com/tapiaw38/dotnote/releases), verifies its SHA-256 checksum and installs it for your user under `~/.local`. It never runs `sudo`: if a library is missing, it prints the command for your distribution. Run it again to update; your notes and settings are kept.

To install a specific release:

```sh
curl -fsSL https://raw.githubusercontent.com/tapiaw38/dotnote/main/install.sh | DOTNOTE_VERSION=0.2.0 sh
```

To uninstall (your notes in `~/.config/Dotnote` are not touched):

```sh
rm -f ~/.local/bin/dotnote
rm -f ~/.local/share/applications/dotnote.desktop
rm -f ~/.local/share/applications/dotnote-wails.desktop
rm -f ~/.local/share/icons/hicolor/512x512/apps/dotnote.png
rm -f ~/.local/share/icons/hicolor/512x512/apps/dotnote-wails.png
```

If `dotnote.desktop` belongs to another app, the installer used `dotnote-wails.desktop`: skip the `dotnote.desktop` and `dotnote.png` lines. If `XDG_DATA_HOME` is set, the launcher and icons are under that directory instead of `~/.local/share`.

## Install on Windows

On Windows 10 or 11 (x86-64), with the Microsoft Edge WebView2 Runtime, from PowerShell:

```powershell
irm https://raw.githubusercontent.com/tapiaw38/dotnote/main/install.ps1 | iex
```

It verifies the checksum, installs `dotnote.exe` in `%LocalAppData%\Programs\Dotnote`, adds a Start menu shortcut and puts the folder on your user `PATH`. It never asks for administrator rights. Run it again to update; set `$env:DOTNOTE_VERSION = '0.2.0'` first to install a specific release.

The executable is not code-signed. If you download it by hand from the releases page, SmartScreen may warn: check it against `SHA256SUMS`, then choose **More info → Run anyway**.

To uninstall (your notes in `%AppData%\Dotnote` are not touched), close Dotnote and run:

```powershell
$directory = "$env:LOCALAPPDATA\Programs\Dotnote"
Remove-Item -Recurse -Force $directory
Remove-Item -Force "$([Environment]::GetFolderPath('Programs'))\Dotnote.lnk"
$key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
$entries = $key.GetValue('Path', '', 'DoNotExpandEnvironmentNames') -split ';' | Where-Object { $_ -and $_ -ne $directory }
$key.SetValue('Path', ($entries -join ';'), 'ExpandString')
$key.Close()
```

The installer also registers `dotnote:` links for the current user. To remove the registration, first confirm `HKCU:\Software\Classes\dotnote\shell\open\command` still points to this installation, then remove `HKCU:\Software\Classes\dotnote`.

Differences from Linux:

- PDF export needs Microsoft Edge.
- System-wide shortcuts are registered by Dotnote itself (Preferences → Keybindings), with accelerators such as `<Ctrl><Alt>d`. Register them again after restarting the app.
- File names are compared ignoring case, and names Windows reserves (such as `CON`) get a `_` prefix in synced folders.

## Profile

The default profile is `~/.config/Dotnote` on Linux (`XDG_CONFIG_HOME` is honored) and `%AppData%\Dotnote` on Windows. To use another one, for example when testing:

```sh
dotnote --user-data-dir /tmp/dotnote-test
```

## Terminal and external links

On Linux, enable terminal commands in Preferences → Integrations. They are off by default: once enabled, any terminal program, including an agent, can read and change **all** notes, not just shared notebooks. They work with Dotnote open or closed; a new profile must first be opened in Dotnote.

```sh
dotnote ls --notebook Work --tag deploy --status Active
dotnote cat <id> > note.md
dotnote show <id>
dotnote new 'Release notes' --notebook Work --tag release < notes.md
printf 'More details\n' | dotnote append <id>
dotnote edit <id>
```

Notes can be identified by full ID, a unique prefix of at least four characters, exact title or a `dotnote:` link. `ls`, `cat` and `new` accept `--json`. `edit` uses `VISUAL` or `EDITOR`; `show` uses `PAGER` when needed. On Windows, these terminal commands are not yet available.

On Linux and Windows, `dotnote open <id>` and external `dotnote:<id>` or `dotnote://<id>/` links open the main window even when terminal commands are disabled. Links can include `#heading`, `#L12` or `#L12-L20`. Opening by short ID or title requires enabling terminal commands. The note menu can copy its address. See [terminal details](docs/terminal.md) and [platform verification](docs/platforms.md).

## Main shortcuts

| Shortcut | Action |
| --- | --- |
| `Ctrl+N` | New note |
| `Ctrl+T` | New note from template |
| `Ctrl+K` | Quick open |
| `Ctrl+F` | Search |
| `Ctrl+E` | Preview |
| `Ctrl+P` | Split view |
| `Ctrl+/` | Show or hide the sidebar |
| `Ctrl+Shift+D` | Focus mode |
| `Ctrl+Shift+A` | Review agent proposals (configurable; unassigned if already used) |
| `Ctrl+,` | Preferences |

In the editor:

| Shortcut | Action |
| --- | --- |
| `Ctrl+click` | Add a cursor |
| `Ctrl+Alt+Up` / `Ctrl+Alt+Down` | Add a cursor above or below |
| `Alt+drag` | Rectangular selection |
| `Ctrl+Shift+J` | Select the next occurrence |
| `Ctrl+Shift+L` | Select all occurrences |
| `Esc` | Back to one cursor |
| `Tab` / `Shift+Tab` | Nest or move up list items |
| `Ctrl+M` | Let Tab move the focus, until pressed again |
| `Alt+Enter` | Choose what to do with a pasted link |

Some desktops keep `Alt+drag` or `Ctrl+Alt` arrows for moving windows; `Ctrl+click` always works. The occurrence shortcuts can be changed in Preferences → Keybindings; a profile that already uses one of those combinations for another command keeps it, and the new command starts without a shortcut.

You can change them in Preferences → Keybindings.

## Folder sync

Link a folder from a notebook's menu; its `.md` files and the notes are kept identical.

- If both sides change the same note, it is marked as a conflict and both versions are kept. The conflict clears once they match again.
- If the folder disappears (branch switch, folder moved or archived), the link pauses and the sidebar says so. It resumes on its own if the folder comes back at the same path, or you can pick the new location without losing the last common version.
- If a file that was already synced goes missing, it is not recreated and the note is not deleted. The note offers “Recreate file” or “Stop syncing this note”.

## Cloud Sync

Sign in from Preferences → Profile, then open Preferences → Sync. The first device creates a recovery code, and other devices join with it. Keep that code: without it and an active device, the cloud copy cannot be recovered.

- **When it runs:** when Dotnote opens, a few seconds after an edit, every minute while it is open, and with **Sync now**.
- **Conflicts:** edits to different parts of a note are merged. If they overlap, the other version is kept as a “(conflicted copy)”.
- **Images:** they are resized to 2000 px and compressed before they are encrypted and uploaded. The device where you added a picture keeps the original; other devices get the compressed one. You can turn this off in Sync.
- **Unused images:** Sync lists cloud images that no note uses, so you can delete them.

The server cannot read your notes or images. It does see their size, when they change, and which encrypted files are unused. Use the same Dotnote version on every device: 0.8.0 and earlier cannot download compressed images.

## Automatic cleanup

- Notes are deleted 30 days after they go to the trash. Notes that were already there when you updated get 30 days from the update, and so do the notes in a backup you restore.
- Attachments on this device are deleted after 30 days without use. A note, one of its revisions, a template or a pending agent proposal counts as use.

## Agents (MCP)

In Preferences → Agent bridge, enable access, choose which notebooks to share and copy the command for your agent:

```sh
claude mcp add dotnote --scope user -- dotnote mcp --user-data-dir ~/.config/Dotnote
codex mcp add dotnote -- dotnote mcp --user-data-dir ~/.config/Dotnote
```

Dotnote must be running. Agents only reach the notebooks you share. They can:

- list and search notes, read them and list the shared notes that link to one (up to 50);
- read attachments of shared notes: images and text files up to 5 MB;
- propose new notes, changes, status and checkbox changes, notebooks inside a shared one and folder links;
- with **Direct write**, also write, move, trash and tag notes, create notebooks and add attachments of up to 350 KB.

With **Share custom templates**, off by default, they can also use your own note templates and their instructions for agents.

Agents propose changes and you approve them; direct write is opt-in. Linking or moving a folder always needs approval. If you edit a note that an agent has just changed, your text is kept separately as a “(conflicted copy)”. The guide for agents is in [`skills/dotnote/SKILL.md`](skills/dotnote/SKILL.md).

# Development, build and install

## Requirements (Linux)

Go 1.26, Node.js/npm, the Wails CLI, GTK 3 and the WebKitGTK 4.1 development packages (`pkg-config` must find `gtk+-3.0` and `webkit2gtk-4.1`). Install the Wails CLI with:

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4
```

Add `$(go env GOPATH)/bin` to your `PATH`.

## Commands

```sh
cd frontend && npm ci && npm run build
cd ..
go test ./...
wails dev
wails build -tags webkit2_41
```

Wails runs the frontend hooks declared in `wails.json`; the explicit npm command checks the frontend on its own. The build produces `build/bin/dotnote` with the frontend embedded, so running it does not need Node.js.

To check the requirements, build and install this checkout for the current user (binary in `~/.local/bin`, icon and desktop entry in `~/.local/share`):

```sh
./install.sh --check
./install.sh
```

`./install.sh --release` installs the published release from a checkout instead. If a `dotnote.desktop` launcher that does not belong to this install already exists, the app is registered as `dotnote-wails.desktop` so it is not overwritten. To uninstall, see [Install](#install).

## Quick capture and secondary window

The binary accepts the global flags `--quick-note` (opens a compact capture window that saves to the selected notebook and discards empty notes) and `--toggle-window` (shows or hides the main window). If Dotnote is already running for the profile, the second instance forwards those flags to it; add `--user-data-dir <profile>` to target a specific profile.

System-wide shortcuts are registered through the XDG `org.freedesktop.portal.GlobalShortcuts` portal (Preferences → Keybindings → System-wide shortcuts). When the compositor does not provide that portal, Preferences shows the commands to bind in your desktop instead:

```sh
dotnote --toggle-window
dotnote --quick-note
```

## Local HTTP API (optional)

The local HTTP API is off by default. Enable it in Preferences → Integrations → Local HTTP API. It listens only on `127.0.0.1` (default port 19840) and uses a bearer token stored in the system keyring, which you can copy or regenerate. Read-only mode rejects writes with `403`; updates require the note's `version` (`updatedAt`) and return `409` if it is stale.

```sh
TOKEN='<token copied from Preferences>'
BASE='http://127.0.0.1:19840'

curl -s -H "Authorization: Bearer $TOKEN" "$BASE/notes"
curl -s -H "Authorization: Bearer $TOKEN" --get --data-urlencode 'q=tag:release status:Active' "$BASE/notes"
curl -s -H "Authorization: Bearer $TOKEN" "$BASE/notebooks"
curl -s -H "Authorization: Bearer $TOKEN" "$BASE/tags"

curl -s -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"title":"From script","body":"# Hello","tags":["api"]}' "$BASE/notes"

# Use the returned updatedAt as version in PATCH:
curl -s -X PATCH -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":1700000000000,"title":"Updated","body":"New body","status":"Completed"}' "$BASE/notes/<id>"

curl -s -X DELETE -H "Authorization: Bearer $TOKEN" "$BASE/notes/<id>"
```

## Canonical local library (SQLite)

The library (notes, notebooks, tags, statuses, revisions, trash, activity and metadata) lives in `<profile>/library.sqlite`; SQLite is the only source of truth. On the first run with a valid `notes.json`, a dated backup is created in `<profile>/backups/` and everything is migrated in one transaction without modifying the source JSON. After migrating, `notes.json` stays as an untouched backup file that is never read or updated at runtime. Preferences (`workspace-settings.json`, `ui-state.json`, `onboarding.json`) and keyring credentials remain outside SQLite.

Manual and automatic backups are consistent SQLite snapshots that include the referenced attachments, even those referenced only by revisions and templates. Restoring prepares and validates the copy before replacing the database and keeps a recovery copy. Folder sync still exchanges Markdown per notebook and applies changes to the SQLite repository, without using `notes.json`. If `library.sqlite` is corrupt or cannot be opened, the app blocks writes and shows the error; recover by restoring a SQLite snapshot, with no fallback to JSON.

## Tests

```sh
make test
make gen-mocks
make check-arch
cd frontend
npm run build
npm run format:check
npm run test:modal
npm run test:services
npm run test:agent
npm run test:editor
npm run test:table
npm run test:slash
npm run test:images
npm run test:external
npm run test:narrow
npm run test:remote
npm run test:preview
npm run test:vim
```

`make gen-mocks` regenerates the `mockgen` mocks and must leave no `git diff`. `make check-arch` enforces the layer rules on Go and the frontend, the no-comments rule, `go vet` and the architecture tests.

The browser-based frontend tests need Chromium: Playwright's (`~/.cache/ms-playwright`) or the one set in `CHROME`. Always use temporary profiles, never `~/.config/Dotnote`.

## Architecture

The backend is hexagonal, modeled on `auth-api-be`; the frontend is layered, modeled on `practiq-fe`.

- **Domain** (`internal/domain`): pure Go standard library, no serialization tags. Business rules are receiver methods on the entities; partial updates use `Optional[T]` and `*Patch` structs.
- **DTO boundaries:** persistence codecs live in the datasources, use cases declare `XInput` and `XOutput{Data}` with explicit `*OutputData` mappers, and each entry point (Wails, HTTP API, MCP) has its own `*Request` structs. Domain structs never cross a serialization boundary.
- **Errors:** a catalog in `internal/platform/errors/mappings` with codes of the form `{domain}:{action}:{type}`.
- **Frontend flow:** `service -> Pinia store -> composable -> component`. Only services talk to Wails, stores receive their service by injection, and only composables emit notices. Components declare their contracts in a sibling `Component.types.ts`.
- **No comments in code.** Intent goes in names and types; non-obvious constraints are documented in [`docs/`](docs).

The full rules and the order for building a feature are in [`AGENTS.md`](AGENTS.md).

## Layout

| Path | Contents |
| --- | --- |
| `internal/domain` | pure entities, value types and business rules |
| `internal/usecases` | one use case per operation, with `engine/` coordinators for long-lived work |
| `internal/adapters/datasources` | SQLite and filesystem repositories, codecs and embedded catalogs |
| `internal/adapters/integrations` | HTTP, Unix sockets, keyring, PDF and desktop ports |
| `internal/adapters/wails`, `httpapi`, `mcpserver` | transport adapters |
| `internal/platform` | bootstrap, app context, error catalog and shared utilities |
| `frontend/src` | Vue 3 interface: `services`, `stores`, `composables`, `components`, `views`, `types` |
| `docs` | runtime constraints for the backend, Wails, editor and preview |
| `skills/dotnote` | guide for agents |
| `design` | design and migration notes |

## Support Dotnote

Dotnote is free and open source. Donations help pay for the domain, development and the sync service.

**[♥ Sponsor on GitHub](https://github.com/sponsors/tapiaw38)** (monthly or one-time, in US dollars)

**[☕ Buy me a coffee](https://cafecito.app/dotnote)** (on Cafecito, in Argentine pesos)

## License

Copyright (C) 2026 Walter Tapia.

Dotnote is free software under the [GNU Affero General Public License, version 3](LICENSE) (`AGPL-3.0-only`). It comes with no warranty. The [Lucide](https://lucide.dev) icons, including the set offered for notebooks, keep their own [ISC license](frontend/src/assets/icons/lucide/LICENSE), which the app bundles with the icon data.

The license does not cover the Dotnote name or logo: see [TRADEMARKS.md](TRADEMARKS.md). To contribute, read [CONTRIBUTING.md](CONTRIBUTING.md).

## Known limitation

The window asks for a minimum width of 720 px. Some tiling compositors ignore it and, below that width, clip the right edge.
