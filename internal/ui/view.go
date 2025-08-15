package ui

import (
	"fyne.io/fyne/v2"
)

// View 视图接口，所有视图都需要实现此接口
type View interface {
	// Build 构建视图内容
	Build() fyne.CanvasObject
	
	// Refresh 刷新视图
	Refresh()
	
	// OnShow 视图显示时的回调
	OnShow()
	
	// OnHide 视图隐藏时的回调
	OnHide()
	
	// GetTitle 获取视图标题
	GetTitle() string
}

// BaseView 基础视图结构，提供通用功能
type BaseView struct {
	app   *App
	title string
}

// NewBaseView 创建基础视图
func NewBaseView(app *App, title string) *BaseView {
	return &BaseView{
		app:   app,
		title: title,
	}
}

// GetApp 获取应用实例
func (v *BaseView) GetApp() *App {
	return v.app
}

// GetTitle 获取视图标题
func (v *BaseView) GetTitle() string {
	return v.title
}

// SetTitle 设置视图标题
func (v *BaseView) SetTitle(title string) {
	v.title = title
}

// OnShow 默认的显示回调（空实现）
func (v *BaseView) OnShow() {
	// 子类可以重写此方法
}

// OnHide 默认的隐藏回调（空实现）
func (v *BaseView) OnHide() {
	// 子类可以重写此方法
}

// Refresh 默认的刷新方法（空实现）
func (v *BaseView) Refresh() {
	// 子类可以重写此方法
}