package mappings

var (
	AttachmentSizeInvalidError = define("attachment:size", KindInvalid, "Attachments must be between 1 byte and 10 MB.")
	AttachmentAddError         = define("attachment:add", KindInternal, "Could not save the attachment.")
	AttachmentFileInvalidError = define("attachment:file", KindInvalid, "Choose a nonempty regular file of at most 10 MB.")
	AttachmentFileReadError    = define("attachment:read", KindInternal, "Could not read that file.")
	AttachmentLinkInvalidError = define("attachment:link", KindInvalid, "Invalid attachment link.")
	AttachmentGetNotFoundError = define("attachment:get", KindNotFound, "This attachment is not in your local library.")
	AttachmentGetQueryError    = define("attachment:get", KindInternal, "Could not read the attachment.")
	AttachmentSaveError        = define("attachment:save", KindInternal, "Could not save the attachment file.")
)
