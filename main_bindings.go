//go:build bindings

package main

import (
	"embed"
	"log"

	wailsadapter "dotnote/internal/adapters/wails"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var bindingAssets embed.FS

func main() {
	if err := wails.Run(&options.App{
		Title:       "Dotnote",
		AssetServer: &assetserver.Options{Assets: bindingAssets},
		Bind: []interface{}{
			&wailsadapter.App{},
			&wailsadapter.LibraryAPI{},
			&wailsadapter.SettingsAPI{},
			&wailsadapter.UIStateAPI{},
			&wailsadapter.MarkdownAPI{},
			&wailsadapter.WebPageAPI{},
			&wailsadapter.AttachmentAPI{},
			&wailsadapter.LibraryIOAPI{},
			&wailsadapter.BackupAPI{},
			&wailsadapter.FolderSyncAPI{},
			&wailsadapter.CodeLinksAPI{},
			&wailsadapter.AIAPI{},
			&wailsadapter.AccountAPI{},
			&wailsadapter.CloudSyncAPI{},
			&wailsadapter.DialogAPI{},
			&wailsadapter.AgentAPI{},
			&wailsadapter.ShortcutsAPI{},
			&wailsadapter.ExportAPI{},
			&wailsadapter.PublishAPI{},
			&wailsadapter.HTTPAPI{},
			&wailsadapter.TerminalAPI{},
			&wailsadapter.CaptureAPI{},
		},
	}); err != nil {
		log.Fatal(err)
	}
}
