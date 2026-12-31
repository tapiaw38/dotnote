# Code links

Custom editor commands must name an installed editor directly. Dotnote rejects shells, interpreters and text-interpreting launchers by executable name; `{file}` and `{line}` may appear only in arguments, and `{file}` is required. This name-based restriction is not a sandbox: an executable renamed to evade it or an editor that interprets its own arguments remains the user's responsibility. Arguments are split before placeholders are substituted, so a file name is not parsed as additional arguments.

A project folder must exist and cannot be the home folder or the root of a drive; this is checked before it is saved. Preferences → Editing shows the folder of the open note's notebook. Changing it stores a choice for that notebook only, clearing it falls back to the parent notebook, and a linked folder always takes precedence. Choosing the empty editor option clears the editor and keeps the terminal and custom command.

Dotnote resolves the file again immediately before launching the editor and checks that it is the same regular file within the code folder. A minimal race remains between that check and the editor opening the path; exploiting it requires write access to the repository.

On Windows, the VS Code and Cursor `.cmd` PATH fallback is accepted only for a `bin` launcher with the corresponding native executable and `resources/app/package.json` in its installation directory. These checks establish the expected layout, not the authenticity of its contents.
