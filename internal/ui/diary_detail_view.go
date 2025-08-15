package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/models"
)

// DiaryDetailView 日记详情页面
type DiaryDetailView struct {
	*BaseView
	diary        *models.DiaryEntry
	moodRecords  []*models.MoodRecord
	titleLabel   *widget.Label
	contentLabel *widget.RichText
	moodDisplay  *fyne.Container
	timeLabel    *widget.Label
	editButton   *widget.Button
	deleteButton *widget.Button
	backButton   *widget.Button
}

// NewDiaryDetailView 创建日记详情页面
func NewDiaryDetailView(app *App, diary *models.DiaryEntry) *DiaryDetailView {
	v := &DiaryDetailView{
		BaseView: NewBaseView(app, "日记详情"),
		diary:    diary,
	}
	
	v.initComponents()
	v.loadData()
	return v
}

// initComponents 初始化组件
func (v *DiaryDetailView) initComponents() {
	// 创建标题标签
	v.titleLabel = widget.NewLabel("")
	v.titleLabel.TextStyle = fyne.TextStyle{Bold: true}
	v.titleLabel.Wrapping = fyne.TextWrapWord
	
	// 创建内容显示
	v.contentLabel = widget.NewRichText()
	v.contentLabel.Wrapping = fyne.TextWrapWord
	
	// 创建心情显示容器
	v.moodDisplay = container.NewVBox()
	
	// 创建时间标签
	v.timeLabel = widget.NewLabel("")
	v.timeLabel.TextStyle = fyne.TextStyle{Italic: true}
	
	// 创建按钮
	v.editButton = widget.NewButton("编辑", v.handleEdit)
	v.editButton.Importance = widget.HighImportance
	
	v.deleteButton = widget.NewButton("删除", v.handleDelete)
	v.deleteButton.Importance = widget.DangerImportance
	
	v.backButton = widget.NewButton("返回", v.handleBack)
	v.backButton.Importance = widget.LowImportance
}

// Build 构建详情页面
func (v *DiaryDetailView) Build() fyne.CanvasObject {
	// 创建标题区域
	titleSection := container.NewVBox(
		v.titleLabel,
		widget.NewSeparator(),
	)
	
	// 创建时间和心情信息区域
	infoSection := container.NewHBox(
		v.timeLabel,
		layout.NewSpacer(),
		v.moodDisplay,
	)
	
	// 创建内容区域
	contentSection := container.NewVBox(
		widget.NewLabel("内容:"),
		v.contentLabel,
	)
	
	// 创建按钮区域
	buttonSection := container.NewHBox(
		v.backButton,
		layout.NewSpacer(),
		v.editButton,
		v.deleteButton,
	)
	
	// 创建主内容
	mainContent := container.NewVBox(
		titleSection,
		container.NewPadded(),
		infoSection,
		container.NewPadded(),
		contentSection,
		container.NewPadded(),
		buttonSection,
	)
	
	// 创建滚动容器
	scrollContainer := container.NewScroll(mainContent)
	scrollContainer.SetMinSize(fyne.NewSize(600, 500))
	
	return container.NewPadded(scrollContainer)
}

// loadData 加载数据
func (v *DiaryDetailView) loadData() {
	if v.diary == nil {
		return
	}
	
	// 设置标题
	v.titleLabel.SetText(v.diary.Title)
	
	// 设置内容
	if v.diary.Content != "" {
		v.contentLabel.ParseMarkdown(v.diary.Content)
	} else {
		v.contentLabel.ParseMarkdown("*暂无内容*")
	}
	
	// 设置时间信息
	timeText := fmt.Sprintf("创建时间: %s", v.diary.CreatedAt.Format("2006-01-02 15:04:05"))
	if !v.diary.UpdatedAt.Equal(v.diary.CreatedAt) {
		timeText += fmt.Sprintf("\n更新时间: %s", v.diary.UpdatedAt.Format("2006-01-02 15:04:05"))
	}
	v.timeLabel.SetText(timeText)
	
	// 加载心情记录
	v.loadMoodRecords()
}

// loadMoodRecords 加载心情记录
func (v *DiaryDetailView) loadMoodRecords() {
	moodDAO := &models.MoodDAO{}
	moodRecords, err := moodDAO.GetByDiaryID(v.diary.ID)
	if err != nil {
		v.moodRecords = []*models.MoodRecord{}
	} else {
		v.moodRecords = moodRecords
	}
	
	// 清空现有显示
	v.moodDisplay.RemoveAll()
	
	if len(v.moodRecords) == 0 {
		v.moodDisplay.Add(widget.NewLabel("未记录心情"))
	} else {
		// 显示心情记录
		for _, mood := range v.moodRecords {
			moodWidget := v.createMoodWidget(mood)
			v.moodDisplay.Add(moodWidget)
		}
	}
	
	v.moodDisplay.Refresh()
}

// createMoodWidget 创建心情显示组件
func (v *DiaryDetailView) createMoodWidget(mood *models.MoodRecord) fyne.CanvasObject {
	// 创建心情徽章
        moodBadge := CreateMoodBadge(string(mood.MoodType))
	
	// 创建强度显示
	intensityText := v.getIntensityText(mood.MoodIntensity)
	intensityLabel := widget.NewLabel(fmt.Sprintf("强度: %s (%d/10)", intensityText, mood.MoodIntensity))
	intensityLabel.TextStyle = fyne.TextStyle{Italic: true}
	
	// 创建表情符号
	emojiLabel := widget.NewLabel(GetMoodEmoji(string(mood.MoodType)))
	emojiLabel.TextStyle = fyne.TextStyle{Bold: true}
	
	// 组合显示
	return container.NewHBox(
		emojiLabel,
		moodBadge,
		layout.NewSpacer(),
		intensityLabel,
	)
}

// getIntensityText 获取强度描述文本
func (v *DiaryDetailView) getIntensityText(intensity int) string {
	switch {
	case intensity <= 2:
		return "很轻微"
	case intensity <= 4:
		return "轻微"
	case intensity <= 6:
		return "中等"
	case intensity <= 8:
		return "强烈"
	default:
		return "非常强烈"
	}
}

// handleEdit 处理编辑
func (v *DiaryDetailView) handleEdit() {
	v.app.router.ShowDiaryEdit(v.diary)
}

// handleDelete 处理删除
func (v *DiaryDetailView) handleDelete() {
	// 显示删除确认对话框
	confirm := dialog.NewConfirm(
		"确认删除",
		"确定要删除这篇日记吗？此操作不可撤销。",
		func(confirmed bool) {
			if confirmed {
				v.performDelete()
			}
		},
		v.app.window,
	)
	confirm.Show()
}

// performDelete 执行删除
func (v *DiaryDetailView) performDelete() {
	diaryDAO := &models.DiaryDAO{}
	moodDAO := &models.MoodDAO{}
	
	// 先删除相关的心情记录
	err := moodDAO.DeleteByDiaryID(v.diary.ID)
	if err != nil {
		v.app.showError("删除心情记录失败", err)
		return
	}
	
	// 删除日记
	user := v.app.authService.GetCurrentUser()
	err = diaryDAO.Delete(v.diary.ID, user.ID)
	if err != nil {
		v.app.showError("删除日记失败", err)
		return
	}
	
	v.app.showInfo("成功", "日记删除成功！")
	
	// 返回上一页
	v.app.router.GoBack()
}

// handleBack 处理返回
func (v *DiaryDetailView) handleBack() {
	v.app.router.GoBack()
}

// OnShow 界面显示时的回调
func (v *DiaryDetailView) OnShow() {
	// 重新加载数据以确保显示最新内容
	v.loadData()
}

// OnHide 界面隐藏时的回调
func (v *DiaryDetailView) OnHide() {
	// 清理资源
}

// Refresh 刷新界面
func (v *DiaryDetailView) Refresh() {
	v.loadData()
}

// GetDiary 获取当前日记
func (v *DiaryDetailView) GetDiary() *models.DiaryEntry {
	return v.diary
}

// SetDiary 设置日记（用于更新显示）
func (v *DiaryDetailView) SetDiary(diary *models.DiaryEntry) {
	v.diary = diary
	v.loadData()
}