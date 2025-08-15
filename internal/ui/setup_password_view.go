package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/auth"
)

// SetupPasswordView 设置密码界面
type SetupPasswordView struct {
	*BaseView
	passwordEntry        *widget.Entry
	confirmPasswordEntry *widget.Entry
	errorLabel           *widget.Label
	strengthLabel        *widget.Label
	strengthProgress     *widget.ProgressBar
	setupButton          *widget.Button
	passwordManager      *auth.PasswordManager
}

// NewSetupPasswordView 创建设置密码界面
func NewSetupPasswordView(app *App) *SetupPasswordView {
	return &SetupPasswordView{
		BaseView:        NewBaseView(app, "设置密码"),
		passwordManager: auth.NewDefaultPasswordManager(),
	}
}

// Build 构建设置密码界面
func (v *SetupPasswordView) Build() fyne.CanvasObject {
	// 创建标题
	title := widget.NewLabelWithStyle("欢迎使用心语日记", fyne.TextAlignCenter, fyne.TextStyle{
		Bold: true,
	})
	
	subtitle := widget.NewLabelWithStyle("请设置您的密码以保护隐私", fyne.TextAlignCenter, fyne.TextStyle{})
	
	// 创建密码输入框
	v.passwordEntry = widget.NewPasswordEntry()
	v.passwordEntry.SetPlaceHolder("请输入密码")
	v.passwordEntry.OnChanged = v.onPasswordChanged
	
	// 创建确认密码输入框
	v.confirmPasswordEntry = widget.NewPasswordEntry()
	v.confirmPasswordEntry.SetPlaceHolder("请再次输入密码")
	v.confirmPasswordEntry.OnChanged = v.onConfirmPasswordChanged
	v.confirmPasswordEntry.OnSubmitted = func(text string) {
		v.handleSetupPassword()
	}
	
	// 创建密码强度显示
	v.strengthLabel = widget.NewLabel("密码强度: 无")
	v.strengthProgress = widget.NewProgressBar()
	v.strengthProgress.Hide()
	
	// 创建错误提示标签
	v.errorLabel = widget.NewLabel("")
	v.errorLabel.Importance = widget.DangerImportance
	v.errorLabel.Hide()
	
	// 创建设置按钮
	v.setupButton = widget.NewButton("设置密码", v.handleSetupPassword)
	v.setupButton.Importance = widget.HighImportance
	v.setupButton.Disable()
	
	// 创建密码要求说明
	requirements := widget.NewLabel(
		"密码要求:\n" +
			"• 长度至少8位\n" +
			"• 包含大小写字母\n" +
			"• 包含数字\n" +
			"• 建议包含特殊字符",
	)
	requirements.TextStyle.Monospace = true
	
	// 创建表单容器
	form := container.NewVBox(
		widget.NewLabel("密码:"),
		v.passwordEntry,
		container.NewPadded(),
		widget.NewLabel("确认密码:"),
		v.confirmPasswordEntry,
		container.NewPadded(),
		v.strengthLabel,
		v.strengthProgress,
		v.errorLabel,
		container.NewPadded(),
		v.setupButton,
		container.NewPadded(),
		requirements,
	)
	
	// 创建主容器
	content := container.NewVBox(
		container.NewPadded(),
		title,
		subtitle,
		container.NewPadded(),
		form,
		container.NewPadded(),
	)
	
	// 使用边框容器居中显示
	return container.NewBorder(
		nil, nil, nil, nil,
		container.NewHBox(
			layout.NewSpacer(),
			container.NewWithoutLayout(
				container.NewVBox(
					layout.NewSpacer(),
					container.NewPadded(
						container.NewWithoutLayout(
							content,
						),
					),
					layout.NewSpacer(),
				),
			),
			layout.NewSpacer(),
		),
	)
}

// onPasswordChanged 密码输入变化时的处理
func (v *SetupPasswordView) onPasswordChanged(password string) {
	v.hideError()
	
	// 检查密码强度
	strength := v.passwordManager.CheckPasswordStrength(password)
	v.strengthLabel.SetText(v.getStrengthText(strength))
	v.strengthLabel.Importance = widget.MediumImportance
	
	v.updateSetupButton()
}

// getStrengthText 获取密码强度文本
func (v *SetupPasswordView) getStrengthText(strength auth.PasswordStrength) string {
	switch strength {
	case auth.PasswordWeak:
		return "密码强度: 弱"
	case auth.PasswordMedium:
		return "密码强度: 中等"
	case auth.PasswordStrong:
		return "密码强度: 强"
	default:
		return "密码强度: 未知"
	}
}

// onConfirmPasswordChanged 确认密码输入变化时的处理
func (v *SetupPasswordView) onConfirmPasswordChanged(confirmPassword string) {
	v.updateSetupButton()
}

// updateSetupButton 更新设置按钮状态
func (v *SetupPasswordView) updateSetupButton() {
	password := v.passwordEntry.Text
	confirmPassword := v.confirmPasswordEntry.Text
	
	// 检查密码是否符合要求
	err := v.passwordManager.ValidatePassword(password)
	canSetup := err == nil && password == confirmPassword && password != ""
	
	v.setupButton.SetText("设置密码")
	v.setupButton.Importance = widget.HighImportance
	if canSetup {
		v.setupButton.Enable()
	} else {
		v.setupButton.Disable()
	}
	v.setupButton.Refresh()
}

// handleSetupPassword 处理设置密码
func (v *SetupPasswordView) handleSetupPassword() {
	password := v.passwordEntry.Text
	confirmPassword := v.confirmPasswordEntry.Text
	
	// 验证输入
	if password == "" {
		v.showError("请输入密码")
		return
	}
	
	if confirmPassword == "" {
		v.showError("请确认密码")
		return
	}
	
	if password != confirmPassword {
		v.showError("两次输入的密码不一致")
		return
	}
	
	// 验证密码强度
	err := v.passwordManager.ValidatePassword(password)
	if err != nil {
		v.showError(err.Error())
		return
	}
	
	// 禁用设置按钮，防止重复点击
	v.setupButton.Disable()
	v.hideError()
	
	// 创建用户
	_, err = v.app.authService.CreateUser(password)
	if err != nil {
		v.showError("创建用户失败: " + err.Error())
		return
	}
	
	// 自动登录
	_, err = v.app.authService.Login(password)
	if err != nil {
		v.showError("自动登录失败: " + err.Error())
		return
	}
	
	// 设置成功，跳转到主界面
	v.app.router.ShowMain()
}

// showError 显示错误信息
func (v *SetupPasswordView) showError(message string) {
	v.errorLabel.SetText(message)
	v.errorLabel.Show()
}

// hideError 隐藏错误信息
func (v *SetupPasswordView) hideError() {
	v.errorLabel.Hide()
}

// OnShow 界面显示时的回调
func (v *SetupPasswordView) OnShow() {
	// 清空输入框
	v.passwordEntry.SetText("")
	v.confirmPasswordEntry.SetText("")
	v.hideError()
	v.strengthLabel.SetText("密码强度: 无")
	v.strengthProgress.Hide()
	v.setupButton.Disable()
	
	// 设置焦点到密码输入框
	v.app.window.Canvas().Focus(v.passwordEntry)
}

// Refresh 刷新界面
func (v *SetupPasswordView) Refresh() {
	v.OnShow()
}