package ui

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/models"
	"mood-diary/internal/theme"
)

// DiaryEditView 日记编辑页面
type DiaryEditView struct {
	*BaseView
	diary          *models.DiaryEntry
	titleEntry     *widget.Entry
	contentEntry   *widget.Entry
	moodSelector   *MoodSelector
	saveButton     *widget.Button
	cancelButton   *widget.Button
	deleteButton   *widget.Button
	isEditing      bool
	hasChanges     bool
	moodBackground *theme.MoodBackground
	mainContent    *fyne.Container
}

// NewDiaryEditView 创建日记编辑页面
func NewDiaryEditView(app *App, diary *models.DiaryEntry) *DiaryEditView {
	title := "新建日记"
	isEditing := false
	
	if diary != nil {
		title = "编辑日记"
		isEditing = true
	}
	
	v := &DiaryEditView{
		BaseView:  NewBaseView(app, title),
		diary:     diary,
		isEditing: isEditing,
	}
	
	v.initComponents()
	return v
}

// initComponents 初始化组件
func (v *DiaryEditView) initComponents() {
	// 创建标题输入框
	v.titleEntry = widget.NewEntry()
	v.titleEntry.SetPlaceHolder("请输入日记标题...")
	v.titleEntry.OnChanged = func(string) {
		v.markAsChanged()
	}
	
	// 创建内容输入框
	v.contentEntry = widget.NewMultiLineEntry()
	v.contentEntry.SetPlaceHolder("记录你的心情和想法...")
	v.contentEntry.Wrapping = fyne.TextWrapWord
	v.contentEntry.OnChanged = func(string) {
		v.markAsChanged()
	}
	
	// 创建心情选择器
	v.moodSelector = NewMoodSelector(v.app)
	v.moodSelector.OnMoodChanged = func(mood models.MoodType, intensity int) {
		// 当心情改变时更新背景主题
		v.updateMoodBackground(mood, intensity)
		// 更新应用主题
		v.app.GetThemeService().SetMoodTheme(mood)
		v.markAsChanged()
	}
	
	// 创建按钮
	v.saveButton = widget.NewButton("保存", v.handleSave)
	v.saveButton.Importance = widget.HighImportance
	
	v.cancelButton = widget.NewButton("取消", v.handleCancel)
	v.cancelButton.Importance = widget.LowImportance
	
	if v.isEditing {
		v.deleteButton = widget.NewButton("删除", v.handleDelete)
		v.deleteButton.Importance = widget.DangerImportance
	}
	
	// 如果是编辑模式，填充现有数据
	if v.isEditing && v.diary != nil {
		v.loadDiaryData()
	}
	
	// 初始状态下保存按钮禁用
	v.updateSaveButtonState()
}

// Build 构建编辑页面
func (v *DiaryEditView) Build() fyne.CanvasObject {
	// 创建标题区域
	titleSection := container.NewVBox(
		widget.NewLabel("标题"),
		v.titleEntry,
	)
	
	// 创建内容区域
	contentSection := container.NewVBox(
		widget.NewLabel("内容"),
		v.contentEntry,
	)
	
	// 创建心情选择区域
	moodSection := container.NewVBox(
		widget.NewLabel("心情"),
		v.moodSelector.Build(),
	)
	
	// 创建按钮区域
	buttonContainer := container.NewHBox(
		v.saveButton,
		v.cancelButton,
	)
	
	if v.deleteButton != nil {
		buttonContainer.Add(layout.NewSpacer())
		buttonContainer.Add(v.deleteButton)
	}
	
	// 创建主内容区域
	v.mainContent = container.NewVBox(
		titleSection,
		container.NewPadded(),
		contentSection,
		container.NewPadded(),
		moodSection,
		container.NewPadded(),
		buttonContainer,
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

// loadDiaryData 加载日记数据
func (v *DiaryEditView) loadDiaryData() {
	if v.diary == nil {
		return
	}
	
	// 填充标题和内容
	v.titleEntry.SetText(v.diary.Title)
	v.contentEntry.SetText(v.diary.Content)
	
	// 加载心情记录
	moodDAO := &models.MoodDAO{}
	moodRecords, err := moodDAO.GetByDiaryID(v.diary.ID)
	if err == nil && len(moodRecords) > 0 {
		// 使用第一个心情记录
		moodRecord := moodRecords[0]
		v.moodSelector.SetMood(string(moodRecord.MoodType), moodRecord.MoodIntensity)
	}
	
	// 重置变更标记
	v.hasChanges = false
}

// markAsChanged 标记为已更改
func (v *DiaryEditView) markAsChanged() {
	v.hasChanges = true
	v.updateSaveButtonState()
}

// updateSaveButtonState 更新保存按钮状态
func (v *DiaryEditView) updateSaveButtonState() {
	if v.saveButton == nil {
		return
	}
	
	// 检查是否有内容
	hasContent := strings.TrimSpace(v.titleEntry.Text) != "" || 
				 strings.TrimSpace(v.contentEntry.Text) != "" ||
				 v.moodSelector.GetSelectedMood() != ""
	
	// 新建模式：有内容即可保存
	// 编辑模式：有内容且有变更才可保存
	canSave := hasContent && (!v.isEditing || v.hasChanges)
	
	if canSave {
		v.saveButton.Enable()
	} else {
		v.saveButton.Disable()
	}
}

// handleSave 处理保存
func (v *DiaryEditView) handleSave() {
	title := strings.TrimSpace(v.titleEntry.Text)
	content := strings.TrimSpace(v.contentEntry.Text)
	selectedMood := v.moodSelector.GetSelectedMood()
	
	// 验证输入
	if title == "" && content == "" && selectedMood == "" {
		v.app.showError("输入错误", fmt.Errorf("请至少填写标题、内容或选择心情"))
		return
	}
	
	// 如果没有标题，自动生成
	if title == "" {
		if content != "" {
			// 使用内容的前20个字符作为标题
			if len(content) > 20 {
				title = content[:20] + "..."
			} else {
				title = content
			}
		} else {
			// 使用时间作为标题
			title = fmt.Sprintf("日记 - %s", time.Now().Format("01-02 15:04"))
		}
	}
	
	// 获取当前用户
	user := v.app.authService.GetCurrentUser()
	if user == nil {
		v.app.showError("认证错误", fmt.Errorf("用户未登录"))
		return
	}
	
	diaryDAO := &models.DiaryDAO{}
	moodDAO := &models.MoodDAO{}
	
	if v.isEditing {
		// 更新现有日记
		v.diary.Title = title
		v.diary.Content = content
		v.diary.UpdatedAt = time.Now()
		
		err := diaryDAO.Update(v.diary)
		if err != nil {
			v.app.showError("更新日记失败", err)
			return
		}
		
		// 更新心情记录
		if selectedMood != "" {
			// 先删除现有心情记录
			moodDAO.DeleteByDiaryID(v.diary.ID)
			
			// 创建新的心情记录
			moodRecord := &models.MoodRecord{
				DiaryID:   v.diary.ID,
				MoodType:  models.MoodType(selectedMood),
				MoodIntensity: v.moodSelector.GetIntensity(),
				RecordedAt: time.Now(),
			}
			
			err = moodDAO.Create(moodRecord)
			if err != nil {
				v.app.showError("更新心情记录失败", err)
				return
			}
		} else {
			// 如果没有选择心情，删除现有心情记录
			moodDAO.DeleteByDiaryID(v.diary.ID)
		}
		
		v.app.showInfo("成功", "日记更新成功！")
	} else {
		// 创建新日记
		newDiary := &models.DiaryEntry{
			UserID:    user.ID,
			Title:     title,
			Content:   content,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		
		err := diaryDAO.Create(newDiary)
		if err != nil {
			v.app.showError("创建日记失败", err)
			return
		}
		
		// 创建心情记录
		if selectedMood != "" {
			moodRecord := &models.MoodRecord{
				DiaryID:   newDiary.ID,
				MoodType:  models.MoodType(selectedMood),
				MoodIntensity: v.moodSelector.GetIntensity(),
				RecordedAt: time.Now(),
			}
			
			err = moodDAO.Create(moodRecord)
			if err != nil {
				v.app.showError("创建心情记录失败", err)
				return
			}
		}
		
		v.app.showInfo("成功", "日记创建成功！")
	}
	
	// 重置变更标记
	v.hasChanges = false
	v.updateSaveButtonState()
	
	// 返回上一页
	v.app.router.GoBack()
}

// handleCancel 处理取消
func (v *DiaryEditView) handleCancel() {
	if v.hasChanges {
		// 有未保存的变更，显示确认对话框
		v.showUnsavedChangesDialog()
	} else {
		// 没有变更，直接返回
		v.app.router.GoBack()
	}
}

// handleDelete 处理删除
func (v *DiaryEditView) handleDelete() {
	if !v.isEditing || v.diary == nil {
		return
	}
	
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
func (v *DiaryEditView) performDelete() {
	diaryDAO := &models.DiaryDAO{}
	moodDAO := &models.MoodDAO{}
	
	// 先删除相关的心情记录
	err := moodDAO.DeleteByDiaryID(v.diary.ID)
	if err != nil {
		v.app.showError("删除心情记录失败", err)
		return
	}
	
	// 删除日记
	err = diaryDAO.Delete(v.diary.ID, v.diary.UserID)
	if err != nil {
		v.app.showError("删除日记失败", err)
		return
	}
	
	v.app.showInfo("成功", "日记删除成功！")
	
	// 返回上一页
	v.app.router.GoBack()
}

// showUnsavedChangesDialog 显示未保存变更对话框
func (v *DiaryEditView) showUnsavedChangesDialog() {
	confirm := dialog.NewConfirm(
		"未保存的变更",
		"您有未保存的变更，确定要离开吗？",
		func(confirmed bool) {
			if confirmed {
				v.app.router.GoBack()
			}
		},
		v.app.window,
	)
	confirm.Show()
}

// OnShow 界面显示时的回调
func (v *DiaryEditView) OnShow() {
	// 设置焦点到标题输入框
	if v.titleEntry != nil {
		v.app.window.Canvas().Focus(v.titleEntry)
	}
}

// OnHide 界面隐藏时的回调
func (v *DiaryEditView) OnHide() {
	// 清理资源
}

// Refresh 刷新界面
func (v *DiaryEditView) Refresh() {
	v.updateSaveButtonState()
}

// updateMoodBackground 更新心情背景
func (v *DiaryEditView) updateMoodBackground(mood models.MoodType, intensity int) {
	if v.moodBackground != nil {
		v.moodBackground.SetMood(mood, intensity)
	}
}