package mappings

var (
	CodeLinkNotebookInvalidError = define("code-link:notebook", KindInvalid, "Choose a valid notebook.")
	CodeLinkFolderReadError      = define("code-link:folder-read", KindInternal, "Could not read code folder preferences.")
	CodeLinkFolderWriteError     = define("code-link:folder-write", KindInternal, "Could not save the code folder.")
	CodeLinkEditorInvalidError   = define("code-link:editor", KindInvalid, "Choose an installed native editor executable and a valid command. Script launchers are not supported.")
	CodeLinkFolderMissingError   = define("code-link:folder-missing", KindNotFound, "Choose a code folder in Preferences before opening code links.")
	CodeLinkFileInvalidError     = define("code-link:file", KindInvalid, "This code link is not a safe relative file path.")
	CodeLinkFileMissingError     = define("code-link:file-missing", KindNotFound, "The code file was not found. It may exist on another branch.")
	CodeLinkOpenError            = define("code-link:open", KindInternal, "Could not open the code file in your editor.")
)
