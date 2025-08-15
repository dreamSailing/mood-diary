package ui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/models"
	moodtheme "mood-diary/internal/theme"
)

// MainView 主界面视图
type MainView struct {
	*BaseView
	moodSelector    *MoodSelector
	quickNoteEntry  *widget.Entry
	saveButton      *widget.Button
	recentDiaries   *widget.List
	statisticsCard  *fyne.Container
	moodBackground  *moodtheme.MoodBackground
	mainContent     *container.Split
}

// NewMainView 创建主界面
func NewMainView(app *App) *MainView {
	m := &MainView{
		BaseView: NewBaseView(app, "心语日记"),
	}
	m.initComponents()
	return m
}

// initComponents 初始化组件
func (m *MainView) initComponents() {
	// 创建心情选择器
	m.moodSelector = NewMoodSelector(m.app)
	m.moodSelector.OnMoodChanged = func(mood models.MoodType, intensity int) {
		// 当心情改变时更新背景主题
		m.updateMoodBackground(mood, intensity)
		// 更新应用主题
		m.app.GetThemeService().SetMoodTheme(mood)
	}

	// 创建快速记录输入框
	m.quickNoteEntry = widget.NewMultiLineEntry()
	m.quickNoteEntry.SetPlaceHolder("记录此刻的心情和想法...")
	m.quickNoteEntry.OnChanged = func(string) {
		m.updateSaveButtonState()
	}

	// 创建保存按钮
	m.saveButton = widget.NewButton("保存记录", m.handleSaveQuickNote)
	m.saveButton.Importance = widget.HighImportance
	m.updateSaveButtonState()

	// 创建最近日记列表
	m.initRecentDiariesList()

	// 创建统计信息卡片
	m.initStatisticsCard()
}

// Build 构建主界面
func (m *MainView) Build() fyne.CanvasObject {
	// 心情选择区域
	moodSection := container.NewVBox(
		widget.NewLabel("今日心情"),
		m.moodSelector.Build(),
	)

	// 快速记录区域
	quickRecordSection := container.NewVBox(
		widget.NewLabel("快速记录"),
		m.quickNoteEntry,
		container.NewPadded(),
		m.saveButton,
	)

	// 左侧内容
	leftContent := container.NewVBox(
		moodSection,
		container.NewPadded(),
		quickRecordSection,
	)

	// 右侧内容
	rightContent := container.NewVBox(
		m.recentDiaries,
		container.NewPadded(),
		m.statisticsCard,
	)

	// 主内容区域
	m.mainContent = container.NewHSplit(
		leftContent,
		rightContent,
	)
	// HSplit默认比例为0.5，无需设置SetOffset

	// 创建带心情背景的容器
	m.moodBackground = moodtheme.NewMoodBackground(
		m.app.GetThemeService(),
		container.NewPadded(m.mainContent),
	)

	return m.moodBackground
}

// initRecentDiariesList 初始化最近日记列表
func (m *MainView) initRecentDiariesList() {
	m.recentDiaries = widget.NewList(
		func() int {
			// 返回最近日记数量
			return 5 // 暂时返回固定数量
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("日记条目")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)
			label.SetText(fmt.Sprintf("日记 %d", id+1))
		},
	)
	m.recentDiaries.OnSelected = func(id widget.ListItemID) {
		// 处理日记选择
		m.app.showInfo("日记选择", fmt.Sprintf("选择了日记 %d", id+1))
	}
}

// initStatisticsCard 初始化统计信息卡片
func (m *MainView) initStatisticsCard() {
	statLabel := widget.NewLabel("统计信息")
	totalLabel := widget.NewLabel("总日记数: 0")
	weekLabel := widget.NewLabel("本周日记: 0")
	
	m.statisticsCard = container.NewVBox(
		statLabel,
		totalLabel,
		weekLabel,
	)
}

// updateSaveButtonState 更新保存按钮状态
func (m *MainView) updateSaveButtonState() {
	if m.saveButton != nil {
		// 检查是否有内容可以保存
		hasContent := len(m.quickNoteEntry.Text) > 0 || m.moodSelector.GetSelectedMood() != ""
		m.saveButton.Enable()
		if !hasContent {
			m.saveButton.Disable()
		}
	}
}

// handleSaveQuickNote 处理快速记录保存
func (m *MainView) handleSaveQuickNote() {
	content := m.quickNoteEntry.Text
	selectedMood := m.moodSelector.GetSelectedMood()
	
	// 验证输入
	if content == "" && selectedMood == "" {
		m.app.showError("输入错误", fmt.Errorf("请输入日记内容或选择心情"))
		return
	}
	
	// 获取当前用户
	user := m.app.authService.GetCurrentUser()
	if user == nil {
		m.app.showError("登录错误", fmt.Errorf("用户未登录"))
		return
	}
	
	// 创建日记条目
	diaryEntry := &models.DiaryEntry{
		UserID:    user.ID,
		Title:     fmt.Sprintf("快速记录 - %s", time.Now().Format("01-02 15:04")),
		Content:   content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	
	// 保存日记
	diaryDAO := models.NewDiaryDAO()
	err := diaryDAO.Create(diaryEntry)
	if err != nil {
		m.app.showError("保存失败", fmt.Errorf("保存日记失败: %v", err))
		return
	}
	
	// 如果选择了心情，创建心情记录
		if selectedMood != "" {
			moodRecord := &models.MoodRecord{
				DiaryID:       diaryEntry.ID,
				MoodType:      models.MoodType(selectedMood),
				MoodName:      selectedMood,
				MoodIntensity: m.moodSelector.GetIntensity(),
				ColorTheme:    "#FFD700", // 默认颜色
				RecordedAt:    time.Now(),
			}
			
			moodDAO := models.NewMoodDAO()
			err = moodDAO.Create(moodRecord)
			if err != nil {
				m.app.showError("保存失败", fmt.Errorf("保存心情记录失败: %v", err))
				return
			}
		}
	
	// 清空输入
	m.quickNoteEntry.SetText("")
	m.moodSelector.Reset()
	m.updateSaveButtonState()
	
	// 刷新界面
	m.Refresh()
	
	m.app.showInfo("保存成功", "快速记录保存成功！")
	m.refreshRecentDiaries()
	m.refreshStatistics()
}

// updateMoodBackground 更新心情背景
func (m *MainView) updateMoodBackground(mood models.MoodType, intensity int) {
	if m.moodBackground != nil {
		m.moodBackground.SetMood(mood, intensity)
	}
}

// refreshRecentDiaries 刷新最近日记列表
func (m *MainView) refreshRecentDiaries() {
	// TODO: 实现刷新最近日记列表的逻辑
	if m.recentDiaries != nil {
		m.recentDiaries.Refresh()
	}
}

// refreshStatistics 刷新统计信息
func (m *MainView) refreshStatistics() {
	// TODO: 实现刷新统计信息的逻辑
}

// OnShow 界面显示时的回调
func (m *MainView) OnShow() {
	m.Refresh()
}

// Refresh 刷新界面
func (m *MainView) Refresh() {
	// 刷新最近日记列表
	if m.recentDiaries != nil {
		m.recentDiaries.Refresh()
	}
}