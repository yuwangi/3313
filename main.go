package main

import (
	"github.com/yuwangi/mqtt-fyne-client/internal/mqtt"
	"github.com/yuwangi/mqtt-fyne-client/internal/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	myApp := app.New()
	myApp.SetIcon(nil) // 可以后续添加图标
	myApp.Settings().SetTheme(&ui.CustomTheme{})

	myWindow := myApp.NewWindow("MQTT 助手 - 极客版")
	myWindow.Resize(fyne.NewSize(1000, 700))

	// 为了让功能页2能访问到功能页1的状态，我们需要一个共享的状态
	var activeClient *mqtt.Client

	// 功能页1
	// 注意：这里需要稍微重构一下 standard_tab 以支持暴露 client
	// 或者简单地在 main 中管理 client 实例

	// 为了简化演示，我们使用一个闭包来传递 client
	getClient := func() *mqtt.Client {
		return activeClient
	}

	// 我们修改一下 StandardTab 的定义，让它接受一个回调来更新全局 client
	// 但为了保持代码整洁，我们直接在 main 里组合

	// 在 main 中定义的重构版本 (或者直接修改 standard_tab.go)
	// 这里我们为了快速交付，直接使用 main 来编排

	contentArea := container.NewStack()

	standardTab := ui.NewStandardTab(myWindow, func(client *mqtt.Client) {
		activeClient = client
	})
	customTab := ui.NewCustomTab(myWindow, getClient)

	// 初始显示标准客户端
	contentArea.Add(standardTab)

	sidebar := container.NewVBox(
		widget.NewLabelWithStyle("  MQTT 助手", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		widget.NewButtonWithIcon(" 标准连接", theme.SettingsIcon(), func() {
			contentArea.Objects = []fyne.CanvasObject{standardTab}
			contentArea.Refresh()
		}),
		widget.NewButtonWithIcon(" 快捷面板", theme.GridIcon(), func() {
			contentArea.Objects = []fyne.CanvasObject{customTab}
			contentArea.Refresh()
		}),
		layout.NewSpacer(),
		widget.NewLabelWithStyle("  v1.0.0", fyne.TextAlignCenter, fyne.TextStyle{Italic: true}),
	)

	split := container.NewHSplit(
		container.NewPadded(sidebar),
		contentArea,
	)
	split.Offset = 0.2

	myWindow.SetContent(split)
	myWindow.ShowAndRun()
}
