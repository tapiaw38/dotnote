# Platforms

Linux and Windows are built from the same commit. Anything that differs lives in a `*_linux.go` / `*_windows.go` pair with the same signatures, inside the package that already owns the responsibility. `internal/domain` and `internal/usecases` stay free of operating system code: when they need it, they ask a port.

`make check-windows` vets the Windows build from Linux. It does not replace running the tests on Windows.

## Files

- Windows refuses `fsync` on a directory, so only Linux syncs the parent after an atomic rename.
- Windows has no `O_NOFOLLOW`. `fsutil.OpenNoFollow` checks the path before opening and compares it with the opened file.
- An open SQLite database cannot be renamed or removed on Windows. Close the library before replacing it (`bootstrap.Context.Close`).
- The `-shm` file of an open database holds byte-range locks on Windows, so the first-use snapshot leaves it out.

## Folder sync

- Relative paths are stored and compared with `/` and handled with the `path` package.
- Windows ignores case in file names. `Files.PathKey` makes two spellings of a path the same file, so a case-only rename does not duplicate a note.
- Device names such as `CON` or `NUL` get a `_` prefix on Windows.
- Junctions are reported as irregular files, so they are refused like symlinks.
- The protected system folders are listed per operating system.

## Sockets

The MCP bridge and quick capture use Unix sockets on both systems (Windows 10 1803 or later). Wine does not implement `AF_UNIX`, so their tests only mean something on Windows.

A socket path must stay under 104 characters. `unixsocket.ProfilePath` keeps both sockets inside the profile when they fit and otherwise uses `<temp>/dotnote-<hash of the profile>/`, a private directory that must belong to the user. Every process has to resolve the path through that function, or it will not find the running app.

Tests create symlinks through `fsutiltest.Symlink`. It skips the test only when Windows denies the privilege, and fails instead of skipping when `CI` is set.

The temporary folder of a Windows runner is a short 8.3 path (`C:\Users\RUNNER~1`), and resolved paths come back in their long form. A test that compares paths builds the expected one with `fsutiltest.Canonical`.

## Desktop

- PDF export runs Microsoft Edge headless on Windows and WebKitGTK on Linux.
- On Linux the PDF is printed on the GTK thread: `pdf_linux.go` queues the work with `g_idle_add` and waits. GTK calls from the goroutine of the binding crash the app. Without a running GTK loop, as in tests, the caller runs the loop itself.
- System-wide shortcuts use `RegisterHotKey` on Windows and the XDG portal on Linux. The Windows defaults are `<Ctrl><Alt>d` and `<Ctrl><Alt>n`, because Windows reserves most combinations with its own key.
- The Windows build has no console. `dotnote --version` attaches to the terminal that launched it; PowerShell does not wait for it unless the output is piped or assigned.

## Linux launcher

`install.sh` writes the launcher under `XDG_DATA_HOME`, or `~/.local/share` when it is unset. Releases up to 0.6.5 always used `~/.local/share`. When both differ, the installer removes the old launcher only if the whole file is identical to one it writes for this installation. An edited launcher is kept and reported, one that belongs to another program is left alone, and icons are never removed because the file does not say who owns them. A launcher under a previous `XDG_DATA_HOME` cannot be found and has to be removed by hand.

`Exec` holds the plain path, or a double-quoted one when it contains a character that the Desktop Entry specification reserves, such as a space. A backslash before a space is not a valid escape there, and GLib refuses to load that launcher. The generic fallback of `xdg-open`, used when it does not recognize the desktop, does not understand quotes, so in that case `dotnote:` addresses do not open from a home folder with reserved characters. Version 1.1.3, the one in Ubuntu 22.04, also fails when `XDG_DATA_HOME` contains spaces. For this reason the installer tests read `Exec` as the specification says instead of calling `xdg-open`.

## External-link manual verification

No real terminal, editor or Wayland focus checks were performed for this change. The launcher was exercised only with temporary data directories and a fake executable. The terminal's linked short IDs are not implemented yet.

| Environment | Status | Manual steps |
| --- | --- | --- |
| Ghostty | Not verified | Once linked IDs are implemented, run `dotnote ls` with a temporary profile and click an ID; confirm the intended note opens. |
| Zed | Not verified | Place a `dotnote:<id>` address for a temporary profile in a document, open it and confirm the target. |
| Cursor | Not verified | Place a `dotnote:<id>` address for a temporary profile in a document, open it and confirm the target. |
| VS Code | Not verified | Place a `dotnote:<id>` address for a temporary profile in a document, open it and confirm the target. |
| Wayland focus | Not verified | With an isolated profile and another window focused, open a note address and observe whether the compositor brings Dotnote forward. Do not force activation. |
