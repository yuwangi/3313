package ui

import (
	"fmt"

	"github.com/yuwangi/mqtt-fyne-client/internal/mqtt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func NewStandardTab(w fyne.Window, onClientUpdate func(*mqtt.Client)) fyne.CanvasObject {
	var client *mqtt.Client
	logBox := NewLogBox()

	// 1. 连接配置
	brokerEntry := widget.NewEntry()
	brokerEntry.SetPlaceHolder("tcp://127.0.0.1:1883")
	brokerEntry.SetText("tcp://127.0.0.1:1883")
	clientIDEntry := widget.NewEntry()
	clientIDEntry.SetText("fyne-mqtt-client")

	connectBtn := widget.NewButtonWithIcon("连接服务器", theme.ConfirmIcon(), nil)
	connectBtn.Importance = widget.HighImportance
	disconnectBtn := widget.NewButtonWithIcon("断开", theme.CancelIcon(), nil)
	disconnectBtn.Importance = widget.DangerImportance
	disconnectBtn.Disable()

	connectBtn.OnTapped = func() {
		if brokerEntry.Text == "" {
			ShowCustomInfo("验证", "Broker 地址不能为空", w)
			return
		}
		client = mqtt.NewClient(brokerEntry.Text, clientIDEntry.Text, func(topic string, payload []byte) {
			logBox.AddLog(fmt.Sprintf("[%s] 收到的消息: %s", topic, string(payload)))
		})
		err := client.Connect()
		if err != nil {
			ShowCustomError(err, w)
			return
		}
		onClientUpdate(client)
		ShowCustomInfo("成功", "已连接到 MQTT Broker", w)
		connectBtn.Disable()
		disconnectBtn.Enable()
	}

	disconnectBtn.OnTapped = func() {
		if client != nil {
			client.Disconnect(250)
			onClientUpdate(nil)
			ShowCustomInfo("提示", "已断开连接", w)
			connectBtn.Enable()
			disconnectBtn.Disable()
		}
	}

	connectionForm := container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("Broker 地址", brokerEntry),
			widget.NewFormItem("客户端 ID", clientIDEntry),
		),
		container.NewHBox(layout.NewSpacer(), connectBtn, disconnectBtn, layout.NewSpacer()),
	)

	// 2. 消息发布
	pubTopicEntry := widget.NewEntry()
	pubTopicEntry.SetPlaceHolder("test/topic")
	pubMessageEntry := widget.NewMultiLineEntry()
	pubMessageEntry.SetPlaceHolder("输入消息内容...")

	pubBtn := widget.NewButtonWithIcon("立即发布", theme.MailSendIcon(), func() {
		if client == nil || !client.IsConnected() {
			ShowCustomInfo("错误", "请先连接 Broker", w)
			return
		}
		if pubTopicEntry.Text == "" {
			ShowCustomInfo("验证", "主题不能为空", w)
			return
		}
		err := client.Publish(pubTopicEntry.Text, pubMessageEntry.Text)
		if err != nil {
			ShowCustomError(err, w)
		} else {
			logBox.AddLog(fmt.Sprintf("已发送到 [%s]: %s", pubTopicEntry.Text, pubMessageEntry.Text))
		}
	})
	pubBtn.Importance = widget.HighImportance

	pubSection := container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("发布主题", pubTopicEntry),
			widget.NewFormItem("数据负载", pubMessageEntry),
		),
		container.NewPadded(pubBtn),
	)

	// 3. 消息订阅
	subTopicEntry := widget.NewEntry()
	subTopicEntry.SetPlaceHolder("test/topic")

	subBtn := widget.NewButtonWithIcon("开始订阅", theme.SearchIcon(), func() {
		if client == nil || !client.IsConnected() {
			ShowCustomInfo("错误", "请先连接 Broker", w)
			return
		}
		if subTopicEntry.Text == "" {
			ShowCustomInfo("验证", "主题不能为空", w)
			return
		}
		err := client.Subscribe(subTopicEntry.Text)
		if err != nil {
			ShowCustomError(err, w)
		} else {
			ShowCustomInfo("成功", "已开始监听主题: "+subTopicEntry.Text, w)
		}
	})

	subSection := container.NewVBox(
		widget.NewForm(
			widget.NewFormItem("订阅筛选", subTopicEntry),
		),
		container.NewPadded(subBtn),
	)

	// 布局 - 左侧控制区
	leftPart := container.NewVBox(
		CustomCard("网络设置", connectionForm),
		CustomCard("消息发布", pubSection),
		CustomCard("主题订阅", subSection),
	)

	// 布局 - 右侧日志区
	rightPart := container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("实时数据流监控", fyne.TextAlignLeading, fyne.TextStyle{Bold: true, Monospace: true}),
		),
		nil, nil, nil,
		logBox.Wrap(),
	)

	split := container.NewHSplit(
		container.NewPadded(container.NewScroll(leftPart)),
		container.NewPadded(rightPart),
	)
	split.Offset = 0.4
	return split
}
