package ui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/models"
	"mood-diary/internal/theme"
)

// StatisticsView 统计页面
type StatisticsView struct {
	*BaseView
	statsContainer   *fyne.Container
	totalLabel       *widget.Label
	moodStatsCards   []*widget.Card
	dateRangeSelect  *widget.Select
	refreshButton    *widget.Button
	backButton       *widget.Button
	moodBackground   *theme.MoodBackground
	mainContent      *fyne.Container
	currentStats     []*models.MoodStatistics
}

// NewStatisticsView 创建统计页面
func NewStatisticsView(app *App) *StatisticsView {
	v := &StatisticsView{
		BaseView: NewBaseView(app, "心情统计"),
	}
	
	v.initComponents()
	v.loadStatistics()
	return v
}

// initComponents 初始化组件
func (v *StatisticsView) initComponents() {
	// 总数标签
	v.totalLabel = widget.NewLabel("总计: 0 条日记")
	v.totalLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	// 日期范围选择
	dateRangeOptions := []string{
		"最近7天",
		"最近30天",
		"最近90天",
		"全部时间",
	}
	v.dateRangeSelect = widget.NewSelect(dateRangeOptions, v.onDateRangeChanged)
	v.dateRangeSelect.SetSelected("最近30天")
	
	// 刷新按钮
	v.refreshButton = widget.NewButton("刷新", v.handleRefresh)
	v.refreshButton.Importance = widget.MediumImportance
	
	// 返回按钮
	v.backButton = widget.NewButton("返回", v.handleBack)
	v.backButton.Importance = widget.LowImportance
	
	// 统计卡片容器
	v.statsContainer = container.NewVBox()
}

// Build 构建统计页面
func (v *StatisticsView) Build() fyne.CanvasObject {
	// 创建工具栏
	toolbar := container.NewHBox(
		v.backButton,
		layout.NewSpacer(),
		widget.NewLabel("统计范围:"),
		v.dateRangeSelect,
		v.refreshButton,
	)
	
	// 创建标题区域
	titleSection := container.NewVBox(
		widget.NewCard("心情统计概览", "", container.NewVBox(
			v.totalLabel,
		)),
	)
	
	// 创建主内容
	v.mainContent = container.NewVBox(
		toolbar,
		container.NewPadded(),
		titleSection,
		container.NewPadded(),
		v.statsContainer,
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

// loadStatistics 加载统计数据
func (v *StatisticsView) loadStatistics() {
	// 获取当前用户
	user := v.app.authService.GetCurrentUser()
	if user == nil {
		v.app.showError("未找到当前用户", nil)
		return
	}
	
	// 获取日期范围
	startDate, endDate := v.getDateRange()
	
	// 获取统计数据
	diaryDAO := models.NewDiaryDAO()
	stats, err := diaryDAO.GetMoodStatistics(user.ID, startDate, endDate)
	if err != nil {
		v.app.showError("获取统计数据失败", fmt.Errorf("%v", err))
		return
	}
	
	v.currentStats = stats
	v.updateStatisticsDisplay()
}

// updateStatisticsDisplay 更新统计显示
func (v *StatisticsView) updateStatisticsDisplay() {
	// 清空现有内容
	v.statsContainer.RemoveAll()
	v.moodStatsCards = nil
	
	if len(v.currentStats) == 0 {
		// 没有数据时显示提示
		emptyCard := widget.NewCard("暂无数据", "", 
			widget.NewLabel("在选定的时间范围内没有找到日记记录"))
		v.statsContainer.Add(emptyCard)
		v.totalLabel.SetText("总计: 0 条日记")
		return
	}
	
	// 计算总数
	totalCount := 0
	for _, stat := range v.currentStats {
		totalCount += stat.Count
	}
	v.totalLabel.SetText(fmt.Sprintf("总计: %d 条日记", totalCount))
	
	// 创建统计卡片
	for _, stat := range v.currentStats {
		card := v.createMoodStatCard(stat)
		v.moodStatsCards = append(v.moodStatsCards, card)
		v.statsContainer.Add(card)
	}
	
	v.statsContainer.Refresh()
}

// createMoodStatCard 创建心情统计卡片
func (v *StatisticsView) createMoodStatCard(stat *models.MoodStatistics) *widget.Card {
	// 获取心情类型的中文名称
	moodName := v.getMoodDisplayName(stat.MoodType)
	
	// 创建统计信息
	countLabel := widget.NewLabel(fmt.Sprintf("数量: %d", stat.Count))
	percentageLabel := widget.NewLabel(fmt.Sprintf("占比: %.1f%%", stat.Percentage))
	
	// 创建颜色指示器
	colorIndicator := widget.NewLabel("●")
	colorIndicator.TextStyle = fyne.TextStyle{Bold: true}
	
	// 创建内容容器
	content := container.NewVBox(
		container.NewHBox(
			colorIndicator,
			widget.NewLabel(moodName),
		),
		countLabel,
		percentageLabel,
	)
	
	return widget.NewCard("", "", content)
}

// getMoodDisplayName 获取心情类型的中文显示名称
func (v *StatisticsView) getMoodDisplayName(moodType string) string {
	moodNames := map[string]string{
		"happy":   "开心",
		"sad":     "难过",
		"angry":   "愤怒",
		"calm":    "平静",
		"excited": "兴奋",
		"anxious": "焦虑",
		"neutral": "中性",
	}
	
	if name, exists := moodNames[moodType]; exists {
		return name
	}
	return moodType
}

// getDateRange 根据选择获取日期范围
func (v *StatisticsView) getDateRange() (time.Time, time.Time) {
	now := time.Now()
	endDate := now
	var startDate time.Time
	
	switch v.dateRangeSelect.Selected {
	case "最近7天":
		startDate = now.AddDate(0, 0, -7)
	case "最近30天":
		startDate = now.AddDate(0, 0, -30)
	case "最近90天":
		startDate = now.AddDate(0, 0, -90)
	case "全部时间":
		startDate = time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local)
	default:
		startDate = now.AddDate(0, 0, -30) // 默认30天
	}
	
	return startDate, endDate
}

// onDateRangeChanged 日期范围改变事件
func (v *StatisticsView) onDateRangeChanged(selected string) {
	v.loadStatistics()
}

// handleRefresh 处理刷新按钮点击
func (v *StatisticsView) handleRefresh() {
	v.loadStatistics()
}

// handleBack 处理返回按钮点击
func (v *StatisticsView) handleBack() {
	v.app.router.ShowMain()
}