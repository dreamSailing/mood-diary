package ui

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/services"
	moodtheme "mood-diary/internal/theme"
)

// ImportExportView 导入导出页面
type ImportExportView struct {
	*BaseView
	// 导出相关
	exportFormatSelect *widget.Select
	exportRangeSelect  *widget.Select
	startDateEntry     *widget.Entry
	endDateEntry       *widget.Entry
	includeMoodCheck   *widget.Check
	exportPathEntry    *widget.Entry
	exportBrowseButton *widget.Button
	exportButton       *widget.Button
	// 导入相关
	importPathEntry    *widget.Entry
	importBrowseButton *widget.Button
	importButton       *widget.Button
	overwriteCheck     *widget.Check
	// 其他
	backButton      *widget.Button
	statusLabel     *widget.Label
	progressBar     *widget.ProgressBar
	moodBackground  *moodtheme.MoodBackground
	mainContent     *fyne.Container
}

// NewImportExportView 创建导入导出页面
func NewImportExportView(app *App) *ImportExportView {
	v := &ImportExportView{
		BaseView: NewBaseView(app, "数据导入导出"),
	}
	
	v.initComponents()
	return v
}

// initComponents 初始化组件
func (v *ImportExportView) initComponents() {
	// 导出格式选择
	v.exportFormatSelect = widget.NewSelect(
		[]string{"PDF", "Word文档", "图片", "JSON数据"},
		v.onExportFormatChanged,
	)
	v.exportFormatSelect.SetSelected("PDF")
	
	// 导出范围选择
	v.exportRangeSelect = widget.NewSelect(
		[]string{"全部日记", "指定日期范围"},
		v.onExportRangeChanged,
	)
	v.exportRangeSelect.SetSelected("全部日记")
	
	// 日期范围输入
	v.startDateEntry = widget.NewEntry()
	v.startDateEntry.SetPlaceHolder("开始日期 (YYYY-MM-DD)")
	v.startDateEntry.Disable()
	
	v.endDateEntry = widget.NewEntry()
	v.endDateEntry.SetPlaceHolder("结束日期 (YYYY-MM-DD)")
	v.endDateEntry.Disable()
	
	// 包含心情选项
	v.includeMoodCheck = widget.NewCheck("包含心情记录", nil)
	v.includeMoodCheck.SetChecked(true)
	
	// 导出路径
	v.exportPathEntry = widget.NewEntry()
	v.exportPathEntry.SetPlaceHolder("选择导出路径...")
	
	v.exportBrowseButton = widget.NewButton("浏览", v.handleBrowseExportPath)
	v.exportButton = widget.NewButton("开始导出", v.handleExport)
	v.exportButton.Importance = widget.HighImportance
	
	// 导入路径
	v.importPathEntry = widget.NewEntry()
	v.importPathEntry.SetPlaceHolder("选择要导入的文件...")
	
	v.importBrowseButton = widget.NewButton("浏览", v.handleBrowseImportPath)
	v.importButton = widget.NewButton("开始导入", v.handleImport)
	v.importButton.Importance = widget.HighImportance
	
	// 覆盖选项
	v.overwriteCheck = widget.NewCheck("覆盖已存在的日记", nil)
	v.overwriteCheck.SetChecked(false)
	
	// 其他控件
	v.backButton = widget.NewButton("返回", v.handleBack)
	v.statusLabel = widget.NewLabel("")
	v.statusLabel.TextStyle = fyne.TextStyle{Italic: true}
	
	v.progressBar = widget.NewProgressBar()
	v.progressBar.Hide()
}

// Build 构建导入导出页面
func (v *ImportExportView) Build() fyne.CanvasObject {
	// 创建工具栏
	toolbar := container.NewHBox(
		v.backButton,
		layout.NewSpacer(),
		v.statusLabel,
	)
	
	// 创建导出区域
	exportSection := widget.NewCard("导出数据", "", container.NewVBox(
		container.NewHBox(
			widget.NewLabel("格式:"),
			v.exportFormatSelect,
		),
		container.NewHBox(
			widget.NewLabel("范围:"),
			v.exportRangeSelect,
		),
		container.NewHBox(
			v.startDateEntry,
			widget.NewLabel("至"),
			v.endDateEntry,
		),
		v.includeMoodCheck,
		container.NewHBox(
			v.exportPathEntry,
			v.exportBrowseButton,
		),
		v.exportButton,
	))
	
	// 创建导入区域
	importSection := widget.NewCard("导入数据", "", container.NewVBox(
		container.NewHBox(
			v.importPathEntry,
			v.importBrowseButton,
		),
		v.overwriteCheck,
		v.importButton,
	))
	
	// 创建主内容
	v.mainContent = container.NewVBox(
		toolbar,
		container.NewPadded(),
		exportSection,
		container.NewPadded(),
		importSection,
		container.NewPadded(),
		v.progressBar,
	)
	
	// 创建滚动容器
	scrollContainer := container.NewScroll(v.mainContent)
	scrollContainer.SetMinSize(fyne.NewSize(600, 500))
	
	// 创建带心情背景的容器
	v.moodBackground = moodtheme.NewMoodBackground(
		v.app.GetThemeService(),
		container.NewPadded(scrollContainer),
	)
	
	return v.moodBackground
}

// 事件处理函数
func (v *ImportExportView) onExportFormatChanged(format string) {
	// 根据格式更新界面
	v.statusLabel.SetText(fmt.Sprintf("已选择导出格式: %s", format))
}

func (v *ImportExportView) onExportRangeChanged(rangeType string) {
	if rangeType == "指定日期范围" {
		v.startDateEntry.Enable()
		v.endDateEntry.Enable()
		// 设置默认日期
		now := time.Now()
		v.startDateEntry.SetText(now.AddDate(0, -1, 0).Format("2006-01-02"))
		v.endDateEntry.SetText(now.Format("2006-01-02"))
	} else {
		v.startDateEntry.Disable()
		v.endDateEntry.Disable()
		v.startDateEntry.SetText("")
		v.endDateEntry.SetText("")
	}
}

func (v *ImportExportView) handleBrowseExportPath() {
	// 根据选择的格式确定文件扩展名
	var ext string
	switch v.exportFormatSelect.Selected {
	case "PDF":
		ext = ".pdf"
	case "Word文档":
		ext = ".docx"
	case "图片":
		ext = ".png"
	case "JSON数据":
		ext = ".json"
	default:
		ext = ".pdf"
	}
	
	// 生成默认文件名
	defaultName := fmt.Sprintf("diary_export_%s%s", time.Now().Format("20060102_150405"), ext)
	
	// 创建文件保存对话框
	fileDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err == nil && writer != nil {
			v.exportPathEntry.SetText(writer.URI().Path())
			writer.Close()
		}
	}, v.app.window)
	
	fileDialog.SetFileName(defaultName)
	fileDialog.Show()
}

func (v *ImportExportView) handleBrowseImportPath() {
	// 创建文件选择对话框
	fileDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err == nil && reader != nil {
			v.importPathEntry.SetText(reader.URI().Path())
			reader.Close()
		}
	}, v.app.window)
	
	// 设置文件过滤器
	fileDialog.SetFilter(storage.NewExtensionFileFilter([]string{".json"}))
	fileDialog.Show()
}

func (v *ImportExportView) handleExport() {
	// 验证输入
	if v.exportPathEntry.Text == "" {
		v.app.showError("导出失败", fmt.Errorf("请选择导出路径"))
		return
	}
	
	// 获取当前用户
	user := v.app.authService.GetCurrentUser()
	if user == nil {
		v.app.showError("导出失败", fmt.Errorf("未找到当前用户"))
		return
	}
	
	// 构建导出选项
	options := &services.ExportOptions{
		Format:      v.getExportFormat(),
		IncludeMood: v.includeMoodCheck.Checked,
		OutputPath:  v.exportPathEntry.Text,
	}
	
	// 处理日期范围
	if v.exportRangeSelect.Selected == "指定日期范围" {
		startDate, err := time.Parse("2006-01-02", v.startDateEntry.Text)
		if err != nil {
			v.app.showError("导出失败", fmt.Errorf("开始日期格式错误"))
			return
		}
		
		endDate, err := time.Parse("2006-01-02", v.endDateEntry.Text)
		if err != nil {
			v.app.showError("导出失败", fmt.Errorf("结束日期格式错误"))
			return
		}
		
		if startDate.After(endDate) {
			v.app.showError("导出失败", fmt.Errorf("开始日期不能晚于结束日期"))
			return
		}
		
		options.DateRange = &services.DateRange{
			StartDate: startDate,
			EndDate:   endDate,
		}
	}
	
	// 显示进度条
	v.progressBar.Show()
	v.statusLabel.SetText("正在导出...")
	v.exportButton.Disable()
	
	// 执行导出
	go func() {
		err := v.app.GetExportService().ExportAllDiaries(user.ID, options)
		
		// 更新UI（需要在主线程中执行）
		v.app.fyneApp.SendNotification(&fyne.Notification{
			Title: "导出完成",
			Content: func() string {
				if err != nil {
					return fmt.Sprintf("导出失败: %v", err)
				}
				return "数据导出成功！"
			}(),
		})
		
		// 重置UI状态
		v.progressBar.Hide()
		v.exportButton.Enable()
		if err != nil {
			v.statusLabel.SetText(fmt.Sprintf("导出失败: %v", err))
		} else {
			v.statusLabel.SetText("导出成功！")
		}
	}()
}

func (v *ImportExportView) handleImport() {
	importPath := strings.TrimSpace(v.importPathEntry.Text)
	if importPath == "" {
		v.app.showError("导入失败", fmt.Errorf("请选择导入文件"))
		return
	}
	
	// 获取导出服务
	exportService := v.app.GetExportService()
	if exportService == nil {
		v.app.showError("导入失败", fmt.Errorf("导出服务不可用"))
		return
	}
	
	// 创建导入选项
	options := &services.ImportOptions{
		FilePath:  importPath,
		Overwrite: v.overwriteCheck.Checked,
	}
	
	// 执行导入
	result, err := exportService.ImportDiaries(options)
	if err != nil {
		v.app.showError("导入失败", err)
		return
	}
	
	// 显示导入结果
	message := fmt.Sprintf("导入完成!\n成功导入: %d 篇日记\n跳过重复: %d 篇日记", 
		result.SuccessCount, result.SkippedCount)
	if result.ErrorCount > 0 {
		message += fmt.Sprintf("\n导入失败: %d 篇日记", result.ErrorCount)
	}
	
	v.app.showInfo("导入完成", message)
}

func (v *ImportExportView) performImport(userID int64) {
	// 显示进度条
	v.progressBar.Show()
	v.statusLabel.SetText("正在导入...")
	v.importButton.Disable()
	
	// 执行导入
	go func() {
		options := &services.ImportOptions{
			FilePath:  v.importPathEntry.Text,
			Overwrite: v.overwriteCheck.Checked,
		}
		result, err := v.app.GetExportService().ImportDiaries(options)
		
		// 更新UI
		v.app.fyneApp.SendNotification(&fyne.Notification{
			Title: "导入完成",
			Content: func() string {
				if err != nil {
					return fmt.Sprintf("导入失败: %v", err)
				}
				return fmt.Sprintf("导入成功！成功 %d 条，跳过 %d 条，错误 %d 条",
					result.SuccessCount, result.SkippedCount, result.ErrorCount)
			}(),
		})
		
		// 重置UI状态
		v.progressBar.Hide()
		v.importButton.Enable()
		if err != nil {
			v.statusLabel.SetText(fmt.Sprintf("导入失败: %v", err))
		} else {
			v.statusLabel.SetText(fmt.Sprintf("导入成功！成功 %d 条，跳过 %d 条，错误 %d 条",
				result.SuccessCount, result.SkippedCount, result.ErrorCount))
		}
	}()
}

func (v *ImportExportView) handleBack() {
	v.app.router.GoBack()
}

// getExportFormat 获取导出格式
func (v *ImportExportView) getExportFormat() services.ExportFormat {
	switch v.exportFormatSelect.Selected {
	case "PDF":
		return services.ExportFormatPDF
	case "Word文档":
		return services.ExportFormatWord
	case "图片":
		return services.ExportFormatImage
	case "JSON数据":
		return services.ExportFormatJSON
	default:
		return services.ExportFormatPDF
	}
}

// OnShow 界面显示时的回调
func (v *ImportExportView) OnShow() {
	v.statusLabel.SetText("请选择导入或导出操作")
}

// OnHide 界面隐藏时的回调
func (v *ImportExportView) OnHide() {
	// 清理资源
}

// Refresh 刷新界面
func (v *ImportExportView) Refresh() {
	// 刷新界面状态
}