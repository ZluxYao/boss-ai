package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

// Configure 集中安装桌面端能力，避免让 main.go 承担窗口交互细节。
func Configure(app *application.App, window *application.WebviewWindow) {
	configureTray(app, window)
}
