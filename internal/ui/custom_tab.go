package ui

import (
	"fmt"

	"github.com/yuwangi/mqtt-fyne-client/internal/mqtt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type ActionButton struct {
	Label   string
	Topic   string
	Message string
}

func NewCustomTab(w fyne.Window, getClient func() *mqtt.Client) fyne.CanvasObject {
	buttonsContainer := container.NewGridWithColumns(3)

	// 预设一些典型的智能家居场景
	actions := []ActionButton{
		{Label: "💡 客厅:全开", Topic: "home/livingroom/scene", Message: "ALL_ON"},
		{Label: "🌑 客厅:全关", Topic: "home/livingroom/scene", Message: "ALL_OFF"},
		{Label: "📺 观影模式", Topic: "home/livingroom/scene", Message: "MOVIE_MODE"},
		{Label: "🌡️ 空调:26度", Topic: "home/livingroom/ac", Message: "TEMP_26"},
		{Label: "🎵 播放音乐", Topic: "home/audio/player", Message: "PLAY"},
		{Label: "🔒 全屋锁死", Topic: "home/security/lock", Message: "LOCK_ALL"},
	}

	refreshButtons := func() {
		buttonsContainer.Objects = nil
		for _, action := range actions {
			a := action // 防止闭包问题
			btn := widget.NewButton(a.Label, func() {
				client := getClient()
				if client == nil || !client.IsConnected() {
					ShowCustomInfo("错误", "请先在功能页1连接 Broker", w)
					return
				}
				err := client.Publish(a.Topic, a.Message)
				if err != nil {
					ShowCustomError(err, w)
				} else {
					ShowCustomInfo("成功", fmt.Sprintf("动作已触发: %s", a.Label), w)
				}
			})
			btn.Importance = widget.LowImportance
			buttonsContainer.Add(btn)
		}
		buttonsContainer.Refresh()
	}

	refreshButtons()

	// 添加新按钮的表单
	labelEntry := widget.NewEntry()
	labelEntry.SetPlaceHolder("如: 开启大门")
	topicEntry := widget.NewEntry()
	topicEntry.SetPlaceHolder("如: home/gate/control")
	messageEntry := widget.NewEntry()
	messageEntry.SetPlaceHolder("如: OPEN")

	addButton := widget.NewButtonWithIcon("保存并生成磁贴", theme.ContentAddIcon(), func() {
		if labelEntry.Text == "" || topicEntry.Text == "" || messageEntry.Text == "" {
			ShowCustomInfo("验证", "所有字段都必须填写", w)
			return
		}
		actions = append(actions, ActionButton{
			Label:   labelEntry.Text,
			Topic:   topicEntry.Text,
			Message: messageEntry.Text,
		})
		refreshButtons()
		labelEntry.SetText("")
		topicEntry.SetText("")
		messageEntry.SetText("")
		ShowCustomInfo("成功", "新功能磁贴已添加到面板", w)
	})
	addButton.Importance = widget.HighImportance

	form := container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("功能名称", labelEntry),
			widget.NewFormItem("指定主题", topicEntry),
			widget.NewFormItem("发送报文", messageEntry),
		),
		container.NewPadded(addButton),
	)

	content := container.NewVBox(
		CustomCard("智能场景磁贴 (点击即触发)", buttonsContainer),
		CustomCard("自定义动作配置", form),
	)

	return container.NewScroll(container.NewPadded(content))
}
