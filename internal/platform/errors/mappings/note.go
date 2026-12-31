package mappings

var (
	NoteGetNotFoundError       = define("note:get", KindNotFound, "Note not found.")
	NoteGetQueryError          = define("note:get", KindInternal, "Could not load the note.")
	NoteCreateConflictError    = define("note:create", KindConflict, "A note with this ID already exists.")
	NoteUpdateConflictError    = define("note:update", KindConflict, "This note changed elsewhere. Reload it before saving.")
	NoteUpdateSaveError        = define("note:update", KindInternal, "Could not save the note.")
	NoteSizeInvalidError       = define("note:size", KindInvalid, "This note exceeds the 4 MiB size limit.")
	NoteTitleInvalidError      = define("note:title", KindInvalid, "Enter a note title.")
	NoteStatusInvalidError     = define("note:status", KindInvalid, "Choose a valid status.")
	NoteTagInvalidError        = define("note:tag", KindInvalid, "Enter a tag.")
	NoteSelectionInvalidError  = define("note:selection", KindInvalid, "Select between 1 and 1000 notes.")
	NoteBulkActionInvalidError = define("note:bulk-action", KindInvalid, "Unknown bulk action.")
	NoteRestoreInvalidError    = define("note:restore", KindInvalid, "There is nothing to restore.")
	NoteOrderInvalidError      = define("note:order", KindInvalid, "A note appears twice in the new order.")
	NoteSearchQueryError       = define("note:search", KindInternal, "Could not search your notes.")
	RevisionGetNotFoundError   = define("revision:get", KindNotFound, "Revision not found.")
)
