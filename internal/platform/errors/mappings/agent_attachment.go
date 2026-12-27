package mappings

var (
	AgentAttachmentNotFoundError          = define("agent:attachment", KindNotFound, "Attachment not found in the permitted note.")
	AgentAttachmentReadSizeInvalidError   = define("agent:attachment-read-size", KindInvalid, "Attachments for agents must be at most 5 MB.")
	AgentAttachmentUploadSizeInvalidError = define("agent:attachment-upload-size", KindInvalid, "Attachments added by agents must be between 1 byte and 350 KB.")
	AgentAttachmentDataInvalidError       = define("agent:attachment-data", KindInvalid, "Provide valid base64 attachment data.")
	AgentAttachmentNameInvalidError       = define("agent:attachment-name", KindInvalid, "Provide a file name, not a path or URL.")
	AgentAttachmentImageInvalidError      = define("agent:attachment-image", KindInvalid, "The image data does not match the file extension.")
	AgentAttachmentInternalError          = define("agent:attachment", KindInternal, "Could not access the attachment.")
)
