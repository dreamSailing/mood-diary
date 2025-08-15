package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/models"
	"mood-diary/internal/services"
)

// DiaryListView 日记列表页面
type DiaryListView struct {
	*BaseView
	diaries       []*models.DiaryEntry
	filteredDiaries []*models.DiaryEntry
	searchEntry   *widget.Entry
	moodFilter    *widget.Select
	dateFromEntry *widget.Entry
	dateToEntry   *widget.Entry
	sortSelect    *widget.Select
	diaryList     *fyne.Container
	statusLabel   *widget.Label
	refreshButton *widget.Button
	newButton     *widget.Button
	backButton    *widget.Button
}

// NewDiaryListView 创建日记列表页面
func NewDiaryListView(app *App) *DiaryListView {
	v := &DiaryListView{
		BaseView: NewBaseView(app, "日记列表"),
	}
	
	v.initComponents()
	v.loadDiaries()
	return v
}

// initComponents 初始化组件
func (v *DiaryListView) initComponents() {
	// 搜索框
	v.searchEntry = widget.NewEntry()
	v.searchEntry.SetPlaceHolder("搜索日记标题或内容...")
	v.searchEntry.OnChanged = v.onSearchChanged
	
	// 心情筛选
	moodOptions := []string{"全部心情"}
	moodTypes := models.GetAllMoodTypes()
	for _, moodType := range moodTypes {
		moodOptions = append(moodOptions, string(moodType))
	}
	v.moodFilter = widget.NewSelect(moodOptions, v.onFilterChanged)
	v.moodFilter.SetSelected("全部心情")
	
	// 日期筛选
	v.dateFromEntry = widget.NewEntry()
	v.dateFromEntry.SetPlaceHolder("开始日期 (YYYY-MM-DD)")
	v.dateFromEntry.OnChanged = v.onFilterChanged
	
	v.dateToEntry = widget.NewEntry()
	v.dateToEntry.SetPlaceHolder("结束日期 (YYYY-MM-DD)")
	v.dateToEntry.OnChanged = v.onFilterChanged
	
	// 排序选择
	sortOptions := []string{"按时间降序", "按时间升序", "按标题排序"}
	v.sortSelect = widget.NewSelect(sortOptions, v.onSortChanged)
	v.sortSelect.SetSelected("按时间降序")
	
	// 日记列表容器
	v.diaryList = container.NewVBox()
	
	// 状态标签
	v.statusLabel = widget.NewLabel("")
	v.statusLabel.TextStyle = fyne.TextStyle{Italic: true}
	
	// 按钮
	v.refreshButton = widget.NewButton("刷新", v.handleRefresh)
	v.refreshButton.Icon = theme.ViewRefreshIcon()
	
	v.newButton = widget.NewButton("新建日记", v.handleNewDiary)
	v.newButton.Importance = widget.HighImportance
	v.newButton.Icon = theme.ContentAddIcon()
	
	v.backButton = widget.NewButton("返回", v.handleBack)
	v.backButton.Importance = widget.LowImportance
}

// Build 构建列表页面
func (v *DiaryListView) Build() fyne.CanvasObject {
	// 创建搜索区域
	searchSection := container.NewVBox(
		widget.NewLabel("搜索和筛选:"),
		v.searchEntry,
		container.NewGridWithColumns(2,
			v.moodFilter,
			v.sortSelect,
		),
		container.NewGridWithColumns(2,
			v.dateFromEntry,
			v.dateToEntry,
		),
		widget.NewSeparator(),
	)
	
	// 创建工具栏
	toolbar := container.NewHBox(
		v.backButton,
		layout.NewSpacer(),
		v.statusLabel,
		layout.NewSpacer(),
		v.refreshButton,
		v.newButton,
	)
	
	// 创建日记列表区域
	listSection := container.NewVBox(
		widget.NewLabel("日记列表:"),
		v.diaryList,
	)
	
	// 创建滚动容器
	listScroll := container.NewScroll(listSection)
	listScroll.SetMinSize(fyne.NewSize(600, 400))
	
	// 创建主内容
	mainContent := container.NewVBox(
		toolbar,
		container.NewPadded(),
		searchSection,
		container.NewPadded(),
		listScroll,
	)
	
	return container.NewPadded(mainContent)
}

// loadDiaries 加载日记列表
func (v *DiaryListView) loadDiaries() {
	diaryDAO := &models.DiaryDAO{}
	
	// 获取当前用户
	user := v.app.authService.GetCurrentUser()
	if user == nil {
		v.diaries = []*models.DiaryEntry{}
		v.filteredDiaries = []*models.DiaryEntry{}
		v.updateStatusLabel()
		v.refreshDiaryList()
		return
	}
	
	// 创建筛选条件
	filter := &models.DiaryFilter{
		UserID: user.ID,
		Limit:  1000, // 限制最多加载1000条
		Offset: 0,
	}
	
	diaries, err := diaryDAO.GetByFilter(filter)
	if err != nil {
		v.app.showError("加载日记失败", err)
		v.diaries = []*models.DiaryEntry{}
	} else {
		v.diaries = diaries
	}
	
	// 应用当前筛选条件
	v.applyFilters()
}

// applyFilters 应用筛选条件
func (v *DiaryListView) applyFilters() {
	v.filteredDiaries = []*models.DiaryEntry{}
	
	// 获取筛选条件
	searchText := strings.ToLower(strings.TrimSpace(v.searchEntry.Text))
	selectedMood := v.moodFilter.Selected
	dateFrom := v.parseDateString(v.dateFromEntry.Text)
	dateTo := v.parseDateString(v.dateToEntry.Text)
	
	// 筛选日记
	for _, diary := range v.diaries {
		// 文本搜索
		if searchText != "" {
			title := strings.ToLower(diary.Title)
			content := strings.ToLower(diary.Content)
			if !strings.Contains(title, searchText) && !strings.Contains(content, searchText) {
				continue
			}
		}
		
		// 心情筛选
		if selectedMood != "" && selectedMood != "全部心情" {
			if !v.diaryHasMood(diary, selectedMood) {
				continue
			}
		}
		
		// 日期筛选
		if dateFrom != nil && diary.CreatedAt.Before(*dateFrom) {
			continue
		}
		if dateTo != nil && diary.CreatedAt.After(dateTo.Add(24*time.Hour)) {
			continue
		}
		
		v.filteredDiaries = append(v.filteredDiaries, diary)
	}
	
	// 应用排序
	v.applySorting()
	
	// 更新显示
	v.updateStatusLabel()
	v.refreshDiaryList()
}

// diaryHasMood 检查日记是否包含指定心情
func (v *DiaryListView) diaryHasMood(diary *models.DiaryEntry, moodType string) bool {
	moodDAO := &models.MoodDAO{}
	moodRecords, err := moodDAO.GetByDiaryID(diary.ID)
	if err != nil {
		return false
	}
	
	for _, mood := range moodRecords {
		if string(mood.MoodType) == moodType {
			return true
		}
	}
	return false
}

// parseDateString 解析日期字符串
func (v *DiaryListView) parseDateString(dateStr string) *time.Time {
	if dateStr == "" {
		return nil
	}
	
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil
	}
	return &date
}

// applySorting 应用排序
func (v *DiaryListView) applySorting() {
	selectedSort := v.sortSelect.Selected
	
	switch selectedSort {
	case "按时间升序":
		sort.Slice(v.filteredDiaries, func(i, j int) bool {
			return v.filteredDiaries[i].CreatedAt.Before(v.filteredDiaries[j].CreatedAt)
		})
	case "按标题排序":
		sort.Slice(v.filteredDiaries, func(i, j int) bool {
			return v.filteredDiaries[i].Title < v.filteredDiaries[j].Title
		})
	default: // 按时间降序
		sort.Slice(v.filteredDiaries, func(i, j int) bool {
			return v.filteredDiaries[i].CreatedAt.After(v.filteredDiaries[j].CreatedAt)
		})
	}
}

// refreshDiaryList 刷新日记列表显示
func (v *DiaryListView) refreshDiaryList() {
	v.diaryList.RemoveAll()
	
	if len(v.filteredDiaries) == 0 {
		emptyLabel := widget.NewLabel("暂无日记")
		emptyLabel.Alignment = fyne.TextAlignCenter
		v.diaryList.Add(container.NewPadded(emptyLabel))
	} else {
		for _, diary := range v.filteredDiaries {
			diaryCard := v.createDiaryCard(diary)
			v.diaryList.Add(diaryCard)
		}
	}
	
	v.diaryList.Refresh()
}

// createDiaryCard 创建日记卡片
func (v *DiaryListView) createDiaryCard(diary *models.DiaryEntry) fyne.CanvasObject {
	// 标题
	titleLabel := widget.NewLabel(diary.Title)
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}
	titleLabel.Wrapping = fyne.TextWrapWord
	
	// 内容预览
	contentPreview := diary.Content
	if len(contentPreview) > 100 {
		contentPreview = contentPreview[:100] + "..."
	}
	contentLabel := widget.NewLabel(contentPreview)
	contentLabel.Wrapping = fyne.TextWrapWord
	
	// 时间信息
	timeLabel := widget.NewLabel(diary.CreatedAt.Format("2006-01-02 15:04"))
	timeLabel.TextStyle = fyne.TextStyle{Italic: true}
	
	// 心情显示
	moodDisplay := v.createMoodDisplay(diary)
	
	// 操作按钮
	viewButton := widget.NewButton("查看", func() {
		v.app.router.ShowDiaryDetail(diary)
	})
	viewButton.Importance = widget.MediumImportance
	
	editButton := widget.NewButton("编辑", func() {
		v.app.router.ShowDiaryEdit(diary)
	})
	editButton.Importance = widget.LowImportance
	
	exportButton := widget.NewButton("导出", func() {
		v.handleExportDiary(diary)
	})
	exportButton.Importance = widget.LowImportance
	exportButton.Icon = theme.DocumentSaveIcon()
	
	// 创建卡片内容
	header := container.NewHBox(
		titleLabel,
		layout.NewSpacer(),
		timeLabel,
	)
	
	content := container.NewVBox(
		header,
		contentLabel,
		moodDisplay,
	)
	
	buttons := container.NewHBox(
		layout.NewSpacer(),
		viewButton,
		editButton,
		exportButton,
	)
	
	cardContent := container.NewVBox(
		content,
		buttons,
	)
	
	// 创建带边框的卡片
	card := container.NewBorder(nil, nil, nil, nil, cardContent)
	return container.NewPadded(card)
}

// createMoodDisplay 创建心情显示
func (v *DiaryListView) createMoodDisplay(diary *models.DiaryEntry) fyne.CanvasObject {
	moodDAO := &models.MoodDAO{}
	moodRecords, err := moodDAO.GetByDiaryID(diary.ID)
	if err != nil || len(moodRecords) == 0 {
		return widget.NewLabel("未记录心情")
	}
	
	moodContainer := container.NewHBox()
	for i, mood := range moodRecords {
		if i >= 3 { // 最多显示3个心情
			moodContainer.Add(widget.NewLabel("..."))
			break
		}
		
		// 创建心情徽章
        moodBadge := CreateMoodBadge(string(mood.MoodType))
		moodContainer.Add(moodBadge)
	}
	
	return moodContainer
}

// updateStatusLabel 更新状态标签
func (v *DiaryListView) updateStatusLabel() {
	totalCount := len(v.diaries)
	filteredCount := len(v.filteredDiaries)
	
	if totalCount == filteredCount {
		v.statusLabel.SetText(fmt.Sprintf("共 %d 篇日记", totalCount))
	} else {
		v.statusLabel.SetText(fmt.Sprintf("显示 %d / %d 篇日记", filteredCount, totalCount))
	}
}

// 事件处理函数
func (v *DiaryListView) onSearchChanged(text string) {
	v.applyFilters()
}

func (v *DiaryListView) onFilterChanged(value string) {
	v.applyFilters()
}

func (v *DiaryListView) onSortChanged(value string) {
	v.applySorting()
	v.refreshDiaryList()
}

func (v *DiaryListView) handleRefresh() {
	v.loadDiaries()
}

func (v *DiaryListView) handleNewDiary() {
	v.app.router.ShowDiaryEdit(nil)
}

func (v *DiaryListView) handleBack() {
	v.app.router.GoBack()
}

// handleExportDiary 处理单篇日记导出
func (v *DiaryListView) handleExportDiary(diary *models.DiaryEntry) {
	v.showExportDialog(diary)
}

// showExportDialog 显示导出对话框
func (v *DiaryListView) showExportDialog(diary *models.DiaryEntry) {
	// 创建导出格式选择
	formatOptions := []string{"PDF", "Word", "图片", "JSON"}
	formatSelect := widget.NewSelect(formatOptions, nil)
	formatSelect.SetSelected("PDF")
	
	// 创建是否包含心情记录选项
	includeMoodCheck := widget.NewCheck("包含心情记录", nil)
	includeMoodCheck.SetChecked(true)
	
	// 创建导出路径选择
	exportPathEntry := widget.NewEntry()
	exportPathEntry.SetPlaceHolder("选择导出路径...")
	
	browseButton := widget.NewButton("浏览", func() {
			folderDialog := dialog.NewFolderOpen(func(folder fyne.ListableURI, err error) {
				if err == nil && folder != nil {
					exportPathEntry.SetText(folder.Path())
				}
			}, v.app.window)
			folderDialog.Show()
		})
	
	pathContainer := container.NewBorder(nil, nil, nil, browseButton, exportPathEntry)
	
	// 创建对话框内容
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf("导出日记: %s", diary.Title)),
		widget.NewSeparator(),
		widget.NewLabel("导出格式:"),
		formatSelect,
		includeMoodCheck,
		widget.NewLabel("导出路径:"),
		pathContainer,
	)
	
	// 创建对话框
	confirmDialog := dialog.NewCustomConfirm(
		"导出日记",
		"确定",
		"取消",
		content,
		func(confirmed bool) {
			if confirmed {
				v.performExport(diary, formatSelect.Selected, includeMoodCheck.Checked, exportPathEntry.Text)
			}
		},
		v.app.window,
	)
	
	confirmDialog.Show()
}

// performExport 执行导出操作
func (v *DiaryListView) performExport(diary *models.DiaryEntry, format string, includeMood bool, exportPath string) {
	if exportPath == "" {
		v.app.showError("导出失败", fmt.Errorf("请选择导出路径"))
		return
	}
	
	// 获取导出服务
	exportService := v.app.GetExportService()
	if exportService == nil {
		v.app.showError("导出失败", fmt.Errorf("导出服务不可用"))
		return
	}
	
	// 转换导出格式
	var exportFormat services.ExportFormat
	switch format {
	case "PDF":
		exportFormat = services.ExportFormatPDF
	case "Word":
		exportFormat = services.ExportFormatWord
	case "图片":
		exportFormat = services.ExportFormatImage
	case "JSON":
		exportFormat = services.ExportFormatJSON
	default:
		exportFormat = services.ExportFormatPDF
	}
	
	// 创建导出选项
	options := &services.ExportOptions{
		Format:      exportFormat,
		OutputPath:  exportPath,
		IncludeMood: includeMood,
	}
	
	// 执行导出
	err := exportService.ExportSingleDiary(diary.ID, options)
	if err != nil {
		v.app.showError("导出失败", err)
		return
	}
	
	// 显示成功消息
	v.app.showInfo("导出成功", "日记导出完成")
}

// OnShow 界面显示时的回调
func (v *DiaryListView) OnShow() {
	v.loadDiaries()
}

// OnHide 界面隐藏时的回调
func (v *DiaryListView) OnHide() {
	// 清理资源
}

// Refresh 刷新界面
func (v *DiaryListView) Refresh() {
	v.loadDiaries()
}