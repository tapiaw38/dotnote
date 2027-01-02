# Changelog

All notable changes to Dotnote are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.8.2] - 2027-01-02

### Added

- Change the size of an image from the editor or the preview: click it and choose Auto, Small, Half or Full, or drag its corner. Hold Shift to snap to 25, 50, 75 or 100%.
- Mermaid diagrams can be resized from the preview. The width is saved in the note, as in ` ```mermaid w:480 `, and HTML and PDF exports use it.
- In the Android beta, touch and hold a note to share it with another app, copy its content or copy its public link.

### Changed

- In Preferences, actions that delete data are shown in red, and Cancel comes before the main action when setting up Sync.
- In the Android beta, menus and dialogs close by dragging them down or tapping outside, and Preferences buttons are the same size.

### Fixed

- In the Android beta, the back button closes an open selector instead of the whole Preferences screen.
- In the Android beta, you can scroll a note with your finger over a diagram.
- The image compression option in Sync is aligned with its text.

## [0.8.1] - 2027-01-02

**Save a backup before updating.** The library database moves to a new version, and Dotnote 0.8.0 and earlier cannot open it afterwards. Update every synced device: 0.8.0 and earlier cannot download compressed images.

### Added

- Images are resized to 2000 px and compressed before Cloud Sync uploads them. The device that added a picture keeps the original. It is on by default and can be turned off in Sync.
- Sync lists cloud images that no note uses, and can delete them.
- In the Android beta, tapping an AI suggestion accepts it.

### Changed

- Notes are deleted 30 days after they go to the trash. For notes already there, the 30 days start with this update.
- Attachments that nothing uses are removed from the device after 30 days.

## [0.8.0] - 2027-01-01

**Save a backup before updating.** The library database moves to a new version the first time Dotnote 0.8.0 opens it, and Dotnote 0.7.1 and earlier cannot open it afterwards. Dotnote does not save a copy for you at that step: use Library & backups first.

### Added

- Optional Dotnote account. Sign in through the browser from Preferences → Profile by approving a code. Without an account, Dotnote keeps working on this device as before.
- Cloud Sync, in free beta, keeps notes, notebooks, templates and attachments available on your devices. They are encrypted on the device before upload, and other devices join with a recovery code. Without that code and an active device, the cloud copy cannot be recovered.
- Edits to different parts of a note on two devices are merged. When they overlap, the other version is kept as a note marked “(conflicted copy)”.
- Dotnote AI, in free beta, is an AI provider that uses your account instead of an API key. Text sent to it is processed by the AI service and is not end-to-end encrypted.
- Profile shows your plan, Cloud Sync storage and remaining AI balance.
- The Dotnote Core address can be changed in Profile → Advanced. Changing it signs you out first.
- The core and interface used by the Android beta, which is published separately.

### Fixed

- Task checkboxes in the preview no longer show a bullet next to them.

## [0.7.1] - 2026-12-31

### Fixed

- Concurrent library changes are saved without overwriting each other. Unchanged notes are no longer rewritten.
- Opening and searching notes no longer wait for a slow linked folder to finish syncing.
- Cancelled AI suggestions are discarded even when the response arrives at the same time.
- Linux builds without cgo now report that PDF export is unavailable in that build.

### Changed

- Updated Wails, Pinia, CodeMirror and several Go dependencies.

## [0.7.0] - 2026-12-31

### Added

- Optional Linux terminal commands to list, read, create, append and edit notes, with JSON output and formatted display. They are off by default and grant terminal programs access to all notes.
- `dotnote ls` supports notebook, repeated tag and status filters, a result limit, and selectable output fields.
- `dotnote link` prints or copies a note address, `dotnote info` reads note metadata, and `dotnote help` lists commands and usage.
- `dotnote show` draws simple Mermaid flowcharts as boxes and arrows, with a source fallback for other diagrams.
- `dotnote edit` syncs writes from the external editor without waiting for it to close.
- External `dotnote:` note links and `dotnote open` on Linux and Windows, including heading and line targets. The note menu can copy its address.
- The Agent session template and agent guide provide a structured handoff for closing and resuming work. MCP clients can also request the `close_session` and `resume_session` prompts.
- Linked-folder status now includes its repository branch, or a short detached commit, from the existing poll. Git is never executed and unchanged status emits no event.
- The sidebar shows a linked notebook’s branch, clipped when space is limited.
- Agent-authored notes record their project, branch, commit and client; note search supports `repo:` and `branch:` filters. Dotnote 0.6.5 drops origin metadata if it saves a library containing it.
- Pending agent note proposals survive restarting Dotnote and are cleared when agent access is disabled. While access is off they can be read and rejected, and the review explains how to enable access before accepting.
- Click relative code-file links and code block filenames in the preview to open the source in the editor selected in Preferences. Dotnote asks for a project folder when needed and keeps that choice on this device; cancelling does not save it. Preferences shows the project folder of the open note's notebook and can change or clear it.
- The Dotnote agent guide documents the code block `filename` and `line` format for local code links. A manual test matrix for Cursor, Zed and Neovim is ready in `docs/code-links-manual-test.md`; results are left for the user to record.

### Fixed

- Opening a code link without an editor selected now shows the editor preferences instead of an empty preferences tab.
- The installer removes the launcher it left in `~/.local/share` when `XDG_DATA_HOME` now points elsewhere, only if the file is exactly the one it wrote.
- The Linux launcher now loads in GNOME and other GLib desktops when the home folder contains spaces or other reserved characters.
- `dotnote cat --json` no longer includes agent-origin metadata.
- Windows now resolves VS Code and Cursor to their native executables when PATH contains only the installers' `.cmd` launchers, without running those scripts.

## [0.6.5] - 2026-12-29

### Fixed

- When an agent reads or writes a note, its colored bar in the note list, teal for reading and amber for writing, stays whole for about nine seconds again and then fades out quickly. Since 0.6.2 it lasted under two seconds, and when the agent's update arrived late it showed up half faded or not at all. The nine seconds now count from when the bar appears. With reduced motion the bar appears without its entrance animation.

## [0.6.4] - 2026-12-29

### Added

- “Go to Notebook…”, in the Navigate menu and in Quick Open, shows only the notebooks, with their path, icon and note count. Enter opens the notebook in the note list, Ctrl+Enter opens it as a workspace and Shift+Enter moves the open note there. It works with the sidebar hidden and has a configurable shortcut, empty by default.

### Changed

- The note search box tooltip now shows only “Search notes”, or “Filter notes” inside a notebook, instead of a long list of search examples.

### Fixed

- Moving the open note with its notebook dropdown, for example to Unfiled, no longer opens another note of the same notebook. The note stays open, so changing the notebook again moves that same note instead of the next one in the list.

## [0.6.3] - 2026-12-29

### Changed

- Internal reorganization: large source files are split by responsibility. The app works as in 0.6.2.

## [0.6.2] - 2026-12-28

### Added

- Agent activity and pending proposals move to the note list when the sidebar is hidden. In focus and distraction-free modes, the editor toolbar shows the pending count and new proposals appear in a dismissible notice.
- Review agent proposals from Quick Open or with `Ctrl+Shift+A`. The shortcut is configurable.

### Fixed

- Clicking the open note clears its unread agent-change indicator without switching notes.
- The expanded agent panel leaves room for the note list when the window shrinks.

## [0.6.1] - 2026-12-27

### Changed

- The views without an open note have the same background glow as Templates. It is centered behind the illustration and stays round in narrow windows.

## [0.6.0] - 2026-12-27

### Added

- Bare `http://` and `https://` addresses are links, HTML comments are hidden, and `<mark>`, `<sub>` and `<sup>` work, in the preview and in exports.
- Several cursors, rectangular selection, and commands to select the next or every occurrence of the selected text.
- `Tab` and `Shift+Tab` nest and move up list items, renumbering ordered lists.
- Language suggestions when you start a code block.
- When you paste a web address you can replace it with a link that has the page title, or, for lines of a file on GitHub, insert the code. Dotnote only makes these two requests when you choose the option.
- Workspaces: open a notebook so the sidebar, the list, the search and the counters show only it and its notebooks.
- A revision shows what changed compared with the current note.
- Choose a notebook icon from a searchable set.
- The note list shows how many tasks are done and highlights what you searched for.
- The note header shows how many notes link to the open one, and lists them.
- Agents can list the notes that link to a shared note, read and add attachments, propose or create notebooks inside a shared one and, if you turn on **Share custom templates**, use your templates.
- **Use linked notes as context** lets suggestions send short excerpts of linked notes to your AI provider. It is off by default.

### Changed

- Saved keyboard shortcuts are kept when a release adds commands, instead of being reset.
- The anchor of a heading no longer includes the names of `<mark>`, `<sub>` or `<sup>` tags, or the text of a comment, so a saved link to such a section points to the new anchor.

### Fixed

- On Linux, notes written during the first session of a new profile, or of one brought from the Electron app, could be lost: if another program opened and closed `library.sqlite` meanwhile, such as the `sqlite3` tool or a second Dotnote window that could not find the first, later changes survived only if Dotnote then closed normally. Choosing the open library as a backup to restore or as an attachment is now refused, because it weakened the same protection. Affects 0.1.0 to 0.5.0.
- Saving a backup, an exported note or an attachment over the library that is open is now refused. Choosing `library.sqlite` or one of its `-wal` and `-shm` files as the destination could damage the library or lose recent changes. Affects 0.1.0 to 0.5.0.
- Clicking a web link no longer replaces the Dotnote window with the page; it opens in your browser.
- The preview no longer fails in notes with footnotes defined inside other footnotes.
- The line after a `$$…$$` formula, and text written after its closing `$$`, no longer disappear from the preview and exports.
- Note menus follow the theme chosen in Dotnote instead of the system theme.
- Importing a folder as a new notebook creates it inside the chosen destination, instead of at the top level.
- Editing a custom template no longer removes its instructions for agents, category, status or other template settings.

## [0.5.0] - 2026-12-26

### Changed

- Direct write for agents only works while proposals are allowed, so turning proposals off leaves the bridge read-only. The Direct write preference is kept.
- Reviewing an agent proposal shows its changes line by line, with the exact text, colors and line numbers. Changes far apart are separate regions, instead of one block with everything between them.

### Fixed

- Agents connected over MCP recover when Dotnote answers late, restarts or turns the bridge off and on, without restarting their MCP server. A change without a confirmed result is reported as unknown instead of asking the agent to try again.
- An agent request over 512 KB gets a clear error instead of losing its connection.
- Closing a second Dotnote window that could not open the profile no longer disconnects the agents of the first one.
- Preferences show the saved Direct write choice after a restart, so changing another bridge setting does not lose it.
- If the agent bridge cannot start, the shared notebooks and permissions stay saved for the next launch instead of being erased.
- Agent proposals and connected agents keep their order, oldest first, instead of moving with every agent action.
- Agent activity stays fast with many pending proposals of long notes, because their text is only loaded when you review them.
- Accepting an agent proposal can no longer overwrite a change made at the same moment by a linked folder, the HTTP API or another agent. On a conflict, both the note and the proposal stay.
- Notes that an agent changes with Direct write appear in the agent activity and are marked in the note list. Notes it moved to Trash open the Trash.
- `read_note` describes the template of a note with the same fields as `list_templates`.
- A conflicted copy that an agent moves to another notebook is synchronized again, as when you move it yourself.
- Agent changes are visible in the editor when the theme follows the system. Their colors only existed in the Light and Dark themes.

## [0.4.0] - 2026-12-25

### Added

- Code blocks in the preview and in HTML and PDF exports have colors and line numbers, and can show a file name, a starting line and a title.
- Copy button on code blocks in the preview.
- The editor highlights more than 100 languages instead of five.
- Footnotes in the preview.

### Changed

- GitHub alerts such as `> [!WARNING]` keep their color in the preview instead of showing the marker.

### Fixed

- Searching the preview no longer fails or marks extra letters in text with characters such as `İ`.
- Exporting a note to PDF on Linux no longer closes the app.

## [0.3.0] - 2026-12-25

### Added

- A setting in Preferences → Integrations → Agent bridge to turn off the highlighting of agent changes.

## [0.2.0] - 2026-12-25

### Added

- The editor highlights the lines an agent added in green and shows the removed ones in red for a moment.
- Agent changes outside the view wait to be seen, with a button to jump to them.

## [0.1.0] - 2026-12-25

First release, under the GNU Affero General Public License, version 3.

### Added

- Local-first Markdown notes for Linux and Windows 10 and 11, stored in SQLite on your computer.
- Nested notebooks, tags, statuses, pins, revisions, Trash, templates and links between notes.
- Editor with edit, split and preview views, Vim mode, tables, math, diagrams and suggestions.
- Folder sync, import, export, backups and publishing as a GitHub Gist.
- Agents over MCP with change approval, an optional local HTTP API and optional AI with your own key.
- Prebuilt binaries with `SHA256SUMS`, and one-command install and update with `install.sh` and `install.ps1`.
