package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/auth"
)

// ChangePasswordView 修改密码页面
type ChangePasswordView struct {
	*BaseView
	currentPasswordEntry  *widget.Entry
	newPasswordEntry      *widget.Entry
	confirmPasswordEntry  *widget.Entry
	passwordStrengthLabel *widget.Label
	passwordStrengthBar   *widget.ProgressBar
	errorLabel            *widget.Label
	changeButton          *widget.Button
	cancelButton          *widget.Button
	passwordManager       *auth.PasswordManager
}

// NewChangePasswordView 创建修改密码页面
func NewChangePasswordView(app *App) *ChangePasswordView {
	v := &ChangePasswordView{
		BaseView:        NewBaseView(app, "修改密码"),
		passwordManager: auth.NewDefaultPasswordManager(),
	}
	
	v.initComponents()
	return v
}

// initComponents 初始化组件
func (v *ChangePasswordView) initComponents() {
	// 当前密码输入框
	v.currentPasswordEntry = widget.NewPasswordEntry()
	v.currentPasswordEntry.SetPlaceHolder("请输入当前密码")
	v.currentPasswordEntry.OnChanged = v.onCurrentPasswordChanged
	
	// 新密码输入框
	v.newPasswordEntry = widget.NewPasswordEntry()
	v.newPasswordEntry.SetPlaceHolder("请输入新密码")
	v.newPasswordEntry.OnChanged = v.onNewPasswordChanged
	
	// 确认密码输入框
	v.confirmPasswordEntry = widget.NewPasswordEntry()
	v.confirmPasswordEntry.SetPlaceHolder("请再次输入新密码")
	v.confirmPasswordEntry.OnChanged = v.onConfirmPasswordChanged
	
	// 密码强度显示
	v.passwordStrengthLabel = widget.NewLabel("")
	v.passwordStrengthLabel.TextStyle = fyne.TextStyle{Italic: true}
	
	v.passwordStrengthBar = widget.NewProgressBar()
	v.passwordStrengthBar.Hide()
	
	// 错误提示标签
	v.errorLabel = widget.NewLabel("")
	v.errorLabel.Hide()
	
	// 按钮
	v.changeButton = widget.NewButton("修改密码", v.handleChangePassword)
	v.changeButton.Importance = widget.HighImportance
	v.changeButton.Disable()
	
	v.cancelButton = widget.NewButton("取消", v.handleCancel)
	v.cancelButton.Importance = widget.LowImportance
}

// Build 构建修改密码页面
func (v *ChangePasswordView) Build() fyne.CanvasObject {
	// 创建表单
	form := container.NewVBox(
		widget.NewLabel("当前密码:"),
		v.currentPasswordEntry,
		container.NewPadded(),
		
		widget.NewLabel("新密码:"),
		v.newPasswordEntry,
		container.NewPadded(),
		
		widget.NewLabel("确认新密码:"),
		v.confirmPasswordEntry,
		container.NewPadded(),
		
		// 密码强度显示
		container.NewVBox(
			v.passwordStrengthLabel,
			v.passwordStrengthBar,
		),
		container.NewPadded(),
		
		// 错误提示
		v.errorLabel,
	)
	
	// 创建按钮区域
	buttonArea := container.NewHBox(
		v.cancelButton,
		layout.NewSpacer(),
		v.changeButton,
	)
	
	// 创建主内容
	mainContent := container.NewVBox(
		widget.NewCard("修改密码", "请输入当前密码和新密码", form),
		container.NewPadded(),
		buttonArea,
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
	
	return container.NewPadded(centeredContent)
}

// onCurrentPasswordChanged 当前密码输入变化处理
func (v *ChangePasswordView) onCurrentPasswordChanged(password string) {
	v.hideError()
	v.updateChangeButtonState()
}

// onNewPasswordChanged 新密码输入变化处理
func (v *ChangePasswordView) onNewPasswordChanged(password string) {
	v.hideError()
	v.updatePasswordStrength(password)
	v.updateChangeButtonState()
}

// onConfirmPasswordChanged 确认密码输入变化处理
func (v *ChangePasswordView) onConfirmPasswordChanged(password string) {
	v.hideError()
	v.updateChangeButtonState()
}

// updatePasswordStrength 更新密码强度显示
func (v *ChangePasswordView) updatePasswordStrength(password string) {
	if password == "" {
		v.passwordStrengthLabel.SetText("")
		v.passwordStrengthBar.Hide()
		return
	}
	
	// 检查密码强度
	strength := v.passwordManager.CheckPasswordStrength(password)
	strengthText := v.passwordManager.GetPasswordStrengthText(strength)
	strengthColor := v.passwordManager.GetPasswordStrengthColor(strength)
	
	// 更新显示
	v.passwordStrengthLabel.SetText(fmt.Sprintf("密码强度: %s", strengthText))
	v.passwordStrengthBar.Show()
	
	// 根据强度设置颜色
	if strength >= auth.PasswordWeak {
		v.passwordStrengthBar.SetValue(float64(strength+1) / 4.0)
	}
	
	// 使用颜色（避免未使用变量错误）
	_ = strengthColor
	
	// 显示密码建议
	if strength < auth.PasswordMedium {
		suggestions := v.passwordManager.GeneratePasswordSuggestions(password)
		if len(suggestions) > 0 {
			v.showError(fmt.Sprintf("密码建议: %s", suggestions[0]))
		}
	}
}

// updateChangeButtonState 更新修改按钮状态
func (v *ChangePasswordView) updateChangeButtonState() {
	currentPassword := v.currentPasswordEntry.Text
	newPassword := v.newPasswordEntry.Text
	confirmPassword := v.confirmPasswordEntry.Text
	
	// 检查所有字段是否已填写
	if currentPassword == "" || newPassword == "" || confirmPassword == "" {
		v.changeButton.Disable()
		return
	}
	
	// 检查新密码和确认密码是否一致
	if newPassword != confirmPassword {
		v.changeButton.Disable()
		return
	}
	
	// 检查新密码强度
	strength := v.passwordManager.CheckPasswordStrength(newPassword)
	if strength < auth.PasswordWeak {
		v.changeButton.Disable()
		return
	}
	
	v.changeButton.Enable()
}

// handleChangePassword 处理修改密码
func (v *ChangePasswordView) handleChangePassword() {
	currentPassword := v.currentPasswordEntry.Text
	newPassword := v.newPasswordEntry.Text
	confirmPassword := v.confirmPasswordEntry.Text
	
	// 验证输入
	if currentPassword == "" {
		v.showError("请输入当前密码")
		return
	}
	
	if newPassword == "" {
		v.showError("请输入新密码")
		return
	}
	
	if confirmPassword == "" {
		v.showError("请确认新密码")
		return
	}
	
	if newPassword != confirmPassword {
		v.showError("新密码和确认密码不一致")
		return
	}
	
	// 检查新密码强度
	strength := v.passwordManager.CheckPasswordStrength(newPassword)
	if strength < auth.PasswordWeak {
		v.showError("新密码强度太弱，请选择更强的密码")
		return
	}
	
	// 检查密码强度
	validationErr := v.passwordManager.ValidatePassword(newPassword)
	if validationErr != nil {
		v.showError("新密码不符合要求: " + validationErr.Error())
		return
	}
	
	// 检查当前密码是否正确
	user := v.app.authService.GetCurrentUser()
	if user == nil {
		v.showError("未找到当前用户")
		return
	}
	
	if !v.app.authService.VerifyPassword(currentPassword, user.PasswordHash) {
		v.showError("当前密码不正确")
		return
	}
	
	// 修改密码
	err := v.app.authService.ChangePassword(currentPassword, newPassword)
	if err != nil {
		v.showError(fmt.Sprintf("修改密码失败: %v", err))
		return
	}
	
	v.app.showInfo("成功", "密码修改成功！")
	
	// 返回上一页
	v.app.router.GoBack()
}

// handleCancel 处理取消
func (v *ChangePasswordView) handleCancel() {
	v.app.router.GoBack()
}

// showError 显示错误信息
func (v *ChangePasswordView) showError(message string) {
	v.errorLabel.SetText(message)
	v.errorLabel.Show()
}

// hideError 隐藏错误信息
func (v *ChangePasswordView) hideError() {
	v.errorLabel.Hide()
}

// OnShow 界面显示时的回调
func (v *ChangePasswordView) OnShow() {
	// 清空所有输入框
	v.currentPasswordEntry.SetText("")
	v.newPasswordEntry.SetText("")
	v.confirmPasswordEntry.SetText("")
	v.passwordStrengthLabel.SetText("")
	v.passwordStrengthBar.Hide()
	v.hideError()
	v.updateChangeButtonState()
	
	// 设置焦点到当前密码输入框
	v.app.window.Canvas().Focus(v.currentPasswordEntry)
}

// OnHide 界面隐藏时的回调
func (v *ChangePasswordView) OnHide() {
	// 清理敏感数据
	v.currentPasswordEntry.SetText("")
	v.newPasswordEntry.SetText("")
	v.confirmPasswordEntry.SetText("")
}

// Refresh 刷新界面
func (v *ChangePasswordView) Refresh() {
	// 重置界面状态
	v.OnShow()
}