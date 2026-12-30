# Code links

Custom editor commands must name an installed editor directly. Dotnote rejects shells, interpreters and text-interpreting launchers by executable name; `{file}` and `{line}` may appear only in arguments, and `{file}` is required. This name-based restriction is not a sandbox: an executable renamed to evade it or an editor that interprets its own arguments remains the user's responsibility. Arguments are split before placeholders are substituted, so a file name is not parsed as additional arguments.
