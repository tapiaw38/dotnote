package mappings

var (
	LibraryProfileUnavailableError  = define("library:profile", KindInternal, "The library is unavailable. Restart Dotnote and try again.")
	LibraryEmptyInvalidError        = define("library:empty", KindInvalid, "There is no library to save.")
	LibraryNoteIDInvalidError       = define("library:note-id", KindInvalid, "A note is missing its ID.")
	LibraryNoteRevisionInvalidError = define("library:note-revisions", KindInvalid, "A note has more revisions than Dotnote keeps.")
	LibraryNoteNotebookInvalidError = define("library:note-notebook", KindInvalid, "A note belongs to a notebook that no longer exists.")
	LibraryNoteTagsInvalidError     = define("library:note-tags", KindInvalid, "A note has an invalid tag.")
)
