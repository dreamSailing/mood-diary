package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/models"
	"mood-diary/internal/theme"
)

// SettingsView 设置页面
type SettingsView struct {
	*BaseView
	settings           *models.UserSettings
	themeSelect        *widget.Select
	backupEnabledCheck *widget.Check
	backupPathEntry    *widget.Entry
	browseButton       *widget.Button
	passwordButton     *widget.Button
	exportButton       *widget.Button
	importButton       *widget.Button
	saveButton         *widget.Button
	resetButton        *widget.Button
	backButton         *widget.Button
	statusLabel        *widget.Label
	moodBackground     *theme.MoodBackground
	mainContent        *fyne.Container
}

// NewSettingsView 创建设置页面
func NewSettingsView(app *App) *SettingsView {
	v := &SettingsView{
		BaseView: NewBaseView(app, "设置"),
	}
	
	v.initComponents()
	v.loadSettings()
	return v
}

// initComponents 初始化组件
func (v *SettingsView) initComponents() {
	// 主题选择
	themeOptions := []string{}
	for _, themeType := range []theme.ThemeType{theme.ThemeLight, theme.ThemeDark, theme.ThemeAuto} {
		themeOptions = append(themeOptions, theme.GetThemeDisplayName(themeType))
	}
	v.themeSelect = widget.NewSelect(themeOptions, v.onThemeChanged)
	v.themeSelect.SetSelected("自动")
	
	// 备份设置
	v.backupEnabledCheck = widget.NewCheck("启用自动备份", v.onBackupEnabledChanged)
	
	v.backupPathEntry = widget.NewEntry()
	v.backupPathEntry.SetPlaceHolder("选择备份路径...")
	v.backupPathEntry.OnChanged = v.onSettingsChanged
	
	v.browseButton = widget.NewButton("浏览", v.handleBrowseBackupPath)
	
	// 密码管理
	v.passwordButton = widget.NewButton("修改密码", v.handleChangePassword)
	v.passwordButton.Importance = widget.MediumImportance
	
	// 数据管理
	v.exportButton = widget.NewButton("导出数据", v.handleExportData)
	v.exportButton.Importance = widget.MediumImportance
	
	v.importButton = widget.NewButton("导入数据", v.handleImportData)
	v.importButton.Importance = widget.MediumImportance
	
	// 操作按钮
	v.saveButton = widget.NewButton("保存设置", v.handleSaveSettings)
	v.saveButton.Importance = widget.HighImportance
	
	v.resetButton = widget.NewButton("重置为默认", v.handleResetSettings)
	v.resetButton.Importance = widget.LowImportance
	
	v.backButton = widget.NewButton("返回", v.handleBack)
	v.backButton.Importance = widget.LowImportance
	
	// 状态标签
	v.statusLabel = widget.NewLabel("")
	v.statusLabel.TextStyle = fyne.TextStyle{Italic: true}
}

// Build 构建设置页面
func (v *SettingsView) Build() fyne.CanvasObject {
	// 创建工具栏
	toolbar := container.NewHBox(
		v.backButton,
		layout.NewSpacer(),
		v.statusLabel,
	)
	
	// 创建主题设置区域
	themeSection := container.NewVBox(
		widget.NewCard("外观设置", "", container.NewVBox(
			container.NewHBox(
				widget.NewLabel("主题:"),
				v.themeSelect,
			),
		)),
	)
	
	// 创建备份设置区域
	backupSection := container.NewVBox(
		widget.NewCard("备份设置", "", container.NewVBox(
			v.backupEnabledCheck,
			container.NewHBox(
				v.backupPathEntry,
				v.browseButton,
			),
		)),
	)
	
	// 创建安全设置区域
	securitySection := container.NewVBox(
		widget.NewCard("安全设置", "", container.NewVBox(
			v.passwordButton,
		)),
	)
	
	// 创建数据管理区域
	dataSection := container.NewVBox(
		widget.NewCard("数据管理", "", container.NewVBox(
			container.NewHBox(
				v.exportButton,
				v.importButton,
			),
		)),
	)
	
	// 创建操作按钮区域
	buttonSection := container.NewHBox(
		v.resetButton,
		layout.NewSpacer(),
		v.saveButton,
	)
	
	// 创建主内容
	v.mainContent = container.NewVBox(
		toolbar,
		container.NewPadded(),
		themeSection,
		container.NewPadded(),
		backupSection,
		container.NewPadded(),
		securitySection,
		container.NewPadded(),
		dataSection,
		container.NewPadded(),
		buttonSection,
	)
	
	// 创建滚动容器
	scrollContainer := container.NewScroll(v.mainContent)
	scrollContainer.SetMinSize(fyne.NewSize(600, 500))
	
	// 创建带心情背景的容器
	v.moodBackground = theme.NewMoodBackground(
		v.app.GetThemeService(),
		container.NewPadded(scrollContainer),
	)
	
	return v.moodBackground
}

// loadSettings 加载设置
func (v *SettingsView) loadSettings() {
	// 获取当前用户
	user := v.app.authService.GetCurrentUser()
	if user == nil {
		v.app.showError("错误", fmt.Errorf("未找到当前用户"))
		return
	}
	
	// 获取用户设置
	settingsDAO := &models.SettingsDAO{}
	settings, err := settingsDAO.GetOrCreateDefault(user.ID)
	if err != nil {
		v.app.showError("错误", fmt.Errorf("加载设置失败: %v", err))
		return
	}
	
	v.settings = settings
	v.updateUI()
}

// updateUI 更新界面显示
func (v *SettingsView) updateUI() {
	if v.settings == nil {
		return
	}
	
	// 更新主题选择
	v.themeSelect.SetSelected(v.settings.ThemePreference)
	
	// 更新备份设置
	v.backupEnabledCheck.SetChecked(v.settings.AutoBackup)
	v.backupPathEntry.SetText(v.settings.BackupPath)
	
	// 更新备份路径输入框状态
	v.updateBackupPathState()
	
	v.statusLabel.SetText("设置已加载")
}

// updateBackupPathState 更新备份路径输入框状态
func (v *SettingsView) updateBackupPathState() {
	enabled := v.backupEnabledCheck.Checked
	v.backupPathEntry.Enable()
	v.browseButton.Enable()
	
	if !enabled {
		v.backupPathEntry.Disable()
		v.browseButton.Disable()
	}
}

// 事件处理函数
func (v *SettingsView) onThemeChanged(theme string) {
	v.onSettingsChanged("")
}

func (v *SettingsView) onBackupEnabledChanged(enabled bool) {
	v.updateBackupPathState()
	v.onSettingsChanged("")
}

func (v *SettingsView) onSettingsChanged(value string) {
	v.statusLabel.SetText("设置已修改，请保存")
}

func (v *SettingsView) handleBrowseBackupPath() {
	// 创建文件夹选择对话框
	folderDialog := dialog.NewFolderOpen(func(folder fyne.ListableURI, err error) {
		if err == nil && folder != nil {
			v.backupPathEntry.SetText(folder.Path())
			v.onSettingsChanged("")
		}
	}, v.app.window)
	
	folderDialog.Show()
}

func (v *SettingsView) handleChangePassword() {
	// 检查是否已有用户
	hasUser, err := v.app.authService.HasUser()
	if err != nil {
		v.app.showError("错误", err)
		return
	}
	
	if hasUser {
		// 已有用户，显示修改密码界面
		v.app.router.ShowChangePassword()
	} else {
		// 没有用户，显示设置密码界面
		v.app.router.ShowSetupPassword()
	}
}

func (v *SettingsView) handleExportData() {
	v.app.router.ShowImportExport()
}

func (v *SettingsView) handleImportData() {
	v.app.router.ShowImportExport()
}

func (v *SettingsView) handleSaveSettings() {
	if v.settings == nil {
		v.app.showError("错误", fmt.Errorf("设置数据无效"))
		return
	}
	
	// 更新设置数据
	v.settings.ThemePreference = v.themeSelect.Selected
	v.settings.AutoBackup = v.backupEnabledCheck.Checked
	v.settings.BackupPath = v.backupPathEntry.Text
	
	// 验证设置
	if v.settings.AutoBackup && v.settings.BackupPath == "" {
		v.app.showError("错误", fmt.Errorf("启用备份时必须设置备份路径"))
		return
	}
	
	// 保存设置
	settingsDAO := &models.SettingsDAO{}
	err := settingsDAO.Update(v.settings)
	if err != nil {
		v.app.showError("错误", fmt.Errorf("保存设置失败: %v", err))
		return
	}
	
	v.app.showInfo("成功", "设置保存成功！")
	v.statusLabel.SetText("设置已保存")
	
	// 应用主题变更
	v.applyThemeChange()
}

func (v *SettingsView) handleResetSettings() {
	// 显示确认对话框
	confirm := dialog.NewConfirm(
		"确认重置",
		"确定要重置所有设置为默认值吗？",
		func(confirmed bool) {
			if confirmed {
				v.performReset()
			}
		},
		v.app.window,
	)
	confirm.Show()
}

func (v *SettingsView) performReset() {
	if v.settings == nil {
		return
	}
	
	// 重置为默认值
	v.settings.ThemePreference = "自动"
	v.settings.AutoBackup = false
	v.settings.BackupPath = ""
	
	// 更新界面
	v.updateUI()
	v.statusLabel.SetText("设置已重置，请保存")
}

func (v *SettingsView) handleBack() {
	// 检查是否有未保存的更改
	if v.hasUnsavedChanges() {
		confirm := dialog.NewConfirm(
			"未保存的更改",
			"您有未保存的设置更改，确定要离开吗？",
			func(confirmed bool) {
				if confirmed {
					v.app.router.GoBack()
				}
			},
			v.app.window,
		)
		confirm.Show()
	} else {
		v.app.router.GoBack()
	}
}

// hasUnsavedChanges 检查是否有未保存的更改
func (v *SettingsView) hasUnsavedChanges() bool {
	if v.settings == nil {
		return false
	}
	
	return v.settings.ThemePreference != v.themeSelect.Selected ||
		v.settings.AutoBackup != v.backupEnabledCheck.Checked ||
		v.settings.BackupPath != v.backupPathEntry.Text
}

// applyThemeChange 应用主题变更
func (v *SettingsView) applyThemeChange() {
	themeService := v.app.GetThemeService()
	
	// 根据显示名称获取主题类型
	var themeType theme.ThemeType
	switch v.themeSelect.Selected {
	case theme.GetThemeDisplayName(theme.ThemeLight):
		themeType = theme.ThemeLight
	case theme.GetThemeDisplayName(theme.ThemeDark):
		themeType = theme.ThemeDark
	case theme.GetThemeDisplayName(theme.ThemeAuto):
		themeType = theme.ThemeAuto
	default:
		themeType = theme.ThemeAuto
	}
	
	// 应用主题
	themeService.SetTheme(themeType)
	fmt.Printf("切换主题: %s\n", v.themeSelect.Selected)
}

// OnShow 界面显示时的回调
func (v *SettingsView) OnShow() {
	v.loadSettings()
	v.updatePasswordButton()
}

// updatePasswordButton 更新密码按钮的文本和功能
func (v *SettingsView) updatePasswordButton() {
	hasUser, err := v.app.authService.HasUser()
	if err != nil {
		// 如果检查失败，默认显示设置密码
		v.passwordButton.SetText("设置密码")
		return
	}
	
	if hasUser {
		v.passwordButton.SetText("修改密码")
	} else {
		v.passwordButton.SetText("设置密码")
	}
}

// OnHide 界面隐藏时的回调
func (v *SettingsView) OnHide() {
	// 清理资源
}

// Refresh 刷新界面
func (v *SettingsView) Refresh() {
	v.loadSettings()
}