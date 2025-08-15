package services

import (
	"fmt"
	"strings"
	"time"

	"baliance.com/gooxml/color"
	"baliance.com/gooxml/document"
	"baliance.com/gooxml/schema/soo/wml"
	"mood-diary/internal/models"
)

// exportDiaryToWord 导出单篇日记为Word文档
func (s *ExportService) exportDiaryToWord(diary *models.DiaryEntry, moodRecord *models.MoodRecord, outputPath string) error {
	// 确保输出目录存在
	if err := s.ensureOutputDir(outputPath); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 创建Word文档
	doc := document.New()

	// 添加标题
	titlePara := doc.AddParagraph()
	titleRun := titlePara.AddRun()
	titleRun.AddText(diary.Title)
	titleRun.Properties().SetBold(true)
	titleRun.Properties().SetSize(16)
	titlePara.Properties().SetAlignment(wml.ST_JcCenter)

	// 添加空行
	doc.AddParagraph()

	// 添加日期信息
	datePara := doc.AddParagraph()
	dateRun := datePara.AddRun()
	dateRun.AddText(fmt.Sprintf("创建时间: %s", diary.CreatedAt.Format("2006年01月02日 15:04")))
	dateRun.Properties().SetSize(10)
	dateRun.Properties().SetColor(color.Gray)

	if !diary.UpdatedAt.Equal(diary.CreatedAt) {
		updatePara := doc.AddParagraph()
		updateRun := updatePara.AddRun()
		updateRun.AddText(fmt.Sprintf("更新时间: %s", diary.UpdatedAt.Format("2006年01月02日 15:04")))
		updateRun.Properties().SetSize(10)
		updateRun.Properties().SetColor(color.Gray)
	}

	// 添加空行
	doc.AddParagraph()

	// 添加心情信息
	if moodRecord != nil {
		moodHeaderPara := doc.AddParagraph()
		moodHeaderRun := moodHeaderPara.AddRun()
		moodHeaderRun.AddText("心情记录")
		moodHeaderRun.Properties().SetBold(true)
		moodHeaderRun.Properties().SetSize(14)

		moodPara := doc.AddParagraph()
		moodRun := moodPara.AddRun()
		moodText := s.getMoodDisplayText(moodRecord)
		moodRun.AddText(moodText)
		moodRun.Properties().SetSize(12)
		// 根据心情类型设置颜色
		moodColor := s.getMoodColor(moodRecord.MoodType)
		moodRun.Properties().SetColor(moodColor)

		// 添加空行
		doc.AddParagraph()
	}

	// 添加内容标题
	contentHeaderPara := doc.AddParagraph()
	contentHeaderRun := contentHeaderPara.AddRun()
	contentHeaderRun.AddText("日记内容")
	contentHeaderRun.Properties().SetBold(true)
	contentHeaderRun.Properties().SetSize(14)

	// 添加内容
	lines := strings.Split(diary.Content, "\n")
	for _, line := range lines {
		contentPara := doc.AddParagraph()
		if line == "" {
			// 空行
			continue
		}
		contentRun := contentPara.AddRun()
		contentRun.AddText(line)
		contentRun.Properties().SetSize(12)
	}

	// 添加页脚
	doc.AddParagraph()
	footerPara := doc.AddParagraph()
	footerRun := footerPara.AddRun()
	footerRun.AddText(fmt.Sprintf("导出时间: %s | 心语日记", time.Now().Format("2006年01月02日 15:04")))
	footerRun.Properties().SetSize(8)
	footerRun.Properties().SetColor(color.Gray)
	footerPara.Properties().SetAlignment(wml.ST_JcCenter)

	// 保存Word文档
	return doc.SaveToFile(outputPath)
}

// exportDiariesToWord 导出多篇日记为Word文档
func (s *ExportService) exportDiariesToWord(diaries []*models.DiaryEntry, outputPath string, includeMood bool) error {
	// 确保输出目录存在
	if err := s.ensureOutputDir(outputPath); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 创建Word文档
	doc := document.New()

	// 添加封面
	titlePara := doc.AddParagraph()
	titleRun := titlePara.AddRun()
	titleRun.AddText("心语日记合集")
	titleRun.Properties().SetBold(true)
	titleRun.Properties().SetSize(24)
	titlePara.Properties().SetAlignment(wml.ST_JcCenter)

	subtitlePara := doc.AddParagraph()
	subtitleRun := subtitlePara.AddRun()
	subtitleRun.AddText(fmt.Sprintf("共 %d 篇日记", len(diaries)))
	subtitleRun.Properties().SetSize(16)
	subtitlePara.Properties().SetAlignment(wml.ST_JcCenter)

	datePara := doc.AddParagraph()
	dateRun := datePara.AddRun()
	dateRun.AddText(fmt.Sprintf("导出时间: %s", time.Now().Format("2006年01月02日")))
	dateRun.Properties().SetSize(12)
	dateRun.Properties().SetColor(color.Gray)
	datePara.Properties().SetAlignment(wml.ST_JcCenter)

	// 添加分页符
	doc.AddParagraph().AddRun().AddBreak()

	// 为每篇日记添加内容
	for i, diary := range diaries {
		// 获取心情记录
		var moodRecord *models.MoodRecord
		if includeMood {
			moodRecords, _ := s.moodDAO.GetByDiaryID(diary.ID)
			if len(moodRecords) > 0 {
				moodRecord = moodRecords[0]
			}
		}

		// 添加日记标题
		diaryTitlePara := doc.AddParagraph()
		diaryTitleRun := diaryTitlePara.AddRun()
		diaryTitleRun.AddText(fmt.Sprintf("%d. %s", i+1, diary.Title))
		diaryTitleRun.Properties().SetBold(true)
		diaryTitleRun.Properties().SetSize(16)

		// 添加日期
		diaryDatePara := doc.AddParagraph()
		diaryDateRun := diaryDatePara.AddRun()
		diaryDateRun.AddText(fmt.Sprintf("创建时间: %s", diary.CreatedAt.Format("2006年01月02日 15:04")))
		diaryDateRun.Properties().SetSize(10)
		diaryDateRun.Properties().SetColor(color.Gray)

		// 添加心情信息
		if moodRecord != nil {
			moodPara := doc.AddParagraph()
			moodLabelRun := moodPara.AddRun()
			moodLabelRun.AddText("心情: ")
			moodLabelRun.Properties().SetBold(true)
			moodLabelRun.Properties().SetSize(12)

			moodValueRun := moodPara.AddRun()
			moodText := s.getMoodDisplayText(moodRecord)
			moodValueRun.AddText(moodText)
			moodValueRun.Properties().SetSize(12)
			moodColor := s.getMoodColor(moodRecord.MoodType)
			moodValueRun.Properties().SetColor(moodColor)
		}

		// 添加空行
		doc.AddParagraph()

		// 添加内容
		lines := strings.Split(diary.Content, "\n")
		for _, line := range lines {
			contentPara := doc.AddParagraph()
			if line == "" {
				// 空行
				continue
			}
			contentRun := contentPara.AddRun()
			contentRun.AddText(line)
			contentRun.Properties().SetSize(11)
		}

		// 添加分隔线
		if i < len(diaries)-1 {
			separatorPara := doc.AddParagraph()
			separatorPara.Properties().SetAlignment(wml.ST_JcCenter)
			separatorRun := separatorPara.AddRun()
			separatorRun.AddText("────────────────────────────────")
			separatorRun.Properties().SetColor(color.LightGray)
			doc.AddParagraph()
		}
	}

	// 保存Word文档
	return doc.SaveToFile(outputPath)
}

// getMoodColor 根据心情类型获取颜色
func (s *ExportService) getMoodColor(moodType models.MoodType) color.Color {
	switch moodType {
	case models.MoodHappy:
		return color.RGB(255, 193, 7) // 黄色
	case models.MoodSad:
		return color.RGB(54, 162, 235) // 蓝色
	case models.MoodAngry:
		return color.RGB(255, 99, 132) // 红色
	case models.MoodAnxious:
		return color.RGB(255, 159, 64) // 橙色
	case models.MoodCalm:
		return color.RGB(75, 192, 192) // 青色
	case models.MoodExcited:
		return color.RGB(153, 102, 255) // 紫色
	case models.MoodNeutral:
		return color.RGB(128, 128, 128) // 灰色
	default:
		return color.Black
	}
}