package mappings

var (
	WebPageAddressInvalidError  = define("webpage:url", KindInvalid, "Enter a valid web address.")
	WebPageAddressBlockedError  = define("webpage:address", KindForbidden, "Dotnote does not connect to local or private network addresses.")
	WebPageUnreachableError     = define("webpage:network", KindInternal, "The page could not be reached.")
	WebPageTitleMissingError    = define("webpage:title", KindNotFound, "The page has no title.")
	WebPageMissingError         = define("webpage:page", KindNotFound, "The page was not found.")
	WebPageFileMissingError     = define("webpage:file", KindNotFound, "Only files in public repositories can be inserted. Check the link.")
	WebPageFileLinkInvalidError = define("webpage:file-link", KindInvalid, "Paste a link to lines of a GitHub file.")
	WebPageLineRangeError       = define("webpage:line-range", KindInvalid, "The line range is longer than 500 lines or goes past the end of the file.")
	WebPageFileTooLargeError    = define("webpage:file-size", KindInvalid, "The file is too large to insert from.")
	WebPageFileNotTextError     = define("webpage:file-type", KindInvalid, "That file is not text.")
)
