package mobile

import bootstrap "dotnote/internal/platform/bootstrap/mobile"

var capabilityNames = []string{"App", "LibraryAPI", "SettingsAPI", "UIStateAPI", "MarkdownAPI", "AttachmentAPI", "AIAPI", "AccountAPI", "CloudSyncAPI", "WebPageAPI"}

func targets(session *bootstrap.Session) map[string]any {
	return map[string]any{
		"App":           session.App,
		"LibraryAPI":    session.Library,
		"SettingsAPI":   session.Settings,
		"UIStateAPI":    session.UIState,
		"MarkdownAPI":   session.Markdown,
		"AttachmentAPI": session.Attachments,
		"AIAPI":         session.AI,
		"AccountAPI":    session.Account,
		"CloudSyncAPI":  session.CloudSync,
		"WebPageAPI":    session.WebPage,
	}
}
