package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// CreateCustomModal 创建一个通用的自定义模态框
func CreateCustomModal(title, message string, w fyne.Window, icon fyne.Resource, showCancel bool, confirmCallback func()) *widget.PopUp {
	var popup *widget.PopUp

	titleLabel := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	messageLabel := widget.NewLabelWithStyle(message, fyne.TextAlignCenter, fyne.TextStyle{})
	messageLabel.Wrapping = fyne.TextWrapWord

	// Icon widget does not have SetMinSize directly, we wrap it in a container
	iconContainer := container.NewCenter(widget.NewIcon(icon))

	confirmBtn := widget.NewButton("确 定", func() {
		if confirmCallback != nil {
			confirmCallback()
		}
		popup.Hide()
	})
	confirmBtn.Importance = widget.HighImportance

	btnContainer := container.NewHBox(layout.NewSpacer(), confirmBtn, layout.NewSpacer())

	if showCancel {
		cancelBtn := widget.NewButton("取 消", func() {
			popup.Hide()
		})
		btnContainer = container.NewHBox(layout.NewSpacer(), cancelBtn, confirmBtn, layout.NewSpacer())
	}

	content := container.NewPadded(container.NewVBox(
		iconContainer,
		titleLabel,
		widget.NewSeparator(),
		messageLabel,
		layout.NewSpacer(),
		btnContainer,
	))

	// 模态框背景
	bg := canvas.NewRectangle(theme.InputBackgroundColor())
	bg.CornerRadius = 12
	bg.StrokeColor = theme.PrimaryColor()
	bg.StrokeWidth = 2

	modalContent := container.NewStack(bg, content)
	modalContent.Resize(fyne.NewSize(300, 200)) // 设定固定大小

	// 包裹在一个更大的容器中居中显示，PopUp 本身不支持 Resize
	centeredContent := container.NewCenter(modalContent)

	popup = widget.NewModalPopUp(centeredContent, w.Canvas())
	return popup
}

// ShowCustomInfo 显示自定义信息对话框
func ShowCustomInfo(title, message string, w fyne.Window) {
	p := CreateCustomModal(title, message, w, theme.InfoIcon(), false, nil)
	p.Show()
}

// ShowCustomError 显示自定义错误对话框
func ShowCustomError(err error, w fyne.Window) {
	p := CreateCustomModal("错误", err.Error(), w, theme.ErrorIcon(), false, nil)
	p.Show()
}

// ShowCustomConfirm 显示自定义确认对话框
func ShowCustomConfirm(title, message string, callback func(bool), w fyne.Window) {
	p := CreateCustomModal(title, message, w, theme.QuestionIcon(), true, func() {
		callback(true)
	})
	p.Show()
}

// CreateValidatedForm 创建一个带校验的表单
func CreateValidatedForm(items []*widget.FormItem, onConfirm func(), w fyne.Window) *widget.Form {
	form := widget.NewForm(items...)
	form.OnSubmit = func() {
		// 校验逻辑
		for _, item := range items {
			if entry, ok := item.Widget.(*widget.Entry); ok {
				if entry.Text == "" {
					ShowCustomInfo("验证错误", item.Text+" 不能为空", w)
					return
				}
			}
		}
		onConfirm()
	}
	form.SubmitText = "提交"
	form.CancelText = "取消"
	return form
}

// CustomCard 包装内容的自定义容器
func CustomCard(title string, content fyne.CanvasObject) fyne.CanvasObject {
	titleLabel := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	// 主体内容带内边距
	paddedContent := container.NewPadded(content)

	// 使用背景色绘制带圆角的背景矩形
	background := canvas.NewRectangle(theme.InputBackgroundColor())
	background.CornerRadius = 10
	background.StrokeColor = color.NRGBA{R: 0, G: 0, B: 0, A: 20}
	background.StrokeWidth = 1

	cardContent := container.NewVBox(
		container.NewPadded(container.NewVBox(
			container.NewHBox(titleLabel, layout.NewSpacer()),
			paddedContent,
		)),
	)

	return container.NewStack(background, cardContent)
}

// LogBox 一个用于显示日志的滚动框（流式布局）
type LogBox struct {
	*container.Scroll
	vbox *fyne.Container
}

func NewLogBox() *LogBox {
	vbox := container.NewVBox()
	scroll := container.NewScroll(vbox)

	// 设置背景
	bg := canvas.NewRectangle(color.NRGBA{R: 15, G: 23, B: 42, A: 255}) // Slate 900
	bg.CornerRadius = 8

	// 设置最小高度保证视觉效果
	scroll.SetMinSize(fyne.NewSize(300, 400))

	return &LogBox{
		Scroll: scroll,
		vbox:   vbox,
	}
}

func (lb *LogBox) AddLog(msg string) {
	label := widget.NewLabelWithStyle(msg, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	label.Wrapping = fyne.TextWrapWord
	// 针对不同类型的日志设置颜色（简单模拟）
	if msg[0] == '[' {
		// 收到消息
		label.Importance = widget.LowImportance
	}

	// 新日志添加在最上面（InsertAt）
	lb.vbox.Objects = append([]fyne.CanvasObject{label}, lb.vbox.Objects...)
	lb.vbox.Refresh()
}

func (lb *LogBox) Wrap() fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{R: 10, G: 15, B: 25, A: 255})
	bg.CornerRadius = 10
	return container.NewStack(bg, container.NewPadded(lb.Scroll))
}
