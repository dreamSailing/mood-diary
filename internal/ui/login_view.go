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

// LoginView 登录界面
type LoginView struct {
	*BaseView
	passwordEntry *widget.Entry
	errorLabel    *widget.Label
	loginButton   *widget.Button
}

// NewLoginView 创建登录界面
func NewLoginView(app *App) *LoginView {
	return &LoginView{
		BaseView: NewBaseView(app, "用户登录"),
	}
}

// Build 构建登录界面
func (v *LoginView) Build() fyne.CanvasObject {
	// 创建渐变背景
	background := v.createGradientBackground()
	
	// 创建应用图标
	appIcon := widget.NewIcon(theme.HomeIcon())
	appIcon.Resize(fyne.NewSize(64, 64))
	
	// 创建主标题
	title := widget.NewLabelWithStyle("心语日记", fyne.TextAlignCenter, fyne.TextStyle{
		Bold: true,
	})
	title.TextStyle.Bold = true
	
	// 创建副标题
	subtitle := widget.NewLabelWithStyle("MoodCanvas - 记录每一份心情", fyne.TextAlignCenter, fyne.TextStyle{
		Italic: true,
	})
	
	// 创建标题容器
	headerContainer := container.NewVBox(
		container.NewHBox(layout.NewSpacer(), appIcon, layout.NewSpacer()),
		container.NewPadded(),
		title,
		subtitle,
	)
	
	// 创建密码输入框
	v.passwordEntry = widget.NewPasswordEntry()
	v.passwordEntry.SetPlaceHolder("🔒 请输入您的密码")
	v.passwordEntry.OnSubmitted = func(text string) {
		v.handleLogin()
	}
	v.passwordEntry.Resize(fyne.NewSize(300, 40))
	
	// 创建错误提示标签
	v.errorLabel = widget.NewLabel("")
	v.errorLabel.Importance = widget.DangerImportance
	v.errorLabel.Hide()
	v.errorLabel.Alignment = fyne.TextAlignCenter
	
	// 创建登录按钮
	v.loginButton = widget.NewButton("🚀 立即登录", v.handleLogin)
	v.loginButton.Importance = widget.HighImportance
	v.loginButton.Resize(fyne.NewSize(300, 45))
	
	// 创建忘记密码链接
	forgotPasswordButton := widget.NewButton("❓ 忘记密码？", func() {
		v.showForgotPasswordDialog()
	})
	forgotPasswordButton.Importance = widget.LowImportance
	
	// 创建分隔线
	separator := widget.NewSeparator()
	
	// 创建表单容器
	formContainer := container.NewVBox(
		v.passwordEntry,
		container.NewPadded(),
		v.errorLabel,
		container.NewPadded(),
		v.loginButton,
		container.NewPadded(),
		separator,
		container.NewPadded(),
		forgotPasswordButton,
	)
	
	// 创建登录卡片
	loginCard := widget.NewCard("", "", formContainer)
	loginCard.Resize(fyne.NewSize(350, 280))
	
	// 创建主内容容器
	mainContent := container.NewVBox(
		container.NewPadded(),
		headerContainer,
		container.NewPadded(),
		container.NewPadded(),
		loginCard,
		container.NewPadded(),
	)
	
	// 创建居中容器
	centeredContent := container.NewHBox(
		layout.NewSpacer(),
		container.NewVBox(
			layout.NewSpacer(),
			mainContent,
			layout.NewSpacer(),
		),
		layout.NewSpacer(),
	)
	
	// 创建底部信息
	footerText := widget.NewLabelWithStyle("💝 用心记录，用爱回忆", fyne.TextAlignCenter, fyne.TextStyle{
		Italic: true,
	})
	footerText.Importance = widget.LowImportance
	
	footer := container.NewVBox(
		layout.NewSpacer(),
		footerText,
		container.NewPadded(),
	)
	
	// 组合所有内容
	return container.NewStack(
		background,
		container.NewBorder(
			nil, footer, nil, nil,
			centeredContent,
		),
	)
}

// createGradientBackground 创建渐变背景
func (v *LoginView) createGradientBackground() *canvas.Rectangle {
	// 获取当前心情主题
	moodTheme := v.app.themeService.GetCurrentMoodTheme()
	
	// 创建渐变背景
	background := canvas.NewRectangle(color.RGBA{240, 248, 255, 255})
	
	// 如果有心情主题，使用主题的渐变色
	if moodTheme != nil {
		// 创建一个更柔和的背景色
		r, g, b, _ := moodTheme.GradientStart.RGBA()
		background.FillColor = color.RGBA{
			uint8(r>>8) + (255-uint8(r>>8))*3/4,
			uint8(g>>8) + (255-uint8(g>>8))*3/4,
			uint8(b>>8) + (255-uint8(b>>8))*3/4,
			255,
		}
	}
	
	return background
}

// handleLogin 处理登录
func (v *LoginView) handleLogin() {
	password := v.passwordEntry.Text
	
	// 验证输入
	if password == "" {
		v.showError("请输入密码")
		return
	}
	
	// 禁用登录按钮，防止重复点击
	v.loginButton.Disable()
	v.hideError()
	
	// 尝试登录
	_, err := v.app.authService.Login(password)
	if err != nil {
		v.showError("密码错误，请重试")
		v.loginButton.Enable()
		v.passwordEntry.SetText("")
		return
	}
	
	// 登录成功，跳转到主界面
	v.app.router.ShowMain()
}

// showError 显示错误信息
func (v *LoginView) showError(message string) {
	v.errorLabel.SetText(message)
	v.errorLabel.Show()
}

// hideError 隐藏错误信息
func (v *LoginView) hideError() {
	v.errorLabel.Hide()
}

// showForgotPasswordDialog 显示忘记密码对话框
func (v *LoginView) showForgotPasswordDialog() {
	message := "忘记密码功能暂未实现。\n\n" +
		"如果您忘记了密码，请联系开发者或\n" +
		"删除应用数据文件重新设置密码。\n\n" +
		"注意：删除数据文件将丢失所有日记数据！"
	
	content := widget.NewLabel(message)
	content.Wrapping = fyne.TextWrapWord
	
	var popup *widget.PopUp
	popup = widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabelWithStyle("忘记密码", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
			container.NewPadded(),
			content,
			container.NewPadded(),
			container.NewHBox(
				layout.NewSpacer(),
				widget.NewButton("确定", func() {
					popup.Hide()
				}),
				layout.NewSpacer(),
			),
		),
		v.app.window.Canvas(),
	)
	
	popup.Resize(fyne.NewSize(400, 300))
	popup.Show()
}

// OnShow 界面显示时的回调
func (v *LoginView) OnShow() {
	// 清空密码输入框
	v.passwordEntry.SetText("")
	v.hideError()
	v.loginButton.Enable()
	
	// 设置焦点到密码输入框
	v.app.window.Canvas().Focus(v.passwordEntry)
}

// Refresh 刷新界面
func (v *LoginView) Refresh() {
	v.OnShow()
}