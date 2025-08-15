package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/auth"
	"mood-diary/internal/database"
	"mood-diary/internal/models"
	"mood-diary/internal/services"
	"mood-diary/internal/theme"
)

// App 应用程序结构
type App struct {
	fyneApp       fyne.App
	window        fyne.Window
	userDAO       *models.UserDAO
	diaryDAO      *models.DiaryDAO
	moodDAO       *models.MoodDAO
	authService   *auth.AuthService
	exportService *services.ExportService
	themeService  *theme.ThemeService
	currentUser   *models.User
	router        *Router
	currentView   string
}

func NewApp() *App {
	fyneApp := app.New()
	// fyneApp.SetIcon(resourceIconPng) // 暂时注释掉，需要定义资源

	// 创建窗口
	window := fyneApp.NewWindow("心语日记 - MoodCanvas")
	window.Resize(fyne.NewSize(1000, 700))
	window.CenterOnScreen()

	// 初始化数据库
	err := database.InitDatabase("data/mood_diary.db")
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	// 初始化数据访问层
	userDAO := models.NewUserDAO()
	diaryDAO := models.NewDiaryDAO()
	moodDAO := models.NewMoodDAO()

	// 初始化服务层
	authService := auth.NewAuthService()
	exportService := services.NewExportService(diaryDAO, moodDAO)
	themeService := theme.NewThemeService(fyneApp)

	app := &App{
		fyneApp:       fyneApp,
		window:        window,
		userDAO:       userDAO,
		diaryDAO:      diaryDAO,
		moodDAO:       moodDAO,
		authService:   authService,
		exportService: exportService,
		themeService:  themeService,
	}

	// 初始化路由器
	app.router = NewRouter(app)

	return app
}

// Run 运行应用程序
func (a *App) Run() {
	// 加载用户主题设置
	a.loadUserThemeSettings()
	
	// 设置窗口关闭回调
	a.window.SetCloseIntercept(func() {
		a.onAppClose()
	})
	
	// 显示初始界面
	a.showInitialView()
	
	// 运行应用
	a.window.ShowAndRun()
}

// showInitialView 显示初始界面
func (a *App) showInitialView() {
	// 检查是否已有用户
	hasUser, err := a.authService.HasUser()
	if err != nil {
		a.showError("检查用户状态失败", err)
		return
	}
	
	if hasUser {
		// 已有用户，显示登录界面
		a.router.ShowLogin()
	} else {
		// 没有用户，直接进入主界面（首次使用）
		a.router.ShowMain()
	}
}

// onAppClose 应用关闭时的处理
func (a *App) onAppClose() {
	// 登出用户
	a.authService.Logout()
	
	// 关闭数据库连接
	database.CloseDatabase()
	
	// 退出应用
	a.fyneApp.Quit()
}

// GetWindow 获取主窗口
func (a *App) GetWindow() fyne.Window {
	return a.window
}

// GetAuthService 获取认证服务
func (a *App) GetAuthService() *auth.AuthService {
	return a.authService
}

// GetRouter 获取路由器
func (a *App) GetRouter() *Router {
	return a.router
}

// GetThemeService 获取主题服务
func (a *App) GetThemeService() *theme.ThemeService {
	return a.themeService
}

// GetExportService 获取导出服务
func (a *App) GetExportService() *services.ExportService {
	return a.exportService
}

// SetCurrentView 设置当前视图
func (a *App) SetCurrentView(view string) {
	a.currentView = view
}

// GetCurrentView 获取当前视图
func (a *App) GetCurrentView() string {
	return a.currentView
}

// showError 显示错误对话框
func (a *App) showError(title string, err error) {
	content := widget.NewLabel(err.Error())
	content.Wrapping = fyne.TextWrapWord
	
	dialog := widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel(title),
			content,
			widget.NewButton("确定", func() {
				// 关闭对话框的逻辑将在具体实现中添加
			}),
		),
		a.window.Canvas(),
	)
	
	dialog.Show()
}

// showInfo 显示信息对话框
func (a *App) showInfo(title, message string) {
	content := widget.NewLabel(message)
	content.Wrapping = fyne.TextWrapWord
	
	dialog := widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel(title),
			content,
			widget.NewButton("确定", func() {
				// 关闭对话框的逻辑将在具体实现中添加
			}),
		),
		a.window.Canvas(),
	)
	
	dialog.Show()
}

// showConfirm 显示确认对话框
func (a *App) showConfirm(title, message string, onConfirm func()) {
	content := widget.NewLabel(message)
	content.Wrapping = fyne.TextWrapWord
	
	dialog := widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel(title),
			content,
			container.NewHBox(
				widget.NewButton("确定", func() {
					// 关闭对话框并执行确认回调
					if onConfirm != nil {
						onConfirm()
					}
				}),
				widget.NewButton("取消", func() {
					// 关闭对话框的逻辑将在具体实现中添加
				}),
			),
		),
		a.window.Canvas(),
	)
	
	dialog.Show()
}

// loadUserThemeSettings 加载用户主题设置
func (a *App) loadUserThemeSettings() {
	// 检查用户是否已登录
	if !a.authService.IsLoggedIn() {
		return
	}
	
	// 获取用户设置
	user := a.authService.GetCurrentUser()
	if user == nil {
		return
	}
	
	settings, err := a.authService.GetUserSettings()
	if err != nil {
		log.Printf("加载用户主题设置失败: %v", err)
		return
	}
	
	// 应用主题设置
	if settings.ThemePreference != "" {
		// 根据字符串设置主题类型
		var themeType theme.ThemeType
		switch settings.ThemePreference {
		case "light":
			themeType = theme.ThemeLight
		case "dark":
			themeType = theme.ThemeDark
		case "auto":
			themeType = theme.ThemeAuto
		default:
			themeType = theme.ThemeAuto
		}
		a.themeService.SetTheme(themeType)
	}
}

// RefreshCurrentView 刷新当前视图
func (a *App) RefreshCurrentView() {
	switch a.currentView {
	case "main":
		a.router.ShowMain()
	case "diary_list":
		a.router.ShowDiaryList()
	case "diary_edit":
		a.router.ShowDiaryEdit(nil)
	case "settings":
		a.router.ShowSettings()
	case "statistics":
		a.router.ShowStatistics()
	default:
		// 默认显示主界面
		a.router.ShowMain()
	}
}

// GetCurrentUser 获取当前登录用户
func (a *App) GetCurrentUser() *models.User {
	return a.authService.GetCurrentUser()
}

// IsLoggedIn 检查是否已登录
func (a *App) IsLoggedIn() bool {
	return a.authService.IsLoggedIn()
}

// Logout 用户登出
func (a *App) Logout() {
	a.authService.Logout()
	a.router.ShowLogin()
}