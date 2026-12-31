package mappings

var (
	CodeLinkNotebookInvalidError = define("code-link:notebook", KindInvalid, "Choose a valid notebook.")
	CodeLinkFolderReadError      = define("code-link:folder-read", KindInternal, "Could not read code folder preferences.")
	CodeLinkFolderWriteError     = define("code-link:folder-write", KindInternal, "Could not save the code folder.")
	CodeLinkEditorInvalidError   = define("code-link:editor", KindInvalid, "Choose an installed native editor. Custom commands cannot use shells, interpreters or text launchers; put {file} and {line} in arguments, not the program, and include {file}.")
	CodeLinkFolderInvalidError   = define("code-link:folder", KindInvalid, "Choose an existing project folder. Your home folder and the root of a drive cannot be used.")
	CodeLinkFolderMissingError   = define("code-link:folder-missing", KindNotFound, "Choose a code folder in Preferences before opening code links.")
	CodeLinkFileInvalidError     = define("code-link:file", KindInvalid, "This code link is not a safe relative file path.")
	CodeLinkFileMissingError     = define("code-link:file-missing", KindNotFound, "The code file was not found. It may exist on another branch, or the project folder in Preferences may be wrong.")
	CodeLinkOpenError            = define("code-link:open", KindInternal, "Could not open the code file in your editor.")
)
