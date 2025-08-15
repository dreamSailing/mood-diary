package ui

import (
	"mood-diary/internal/models"
)

// Router 路由器，负责管理界面导航
type Router struct {
	app *App
}

// NewRouter 创建新的路由器
func NewRouter(app *App) *Router {
	return &Router{
		app: app,
	}
}

// ShowLogin 显示登录界面
func (r *Router) ShowLogin() {
	loginView := NewLoginView(r.app)
	r.app.window.SetContent(loginView.Build())
	r.app.SetCurrentView("login")
}

// ShowSetupPassword 显示设置密码界面
func (r *Router) ShowSetupPassword() {
	setupView := NewSetupPasswordView(r.app)
	r.app.window.SetContent(setupView.Build())
	r.app.SetCurrentView("setup")
}

// ShowMain 显示主界面
func (r *Router) ShowMain() {
	if !r.app.IsLoggedIn() {
		r.ShowLogin()
		return
	}
	
	mainView := NewMainView(r.app)
	r.app.window.SetContent(mainView.Build())
	r.app.SetCurrentView("main")
}

// ShowDiaryEdit 显示日记编辑界面
func (r *Router) ShowDiaryEdit(diary *models.DiaryEntry) {
	if !r.app.IsLoggedIn() {
		r.ShowLogin()
		return
	}
	
	editView := NewDiaryEditView(r.app, diary)
	r.app.window.SetContent(editView.Build())
	r.app.SetCurrentView("diary_edit")
}

// ShowDiaryList 显示日记列表界面
func (r *Router) ShowDiaryList() {
	if !r.app.IsLoggedIn() {
		r.ShowLogin()
		return
	}
	
	listView := NewDiaryListView(r.app)
	r.app.window.SetContent(listView.Build())
	r.app.SetCurrentView("diary_list")
}

// ShowDiaryDetail 显示日记详情界面
func (r *Router) ShowDiaryDetail(diary *models.DiaryEntry) {
	if !r.app.IsLoggedIn() {
		r.ShowLogin()
		return
	}
	
	detailView := NewDiaryDetailView(r.app, diary)
	r.app.window.SetContent(detailView.Build())
	r.app.SetCurrentView("diary_detail")
}

// ShowSettings 显示设置界面
func (r *Router) ShowSettings() {
	if !r.app.IsLoggedIn() {
		r.ShowLogin()
		return
	}
	
	settingsView := NewSettingsView(r.app)
	r.app.window.SetContent(settingsView.Build())
	r.app.SetCurrentView("settings")
}

// ShowStatistics 显示统计界面
func (r *Router) ShowStatistics() {
	if !r.app.IsLoggedIn() {
		r.ShowLogin()
		return
	}
	
	statisticsView := NewStatisticsView(r.app)
	r.app.window.SetContent(statisticsView.Build())
	r.app.SetCurrentView("statistics")
}

// ShowImportExport 显示导入导出界面
func (r *Router) ShowImportExport() {
	if !r.app.IsLoggedIn() {
		r.ShowLogin()
		return
	}
	
	importExportView := NewImportExportView(r.app)
	r.app.window.SetContent(importExportView.Build())
	r.app.SetCurrentView("import_export")
}

// ShowChangePassword 显示修改密码界面
func (r *Router) ShowChangePassword() {
	if !r.app.IsLoggedIn() {
		r.ShowLogin()
		return
	}
	
	changePasswordView := NewChangePasswordView(r.app)
	r.app.window.SetContent(changePasswordView.Build())
	r.app.SetCurrentView("change_password")
}

// GoBack 返回上一个界面
func (r *Router) GoBack() {
	currentView := r.app.GetCurrentView()
	
	switch currentView {
	case "diary_edit", "diary_detail":
		r.ShowDiaryList()
	case "diary_list", "settings", "statistics", "import_export":
		r.ShowMain()
	case "change_password":
		r.ShowSettings()
	case "setup":
		// 设置密码界面不允许返回
		return
	case "login":
		// 登录界面不允许返回
		return
	default:
		r.ShowMain()
	}
}

// CanGoBack 检查是否可以返回
func (r *Router) CanGoBack() bool {
	currentView := r.app.GetCurrentView()
	return currentView != "login" && currentView != "setup" && currentView != "main"
}

// GetCurrentViewTitle 获取当前视图的标题
func (r *Router) GetCurrentViewTitle() string {
	currentView := r.app.GetCurrentView()
	
	switch currentView {
	case "login":
		return "用户登录"
	case "setup":
		return "设置密码"
	case "main":
		return "心语日记"
	case "diary_edit":
		return "编辑日记"
	case "diary_list":
		return "日记列表"
	case "diary_detail":
		return "日记详情"
	case "settings":
		return "设置"
	case "statistics":
		return "心情统计"
	case "import_export":
		return "导入导出"
	case "change_password":
		return "修改密码"
	default:
		return "心语日记"
	}
}