# Backend constraints

## Layers

- `platform/appcontext` holds the dependencies of one profile; `platform/bootstrap` builds them.
- Use cases with state that outlives a call (folder sync, agent bridge, AI assistant, automatic backup) wrap an `engine` package. The engine holds the state; each public operation is its own use case.

## File size

- A production Go file has at most 200 lines. `TestProductionGoFilesStayWithin200Lines` fails otherwise; test files, `mocks/` and generated files are exempt. A function over about 100 lines is split into named phases, keeping the order of its operations and the reach of its locks and transactions. Helpers that expect the lock to be held end in `Locked`.
- A file is split into siblings of the same package, each named after one responsibility. `output_types.go` keeps the shared types and `library_api.go` and `library_requests.go` keep the notes; the other parts add a suffix (`output_types_templates.go`, `library_api_notebooks.go`, `library_requests_templates.go`). In operating system pairs the suffix goes before the system (`portal_linux.go`, `hotkeys_windows.go`).
- A file with `//go:generate mockgen -source=` keeps its interface, so the mocks do not move.

## Library writes

- Every read-modify-write goes through `Repository.UpdateLibrary` or `UpdateNoteText`, which serialize writers.
- `UpdateLibrary` reads, changes and saves inside one `BEGIN IMMEDIATE` transaction, because notebooks, templates and activity are replaced whole: a copy read before the lock would erase what another connection wrote. Terminal commands open the library themselves only while no app holds the profile lock, so this is a second line of defence.
- The change function runs with other writers waiting, but not readers: folder sync reads and writes the linked folder inside it, and a slow folder must not stop the app from showing notes. Reads use the second connection and see the last committed library. The commit takes the read lock, because one read runs several queries and must not mix two versions.
- The change function must not write through the repository, or take a lock that is held elsewhere while writing: both deadlock. A write made while holding the read lock takes `writeMu` first, or skips the write when it is busy, as `Counts` does with its repair.
- Stored notes are compared inside that transaction, not with a cache from an earlier write, so only the notes that changed are rewritten.
- Activity is recorded per note and day. The persisted day and note IDs stop a restart from counting an edit twice.
- A note saved from the editor is merged field by field against the text the editor started from. A field changed on both sides leaves the note alone and keeps the edit in a conflicted copy, which never reaches a linked folder until it is moved to another notebook, by the user or by an agent with Direct write.
- Agent origin is stored only in the canonical note JSON. User-created duplicates, imported notes and conflicted copies do not inherit it. Restoring an older revision retains the current origin, and undoing a bulk action restores the origin each note had. Folder synchronization preserves origin when it updates an existing note; a newly imported file has no origin. Backups preserve origin with the canonical note. Markdown, HTML and PDF exports and published Gists omit it.
- Pending note proposals are kept in `agent-proposals.json`. Only disabling agent access or resolving a proposal removes one. Suspending access after a socket failure keeps them in memory and on disk. If the file cannot be read, it is not written either: the next change retries the read and merges both sets. A proposal is accepted only while access is on, proposals are allowed and its notebook is shared; a restart does not extend those permissions.

## The open library file

On Linux the SQLite locks are POSIX locks, which belong to the process and not to a file descriptor. Closing any descriptor of `library.sqlite`, `-wal` or `-shm` drops them all for that inode, even while the connection stays open. Another connection then believes it is alone, and closing it removes the write-ahead log the app is still writing to, so those writes vanish unless the app closes cleanly.

- While a connection is open, only SQLite opens those three files. Never read, copy, hash or sniff them from the app process: use `SnapshotBytes`, or `DatabaseBytes`, which closes the connection first when the raw file is needed.
- A path chosen by the user is checked with `libraryfile.Owns` before it is opened or written. Writing over the database, even by renaming a file onto it, leaves it damaged.
- `bootstrap.Open` copies the profile on first use before the library is opened.
- A process that does not own the profile, or could not make that copy, never opens the library.

`TestWritesSurviveAnExternalConnection` checks this with two real processes. Add an operation that opens user-chosen or profile files to its table.

## Backups

- A snapshot is validated completely before recovery files or the active database are touched.
- If the active database is corrupt, its raw bytes are preserved before restoring.
- Attachments are content addressed, so installing them first cannot replace unrelated data.

## Linked folders

- A linked folder is compared against the last common version of each file. A differing file is only replaced when it still holds what Dotnote last wrote. The existing two-second folder poll reads Git metadata directly through `datasources/gitrepo`; it publishes the branch (or a short detached commit) with folder-sync status only when that status changes. Paused and non-repository links have no branch, and the local folder path is never used as branch display data.
- Without a shared baseline neither side replaces the other. Files that are missing wait: nothing is written and their path is not given to another note.
- A folder can vanish for a moment during a checkout, so a link pauses only after it is missed twice.
- A note stays with the file it is synchronized with, because its title cannot always reproduce that name.
- Hidden files are skipped by the scanner, so the destination is read before writing.
- Stored state is JSON, which cannot hold a split letter. Older releases cut names at exactly 100 bytes; files written that way keep their names.
- Unlisted files are compared, never imported. Two titles can give the same path; a note never takes over another note's file.
- Relinking keeps the common version of each file, follows a moved file only when its content identifies it, and is all or nothing. Its preview runs on a copy of the library.
- Linking on behalf of an agent never replaces a link, refuses the filesystem root, the home folder, hidden, system and Dotnote folders, and is all or nothing. The commit that grants access runs under the sync lock and never inside a library transaction.
- Suggestions for a moved folder search the Git repository that held it, never the home folder or the root, with bounded depth, and require matching content, because sibling projects share file names.

## Linked images

- Images of linked folders are read on every request, never copied, synchronized or cached. No part of the path may be a symbolic link.
- When a note is bound to two files there is no telling which one a relative path refers to, so no image is shown.
- Filesystem errors carry absolute paths and are never passed on.

## Agent bridge

- Folder links are proposals only the user applies, in any write mode, because note text could talk an agent into asking.
- `propose_link_folder` checks the folder before the user approves it, so the agent learns whether it exists, its resolved path and how many Markdown files it holds, or how many match when a link moves. It never gets file names or content. The folders a link refuses are refused here too, and the tool needs proposals allowed.
- A linked notebook exports everything inside it, so linking must not reach notebooks the user did not share.
- `sync_note` never accepts a filesystem path: the read version authorizes exactly the reviewed revision, and access is checked again before writing.
- The bridge never holds its lock while calling the synchronizer, which calls back into it.
- Backlinks are queried outside the bridge lock, restricted to the shared notebooks before anything is counted, and filtered again with the access in force when the answer is built.
- Saving an edited template keeps what the editor never shows: instructions for agents, category, status and metadata.
- The MCP process drops its connection after any failed exchange, because a late answer would be read as the answer to the next request. The next call reconnects and says hello again. A request that was sent is never repeated, since it may have been applied.
- When the socket cannot start, the bridge is suspended in memory only. The saved access stays on disk, and Preferences offers it again.
- Accepting a proposal compares the note, saves it and closes the proposal inside one library update. The webview saves the text being edited first and only shows the result. On a conflict the proposal stays pending, so the user can still read or reject it.
- Agent limits are expressed in UTF-16 code units, matching the JavaScript clients. Section anchors follow the preview renderer.
- A connection sounds only when the same client and project has been away for a while, and clients or proposals arriving together sound once.

## AI assistant

- A new suggestion supersedes the previous one, and a late cancellation must name the request it belongs to.
- Linked notes are context only while the option is on: it turns off with suggestions, when a connection is saved and when the active one is removed. The webview only sends IDs, and only those the open note really links to are read, followed by its backlinks.
- Reading linked notes has its own short deadline, so a slow or failing note never delays or drops the suggestion. Their excerpts take at most 1 KiB of the 4 KiB, travel in their own field and are declared untrusted to the model.
- Imported Electron providers never carry their encrypted keys; they wait for the user to type one.

## Shortcuts

- A saved set missing some commands is completed with their defaults, without resetting the rest. A default already used by another command is left empty; the occurrence commands, Review agent proposals and Go to Notebook may be saved empty from Preferences. Go to Notebook has no default, so it is stored as an empty binding until the user assigns one.
- 0.5.0 opens such a profile and keeps the other shortcuts, but drops the two occurrence commands the next time it saves any preference.

## Web requests

- `integrations/webpage` only runs on an explicit choice in the editor. It allows `http` and `https`, 8 seconds, 5 redirects and 1 MiB, sends no cookies or credentials, and ignores proxy variables, because through a proxy the destination could not be checked.
- The destination is checked in `net.Dialer.Control`, on the already resolved address of every connection, which covers redirects and DNS rebinding. IPv4 rejects private, loopback, link-local, CGNAT, multicast and reserved ranges; IPv6 only allows global unicast outside its transition and documentation ranges.
- Its errors are fixed values. A `net/http` error carries the whole address, and application errors log their cause.
- GitHub files are read from `raw.githubusercontent.com`, so a branch with `/` needs no API call, and never with the publishing token.

## Notes order

Notes the user never arranged come first, newest on top. Reordering only trades places among the moved notes, so hidden notes keep their position.
