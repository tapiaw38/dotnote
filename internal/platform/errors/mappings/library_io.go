package mappings

var (
	ImportFileTypeError         = define("import:file-type", KindInvalid, "Choose an .md or .markdown file.")
	ImportFolderInvalidError    = define("import:folder", KindInvalid, "Choose a regular folder.")
	ImportEntriesLimitError     = define("import:entries", KindInvalid, "The selected folder has too many entries. Import smaller folders separately.")
	ImportDepthLimitError       = define("import:depth", KindInvalid, "The selected folder contains more than 32 levels of nesting.")
	ImportCountLimitError       = define("import:count", KindInvalid, "Import is limited to 2,500 Markdown files at a time.")
	ImportIrregularFileError    = define("import:irregular", KindInvalid, "Only regular files are supported.")
	ImportSizeLimitError        = define("import:size", KindInvalid, "File exceeds the size limit.")
	ImportChangedFileError      = define("import:changed", KindConflict, "The file changed while being read. Try again.")
	ImportEncodingError         = define("import:encoding", KindInvalid, "The file is not valid UTF-8.")
	ImportReadError             = define("import:read", KindInternal, "Could not import that file.")
	ImportNotebookNotFoundError = define("import:notebook", KindNotFound, "Notebook no longer exists.")
	ImportEmptyError            = define("import:empty", KindInvalid, "The Markdown file is empty or unavailable.")
	ImportDuplicateError        = define("import:duplicate", KindInternal, "Duplicate imported ID.")
	ImportSaveError             = define("import:save", KindInternal, "Could not import your Markdown.")
	ExportWriteError            = define("export:write", KindInternal, "Could not export your Markdown.")
)

var (
	ExportLiveLibraryError = define("export:library", KindInvalid, "Choose another file, not the library Dotnote is using.")
	ExportEmptyError       = define("export:notes", KindInvalid, "There are no notes to export.")
	ExportRenderError      = define("export:render", KindInternal, "Could not render the note.")
	ExportHTMLWriteError   = define("export:html", KindInternal, "Could not write the exported file.")
	ExportPDFError         = define("export:pdf", KindInternal, "Could not export the PDF.")
	ExportPDFEngineError   = define("export:pdf-engine", KindInternal, "PDF export needs Microsoft Edge. Install it and try again.")
	ExportPDFBuildError    = define("export:pdf-build", KindInternal, "This build of Dotnote cannot export PDF files.")
)
