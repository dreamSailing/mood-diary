package services

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
	"mood-diary/internal/models"
)

// ImageFormat 图片格式
type ImageFormat string

const (
	ImageFormatPNG  ImageFormat = "png"
	ImageFormatJPEG ImageFormat = "jpeg"
)

// exportDiaryToImage 导出单篇日记为图片
func (s *ExportService) exportDiaryToImage(diary *models.DiaryEntry, moodRecord *models.MoodRecord, outputPath string, format ImageFormat) error {
	// 确保输出目录存在
	if err := s.ensureOutputDir(outputPath); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 创建图片画布
	width, height := 800, 1000
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// 设置背景色
	bgColor := s.getMoodBackgroundColor(moodRecord)
	draw.Draw(img, img.Bounds(), &image.Uniform{bgColor}, image.Point{}, draw.Src)

	// 设置字体
	face := basicfont.Face7x13

	// 当前绘制位置
	y := 50

	// 绘制标题
	y = s.drawText(img, diary.Title, 50, y, color.RGBA{0, 0, 0, 255}, face, true)
	y += 30

	// 绘制日期
	dateText := fmt.Sprintf("创建时间: %s", diary.CreatedAt.Format("2006年01月02日 15:04"))
	y = s.drawText(img, dateText, 50, y, color.RGBA{100, 100, 100, 255}, face, false)
	y += 20

	if !diary.UpdatedAt.Equal(diary.CreatedAt) {
		updateText := fmt.Sprintf("更新时间: %s", diary.UpdatedAt.Format("2006年01月02日 15:04"))
		y = s.drawText(img, updateText, 50, y, color.RGBA{100, 100, 100, 255}, face, false)
		y += 20
	}

	// 绘制心情信息
	if moodRecord != nil {
		y += 20
		y = s.drawText(img, "心情记录", 50, y, color.RGBA{0, 0, 0, 255}, face, true)
		y += 20
		moodText := s.getMoodDisplayText(moodRecord)
		moodColor := s.getMoodTextColor(moodRecord.MoodType)
		y = s.drawText(img, moodText, 50, y, moodColor, face, false)
		y += 30
	}

	// 绘制内容标题
	y += 20
	y = s.drawText(img, "日记内容", 50, y, color.RGBA{0, 0, 0, 255}, face, true)
	y += 20

	// 绘制内容
	lines := strings.Split(diary.Content, "\n")
	for _, line := range lines {
		if line == "" {
			y += 15
			continue
		}
		// 处理长行文本换行
		wrappedLines := s.wrapText(line, 90) // 每行约90个字符
		for _, wrappedLine := range wrappedLines {
			y = s.drawText(img, wrappedLine, 50, y, color.RGBA{0, 0, 0, 255}, face, false)
			y += 15
		}
	}

	// 绘制页脚
	y = height - 50
	footerText := fmt.Sprintf("导出时间: %s | 心语日记", time.Now().Format("2006年01月02日 15:04"))
	s.drawText(img, footerText, 50, y, color.RGBA{150, 150, 150, 255}, face, false)

	// 保存图片文件
	return s.saveImage(img, outputPath, format)
}

// exportDiariesToImage 导出多篇日记为图片（生成多个图片文件）
func (s *ExportService) exportDiariesToImage(diaries []*models.DiaryEntry, outputDir string, format ImageFormat, includeMood bool) error {
	// 确保输出目录存在
	if err := s.ensureOutputDir(outputDir); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 为每篇日记生成单独的图片
	for i, diary := range diaries {
		// 获取心情记录
		var moodRecord *models.MoodRecord
		if includeMood {
			moodRecords, _ := s.moodDAO.GetByDiaryID(diary.ID)
			if len(moodRecords) > 0 {
				moodRecord = moodRecords[0]
			}
		}
		_ = moodRecord // 避免未使用变量警告

		// 生成文件名
		filename := fmt.Sprintf("%03d_%s.%s", i+1, s.sanitizeFilename(diary.Title), string(format))
		outputPath := filepath.Join(outputDir, filename)

		// 导出单篇日记
		if err := s.exportDiaryToImage(diary, moodRecord, outputPath, format); err != nil {
			return fmt.Errorf("导出第%d篇日记失败: %w", i+1, err)
		}
	}

	return nil
}

// drawText 在图片上绘制文本
func (s *ExportService) drawText(img *image.RGBA, text string, x, y int, textColor color.RGBA, face font.Face, bold bool) int {
	d := &font.Drawer{
		Dst:  img,
		Src:  &image.Uniform{textColor},
		Face: face,
		Dot:  fixed.Point26_6{X: fixed.I(x), Y: fixed.I(y)},
	}

	// 如果是粗体，绘制多次以模拟粗体效果
	if bold {
		d.DrawString(text)
		d.Dot.X += fixed.I(1)
		d.DrawString(text)
		d.Dot.X -= fixed.I(1)
		d.Dot.Y += fixed.I(1)
		d.DrawString(text)
	} else {
		d.DrawString(text)
	}

	return y + 15 // 返回下一行的Y坐标
}

// wrapText 文本换行处理
func (s *ExportService) wrapText(text string, maxWidth int) []string {
	if len(text) <= maxWidth {
		return []string{text}
	}

	var lines []string
	words := strings.Fields(text)
	currentLine := ""

	for _, word := range words {
		testLine := currentLine
		if testLine != "" {
			testLine += " "
		}
		testLine += word

		if len(testLine) > maxWidth {
			if currentLine != "" {
				lines = append(lines, currentLine)
				currentLine = word
			} else {
				// 单词太长，强制换行
				lines = append(lines, word)
			}
		} else {
			currentLine = testLine
		}
	}

	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return lines
}

// getMoodBackgroundColor 根据心情获取背景色
func (s *ExportService) getMoodBackgroundColor(moodRecord *models.MoodRecord) color.RGBA {
	if moodRecord == nil {
		return color.RGBA{255, 255, 255, 255} // 白色
	}

	switch moodRecord.MoodType {
	case models.MoodHappy:
		return color.RGBA{255, 248, 220, 255} // 浅黄色
	case models.MoodSad:
		return color.RGBA{230, 244, 255, 255} // 浅蓝色
	case models.MoodAngry:
		return color.RGBA{255, 235, 238, 255} // 浅红色
	case models.MoodAnxious:
		return color.RGBA{255, 243, 224, 255} // 浅橙色
	case models.MoodCalm:
		return color.RGBA{240, 255, 240, 255} // 浅绿色
	case models.MoodExcited:
		return color.RGBA{248, 240, 255, 255} // 浅紫色
	case models.MoodNeutral:
		return color.RGBA{248, 248, 248, 255} // 浅灰色
	default:
		return color.RGBA{255, 255, 255, 255} // 白色
	}
}

// getMoodTextColor 根据心情获取文本颜色
func (s *ExportService) getMoodTextColor(moodType models.MoodType) color.RGBA {
	switch moodType {
	case models.MoodHappy:
		return color.RGBA{255, 193, 7, 255} // 黄色
	case models.MoodSad:
		return color.RGBA{54, 162, 235, 255} // 蓝色
	case models.MoodAngry:
		return color.RGBA{255, 99, 132, 255} // 红色
	case models.MoodAnxious:
		return color.RGBA{255, 159, 64, 255} // 橙色
	case models.MoodCalm:
		return color.RGBA{75, 192, 192, 255} // 青色
	case models.MoodExcited:
		return color.RGBA{153, 102, 255, 255} // 紫色
	case models.MoodNeutral:
		return color.RGBA{128, 128, 128, 255} // 灰色
	default:
		return color.RGBA{0, 0, 0, 255} // 黑色
	}
}

// saveImage 保存图片文件
func (s *ExportService) saveImage(img image.Image, outputPath string, format ImageFormat) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建图片文件失败: %w", err)
	}
	defer file.Close()

	switch format {
	case ImageFormatPNG:
		return png.Encode(file, img)
	case ImageFormatJPEG:
		return jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	default:
		return fmt.Errorf("不支持的图片格式: %s", format)
	}
}

// sanitizeFilename 清理文件名中的非法字符
func (s *ExportService) sanitizeFilename(filename string) string {
	// 替换非法字符
	invalidChars := []string{"<", ">", ":", "\"", "/", "\\", "|", "?", "*"}
	for _, char := range invalidChars {
		filename = strings.ReplaceAll(filename, char, "_")
	}
	// 限制长度
	if len(filename) > 50 {
		filename = filename[:50]
	}
	return filename
}