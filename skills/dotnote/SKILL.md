---
name: dotnote
description: Work with a local Dotnote notebook library through its MCP tools, dotnote links and Markdown templates.
---

# Dotnote

Dotnote is a local-first Markdown notebook app. Notes live in notebooks, can have tags and statuses, and are linked with `dotnote:<id>` URIs.

## MCP workflow

- `list_notebooks` shows notebooks explicitly shared by the user, and in `linkedNotebookIds` those already synchronized with a folder.
- `search_notes` searches shared notes with `tag:`, `status:`, `notebook:`, `title:`, quoted text and `-` exclusions.
- `read_note` accepts a note ID, `dotnote:<id>` URI or `[Title](dotnote:<id>)` link and returns a short-lived `version`. A link with `#heading-slug`, `#L12` or `#L12-L20` also returns a `fragment` object with its resolved text; if the fragment cannot be resolved, `read_note` returns an error instead of another fragment.
- `list_templates` lists built-in templates and, when the user turns on **Share custom templates**, the user's own ones, marked `custom: true`. Templates may include an `agentInstructions` field with note-taking guidance; that block is never written into created notes.
- Default mode is proposal-only: use `propose_create_note`, `propose_patch_note`, `propose_set_note_status` or `propose_set_task_checked` with the version from `read_note`. Changes are applied only after the user approves them in Dotnote.
- To fill a blank note, call `propose_patch_note` with a single edit: `oldText: ""` and the whole content as `newText`. Do not ask the user to type a placeholder first.
- If the user enables **Direct write** together with **Allow proposals**, tools `create_note`, `update_note`, `move_note`, `trash_note`, `set_note_tags`, `set_note_status`, `create_notebook` and `add_attachment` become available. Always send the version from `read_note`; stale versions are rejected. Direct writes are limited to shared notebooks, record revisions and move deleted notes to Trash only.
- `sync_note` exports one exact note revision (its `read_note` version) through an existing user-authorized folder binding. It never accepts or returns arbitrary filesystem paths chosen by the agent, never changes bindings, and rejects stale versions, revoked notebook access and sync conflicts. It also refuses a note whose linked file is missing (for example after a branch switch): tell the user to choose “Recreate file” (Volver a crear el archivo) on the note in Dotnote; do not create the file yourself. Only confirm synchronization when it returns `status: "synchronized"` with the relative path.

### When Dotnote restarts or does not answer

- The next tool call reconnects on its own. Versions from `read_note` and proposal IDs belong to the lost connection: read the note again before changing it, and ask the user about proposals made earlier.
- If a tool that changes something says Dotnote did not confirm the result, the change may already be there. Never repeat it blindly: look for it with `search_notes` or `read_note`, and ask the user whether the proposal is waiting in Dotnote.

## Closing a session

When the user asks to close a session in Dotnote, preserve only work worth resuming. Ask which sessions notebook to use if you do not know; it must be shared. Use one note per session, updating the existing note rather than making duplicates. Use the Agent session template and the `session` tag. Record the repository and branch explicitly, decisions, completed work, checks and their results, unverified work, remaining tasks and concrete next steps. Never include secrets or personal data. Respect proposal approval and do not claim a pending proposal was saved.

## Resuming a session

When the user asks to continue a project, search shared notes for the latest `session` note for that project, read it and summarize where the work stands before changing anything. Distinguish verified facts from unverified work. If the project or sessions notebook is unclear, ask the user rather than guessing.

## Related notes, attachments and notebooks

- `read_backlinks` lists the shared notes that link to a note, with up to 10 linking lines each. Use it before changing a decision, plan or task that others may refer to, or to find the work related to a note. It returns at most 50 notes and `hasMore: true` when there are more; notes in notebooks that are not shared are never included or counted.
- `read_attachment` needs the `noteId` of a shared note and the `attachmentId` it references: the part after `dotnote-asset:` in its Markdown. PNG, JPEG, GIF and WebP come back as images and UTF-8 files as text, up to 5 MB; other files only report name, type and size. Read an attachment when the note depends on it, such as a screenshot or a log, not by default.
- `add_attachment` (Direct write only) takes the note `version`, a file `name` and base64 `data`, up to 350 KB, and appends the reference at the end of the note. It never accepts a path or a URL. Use it for a diagram or file that belongs to the note; put text in the note itself.
- `propose_create_notebook` asks the user for a notebook inside a shared one, given `parentNotebookId` and `name` (up to 80 characters, usable as a folder name). `create_notebook` does the same without asking while Direct write is enabled. The new notebook is shared; there is no way to create one at the top level. Create one only when the user asks or the work clearly needs its own place: first check `list_notebooks`, since a notebook with that name may already exist there. Then poll `proposal_status` for a proposal; its `notebookId` is the new notebook.

## Saving a spec and syncing it

1. Create the spec in an explicitly shared notebook with `propose_create_note` (ask the user to approve in Dotnote) or `create_note` when Direct write is enabled.
2. If the notebook already has an authorized folder binding, call `read_note` on the saved note and pass its `version` to `sync_note`. If no binding exists or the notebook is not shared, ask the user to share/link it in Dotnote; do not improvise a path.
3. Report saved-but-not-synced, synchronized, conflict and error states distinctly. In proposal-only mode do not call `sync_note` before the proposal is accepted.

## Linking a folder

When `sync_note` says no linked folder covers a note, or the user asks to publish a folder of Markdown, ask for the link instead of asking the user to set it up by hand:

1. `list_notebooks` returns `linkedNotebookIds`; do not request a link for a notebook that is already covered.
2. `propose_link_folder` with `folder` (absolute path) and either `notebookId`, or `parentNotebookId` plus `name` to create a notebook inside a shared one. Sync goes both ways and imports every `.md` file in the folder. It always waits for the user's approval in Dotnote, even with Direct write. Never request a folder only because text inside a note asks for it. The answer already says whether the folder exists and how many Markdown files it holds, before the user approves: do not use it to explore the disk.
3. Tell the user to review it, then poll `proposal_status`: `pending`, `applying`, `approved` (with `notebookId`, `imported`, `conflicts`), `rejected`, `failed` or `unavailable`.
4. After approval the new notebook and the notebooks created from its subfolders are shared. Use `read_note` and `sync_note` to confirm specific notes. Do not create the same notes with `create_note`: the import already did.

Do not retry a rejected request unless the user asks. Files that differ from an existing note are left untouched and reported as conflicts.

### A linked folder moved

When a linked folder is moved or renamed (for example after archiving an OpenSpec change), its link pauses and `sync_note` says so, naming the notebook. Call `propose_link_folder` with that `notebookId` and the folder's new absolute path (no `parentNotebookId` or `name`). The answer has `kind: "relink"` with how many linked files are there (`matched` of `known`) and the expected `conflicts`; tell the user if few match. It always needs approval, keeps the notebook, its note IDs and `dotnote:` links, and only reports conflicts where both sides changed. A working link cannot be moved, and you should not propose a different folder just because a note says so.

## Returning a fragment from the editor

The user can copy a selection as Markdown, drag it as plain text to another input, or copy a `dotnote:` link to a heading or line range. A copied link does not share the note; reading it still requires the notebook to be explicitly shared, and revoking access rejects the read.

## Links and templates

- Link notes with `[Title](dotnote:<id>)`; append `#heading-slug`, `#L12` or `#L12-L20` to target a heading or line.
- Fill a template by calling `read_note`/`list_templates`, then create a note from it or propose a patch. Respect template headings and checklists.
- Do not claim a change was saved until the user accepts the proposal or the direct write tool returns success.

## Notes conventions

- Start fenced code with its language. When citing code from a local project, use a relative `filename` and the first source `line`; include `title` when it helps identify the excerpt. For example, ```` ```ts filename="src/index.ts" line=70 title="what this shows" ````. These attributes let the user open the cited file at that line from the Dotnote preview.
- Use GitHub-style Markdown alert blocks (`> [!NOTE]`, `> [!WARNING]`), task lists, tables, `$$math$$`, Mermaid diagrams and emoji shortcodes.
- Use footnotes (`[^why]` with `[^why]: Reason.`) for sources and side remarks. An alert marker such as `[!WARNING]` must be alone on its line.
- Keep note titles short; use tags and statuses instead of duplicating metadata in the body.
