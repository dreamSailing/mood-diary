package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mood-diary/internal/models"
)

// ExportFormat 导出格式
type ExportFormat string

const (
	ExportFormatPDF   ExportFormat = "pdf"
	ExportFormatWord  ExportFormat = "word"
	ExportFormatImage ExportFormat = "image"
	ExportFormatJSON  ExportFormat = "json"
)

// ExportService 导出服务
type ExportService struct {
	diaryDAO *models.DiaryDAO
	moodDAO  *models.MoodDAO
}

// ExportOptions 导出选项
type ExportOptions struct {
	Format      ExportFormat `json:"format"`
	IncludeMood bool         `json:"include_mood"`
	DateRange   *DateRange   `json:"date_range,omitempty"`
	OutputPath  string       `json:"output_path"`
	Notes       string       `json:"notes,omitempty"`
}

// ImportOptions 导入选项
type ImportOptions struct {
	FilePath  string // 导入文件路径
	Overwrite bool   // 是否覆盖重复数据
}

// DateRange 日期范围
type DateRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// NewExportService 创建导出服务实例
func NewExportService(diaryDAO *models.DiaryDAO, moodDAO *models.MoodDAO) *ExportService {
	return &ExportService{
		diaryDAO: diaryDAO,
		moodDAO:  moodDAO,
	}
}

// ExportSingleDiary 导出单篇日记
func (s *ExportService) ExportSingleDiary(diaryID int64, options *ExportOptions) error {
	// 获取日记
	diary, err := s.diaryDAO.GetByID(diaryID)
	if err != nil {
		return fmt.Errorf("获取日记失败: %w", err)
	}

	// 获取心情记录
	var moodRecord *models.MoodRecord
	if options.IncludeMood {
		moodRecords, _ := s.moodDAO.GetByDiaryID(diary.ID)
		if len(moodRecords) > 0 {
			moodRecord = moodRecords[0]
		}
	}
	_ = moodRecord // 避免未使用变量警告

	// 生成输出文件路径
	outputPath := s.generateSingleDiaryFilename(diary, options)
	if options.OutputPath != "" {
		outputPath = options.OutputPath
	}

	// 根据格式导出
	switch options.Format {
	case ExportFormatPDF:
		return s.exportDiaryToPDF(diary, moodRecord, outputPath)
	case ExportFormatWord:
		return s.exportDiaryToWord(diary, moodRecord, outputPath)
	case ExportFormatImage:
		return s.exportDiaryToImage(diary, moodRecord, outputPath, ImageFormatPNG)
	case ExportFormatJSON:
		return s.exportDiaryToJSON(diary, moodRecord, outputPath)
	default:
		return fmt.Errorf("不支持的导出格式: %s", options.Format)
	}
}

// ExportAllDiaries 导出所有日记
func (s *ExportService) ExportAllDiaries(userID int64, options *ExportOptions) error {
	// 获取日记列表
	var diaries []*models.DiaryEntry
	var err error

	if options.DateRange != nil {
		diaries, err = s.diaryDAO.GetByDateRange(userID, options.DateRange.StartDate, options.DateRange.EndDate)
	} else {
		diaries, err = s.diaryDAO.GetByUserID(userID)
	}

	if err != nil {
		return fmt.Errorf("获取日记列表失败: %w", err)
	}

	if len(diaries) == 0 {
		return fmt.Errorf("没有找到要导出的日记")
	}

	// 生成输出文件路径
	outputPath := s.generateBatchFilename(userID, options)
	if options.OutputPath != "" {
		outputPath = options.OutputPath
	}

	// 根据格式导出
	switch options.Format {
	case ExportFormatPDF:
		return s.exportDiariesToPDF(diaries, outputPath, options.IncludeMood)
	case ExportFormatWord:
		return s.exportDiariesToWord(diaries, outputPath, options.IncludeMood)
	case ExportFormatImage:
		// 图片格式导出到目录
		outputDir := strings.TrimSuffix(outputPath, filepath.Ext(outputPath))
		return s.exportDiariesToImage(diaries, outputDir, ImageFormatPNG, options.IncludeMood)
	case ExportFormatJSON:
		return s.exportDiariesToJSON(diaries, outputPath, options.IncludeMood, options)
	default:
		return fmt.Errorf("不支持的导出格式: %s", options.Format)
	}
}

// ImportDiaries 导入日记数据
func (s *ExportService) ImportDiaries(options *ImportOptions) (*ImportResult, error) {
	return importDiariesFromJSON(s.diaryDAO, s.moodDAO, options.FilePath, options.Overwrite)
}

// GetSupportedFormats 获取支持的导出格式
func (s *ExportService) GetSupportedFormats() []ExportFormat {
	return []ExportFormat{
		ExportFormatPDF,
		ExportFormatWord,
		ExportFormatImage,
		ExportFormatJSON,
	}
}

// GetFormatDisplayName 获取格式显示名称
func (s *ExportService) GetFormatDisplayName(format ExportFormat) string {
	switch format {
	case ExportFormatPDF:
		return "PDF文档"
	case ExportFormatWord:
		return "Word文档"
	case ExportFormatImage:
		return "图片"
	case ExportFormatJSON:
		return "JSON数据"
	default:
		return string(format)
	}
}

// generateSingleDiaryFilename 生成单篇日记文件名
func (s *ExportService) generateSingleDiaryFilename(diary *models.DiaryEntry, options *ExportOptions) string {
	timestamp := diary.CreatedAt.Format("20060102")
	safeTitle := s.sanitizeFilename(diary.Title)
	if len(safeTitle) > 30 {
		safeTitle = safeTitle[:30]
	}
	return fmt.Sprintf("%s_%s.%s", timestamp, safeTitle, s.getFileExtension(options.Format))
}

// generateBatchFilename 生成批量导出文件名
func (s *ExportService) generateBatchFilename(userID int64, options *ExportOptions) string {
	timestamp := time.Now().Format("20060102_150405")
	dateRangeStr := ""
	if options.DateRange != nil {
		startStr := options.DateRange.StartDate.Format("20060102")
		endStr := options.DateRange.EndDate.Format("20060102")
		dateRangeStr = fmt.Sprintf("_%s_%s", startStr, endStr)
	}
	return fmt.Sprintf("diary_export_%d%s_%s.%s", userID, dateRangeStr, timestamp, s.getFileExtension(options.Format))
}

// getFileExtension 获取文件扩展名
func (s *ExportService) getFileExtension(format ExportFormat) string {
	switch format {
	case ExportFormatPDF:
		return "pdf"
	case ExportFormatWord:
		return "docx"
	case ExportFormatImage:
		return "png"
	case ExportFormatJSON:
		return "json"
	default:
		return "txt"
	}
}

// ensureOutputDir 确保输出目录存在
func (s *ExportService) ensureOutputDir(outputPath string) error {
	dir := filepath.Dir(outputPath)
	return os.MkdirAll(dir, 0755)
}