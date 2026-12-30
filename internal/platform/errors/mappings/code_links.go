package mappings

var (
	CodeLinkNotebookInvalidError = define("code-link:notebook", KindInvalid, "Choose a valid notebook.")
	CodeLinkFolderReadError      = define("code-link:folder-read", KindInternal, "Could not read code folder preferences.")
	CodeLinkFolderWriteError     = define("code-link:folder-write", KindInternal, "Could not save the code folder.")
)
