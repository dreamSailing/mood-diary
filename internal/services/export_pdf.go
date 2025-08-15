package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
	"mood-diary/internal/models"
)

// exportDiaryToPDF 导出单篇日记为PDF
func (s *ExportService) exportDiaryToPDF(diary *models.DiaryEntry, moodRecord *models.MoodRecord, outputPath string) error {
	// 确保输出目录存在
	if err := s.ensureOutputDir(outputPath); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 创建PDF文档
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// 添加中文字体支持
	pdf.AddUTF8Font("simhei", "", "simhei.ttf")
	pdf.SetFont("simhei", "", 16)

	// 添加标题
	pdf.SetFont("simhei", "B", 20)
	pdf.CellFormat(0, 15, diary.Title, "0", 1, "C", false, 0, "")
	pdf.Ln(5)

	// 添加日期
	pdf.SetFont("simhei", "", 12)
	pdf.CellFormat(0, 8, fmt.Sprintf("创建时间: %s", diary.CreatedAt.Format("2006年01月02日 15:04")), "0", 1, "L", false, 0, "")
	if !diary.UpdatedAt.Equal(diary.CreatedAt) {
		pdf.CellFormat(0, 8, fmt.Sprintf("更新时间: %s", diary.UpdatedAt.Format("2006年01月02日 15:04")), "0", 1, "L", false, 0, "")
	}
	pdf.Ln(5)

	// 添加心情信息
	if moodRecord != nil {
		moodText := s.getMoodDisplayText(moodRecord)
		pdf.SetFont("simhei", "B", 14)
		pdf.CellFormat(0, 10, "心情记录", "0", 1, "L", false, 0, "")
		pdf.SetFont("simhei", "", 12)
		pdf.CellFormat(0, 8, moodText, "0", 1, "L", false, 0, "")
		pdf.Ln(5)
	}

	// 添加内容
	pdf.SetFont("simhei", "B", 14)
	pdf.CellFormat(0, 10, "日记内容", "0", 1, "L", false, 0, "")
	pdf.SetFont("simhei", "", 12)

	// 处理多行文本
	lines := strings.Split(diary.Content, "\n")
	for _, line := range lines {
		if line == "" {
			pdf.Ln(4)
			continue
		}
		// 处理长行文本换行
		if pdf.GetStringWidth(line) > 180 {
			words := strings.Fields(line)
			currentLine := ""
			for _, word := range words {
				testLine := currentLine
				if testLine != "" {
					testLine += " "
				}
				testLine += word
				if pdf.GetStringWidth(testLine) > 180 {
					if currentLine != "" {
						pdf.CellFormat(0, 6, currentLine, "0", 1, "L", false, 0, "")
						currentLine = word
					} else {
						pdf.CellFormat(0, 6, word, "0", 1, "L", false, 0, "")
					}
				} else {
					currentLine = testLine
				}
			}
			if currentLine != "" {
				pdf.CellFormat(0, 6, currentLine, "0", 1, "L", false, 0, "")
			}
		} else {
			pdf.CellFormat(0, 6, line, "0", 1, "L", false, 0, "")
		}
	}

	// 添加页脚
	pdf.SetY(-15)
	pdf.SetFont("simhei", "I", 8)
	pdf.CellFormat(0, 10, fmt.Sprintf("导出时间: %s | 心语日记", time.Now().Format("2006年01月02日 15:04")), "0", 0, "C", false, 0, "")

	// 保存PDF文件
	return pdf.OutputFileAndClose(outputPath)
}

// exportDiariesToPDF 导出多篇日记为PDF
func (s *ExportService) exportDiariesToPDF(diaries []*models.DiaryEntry, outputPath string, includeMood bool) error {
	// 确保输出目录存在
	if err := s.ensureOutputDir(outputPath); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 创建PDF文档
	pdf := gofpdf.New("P", "mm", "A4", "")

	// 添加中文字体支持
	pdf.AddUTF8Font("simhei", "", "simhei.ttf")

	// 添加封面页
	pdf.AddPage()
	pdf.SetFont("simhei", "B", 24)
	pdf.SetY(80)
	pdf.CellFormat(0, 20, "心语日记合集", "0", 1, "C", false, 0, "")
	pdf.SetFont("simhei", "", 16)
	pdf.CellFormat(0, 15, fmt.Sprintf("共 %d 篇日记", len(diaries)), "0", 1, "C", false, 0, "")
	pdf.CellFormat(0, 15, fmt.Sprintf("导出时间: %s", time.Now().Format("2006年01月02日")), "0", 1, "C", false, 0, "")

	// 为每篇日记添加页面
	for i, diary := range diaries {
		pdf.AddPage()

		// 获取心情记录
		var moodRecord *models.MoodRecord
		if includeMood {
			moodRecords, _ := s.moodDAO.GetByDiaryID(diary.ID)
			if len(moodRecords) > 0 {
				moodRecord = moodRecords[0]
			}
		}
		_ = moodRecord // 避免未使用变量警告

		// 添加日记标题
		pdf.SetFont("simhei", "B", 18)
		pdf.CellFormat(0, 12, fmt.Sprintf("%d. %s", i+1, diary.Title), "0", 1, "L", false, 0, "")
		pdf.Ln(3)

		// 添加日期
		pdf.SetFont("simhei", "", 10)
		pdf.CellFormat(0, 6, fmt.Sprintf("创建时间: %s", diary.CreatedAt.Format("2006年01月02日 15:04")), "0", 1, "L", false, 0, "")
		pdf.Ln(3)

		// 添加心情信息
		if moodRecord != nil {
			moodText := s.getMoodDisplayText(moodRecord)
			pdf.SetFont("simhei", "B", 12)
			pdf.CellFormat(0, 8, "心情: ", "0", 0, "L", false, 0, "")
			pdf.SetFont("simhei", "", 12)
			pdf.CellFormat(0, 8, moodText, "0", 1, "L", false, 0, "")
			pdf.Ln(3)
		}

		// 添加内容
		pdf.SetFont("simhei", "", 11)
		lines := strings.Split(diary.Content, "\n")
		for _, line := range lines {
			if line == "" {
				pdf.Ln(3)
				continue
			}
			// 处理长行文本换行
			if pdf.GetStringWidth(line) > 180 {
				words := strings.Fields(line)
				currentLine := ""
				for _, word := range words {
					testLine := currentLine
					if testLine != "" {
						testLine += " "
					}
					testLine += word
					if pdf.GetStringWidth(testLine) > 180 {
						if currentLine != "" {
							pdf.CellFormat(0, 5, currentLine, "0", 1, "L", false, 0, "")
							currentLine = word
						} else {
							pdf.CellFormat(0, 5, word, "0", 1, "L", false, 0, "")
						}
					} else {
						currentLine = testLine
					}
				}
				if currentLine != "" {
					pdf.CellFormat(0, 5, currentLine, "0", 1, "L", false, 0, "")
				}
			} else {
				pdf.CellFormat(0, 5, line, "0", 1, "L", false, 0, "")
			}
		}

		// 添加分隔线
		if i < len(diaries)-1 {
			pdf.Ln(5)
			pdf.Line(20, pdf.GetY(), 190, pdf.GetY())
		}
	}

	// 保存PDF文件
	return pdf.OutputFileAndClose(outputPath)
}

// getMoodDisplayText 获取心情显示文本
func (s *ExportService) getMoodDisplayText(moodRecord *models.MoodRecord) string {
	moodName := s.getMoodName(moodRecord.MoodType)
	intensityText := s.getIntensityText(moodRecord.MoodIntensity)
	return fmt.Sprintf("%s (%s)", moodName, intensityText)
}

// getMoodName 获取心情名称
func (s *ExportService) getMoodName(moodType models.MoodType) string {
	switch moodType {
	case models.MoodHappy:
		return "快乐"
	case models.MoodSad:
		return "悲伤"
	case models.MoodAngry:
		return "愤怒"
	case models.MoodAnxious:
		return "焦虑"
	case models.MoodCalm:
		return "平静"
	case models.MoodExcited:
		return "兴奋"
	case models.MoodNeutral:
		return "中性"
	default:
		return string(moodType)
	}
}

// getIntensityText 获取强度文本
func (s *ExportService) getIntensityText(intensity int) string {
	switch {
	case intensity <= 2:
		return "轻微"
	case intensity <= 4:
		return "较轻"
	case intensity <= 6:
		return "中等"
	case intensity <= 8:
		return "较强"
	default:
		return "强烈"
	}
}