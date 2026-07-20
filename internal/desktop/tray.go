package desktop

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func configureTray(app *application.App, window *application.WebviewWindow) {
	tray := app.SystemTray.New()
	tray.SetIcon(appIcon)
	tray.SetTooltip("Boss AI 岗位工作台")

	showWindow := func() {
		if window.IsMinimised() {
			window.UnMinimise()
		}
		window.Show()
		window.Focus()
	}

	menu := app.Menu.New()
	menu.Add("打开 Boss AI").OnClick(func(_ *application.Context) {
		showWindow()
	})
	menu.Add("隐藏窗口").OnClick(func(_ *application.Context) {
		window.Hide()
	})
	menu.AddSeparator()
	menu.Add("退出").OnClick(func(_ *application.Context) {
		app.Quit()
	})

	// 单击或双击托盘图标都恢复原窗口位置，不把主窗口移动到托盘附近。
	tray.OnClick(showWindow)
	tray.OnDoubleClick(showWindow)
	tray.SetMenu(menu)

	// 点击标题栏关闭按钮时保留后台采集和 AI 任务，真正退出走托盘菜单。
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		window.Hide()
		event.Cancel()
	})
}
