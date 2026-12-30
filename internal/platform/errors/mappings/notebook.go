package mappings

var (
	NotebookResolveNotFoundError     = define("notebook:resolve", KindNotFound, "Notebook not found or ambiguous.")
	NotebookGetNotFoundError         = define("notebook:get", KindNotFound, "Notebook not found.")
	NotebookParentNotFoundError      = define("notebook:parent", KindNotFound, "Parent notebook not found.")
	NotebookTargetNotFoundError      = define("notebook:target", KindNotFound, "Target notebook not found.")
	NotebookCreateConflictError      = define("notebook:create", KindConflict, "A notebook with this ID already exists.")
	NotebookMoveInvalidError         = define("notebook:move", KindInvalid, "A notebook cannot be moved into itself.")
	NotebookTemplateGetNotFoundError = define("notebook-template:get", KindNotFound, "Notebook template not found.")
	TemplateGetNotFoundError         = define("template:get", KindNotFound, "Template not found.")
	LibraryLoadQueryError            = define("library:load", KindInternal, "Could not load your library.")
	LibrarySaveError                 = define("library:save", KindInternal, "Could not save your library.")
	LibraryDataInvalidError          = define("library:data", KindInvalid, "The library data is not valid.")
)
