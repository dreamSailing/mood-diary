package services

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"mood-diary/internal/models"
)

// DiaryExportData 日记导出数据结构
type DiaryExportData struct {
	Version     string                `json:"version"`
	ExportTime  time.Time             `json:"export_time"`
	TotalCount  int                   `json:"total_count"`
	Diaries     []*DiaryWithMood      `json:"diaries"`
	Metadata    *ExportMetadata       `json:"metadata,omitempty"`
}

// DiaryWithMood 包含心情记录的日记数据
type DiaryWithMood struct {
	*models.DiaryEntry
	MoodRecord *models.MoodRecord `json:"mood_record,omitempty"`
}

// ExportMetadata 导出元数据
type ExportMetadata struct {
	DateRange   *DateRange `json:"date_range,omitempty"`
	IncludeMood bool       `json:"include_mood"`
	ExportBy    string     `json:"export_by,omitempty"`
	Notes       string     `json:"notes,omitempty"`
}

// ImportResult 导入结果
type ImportResult struct {
	TotalCount    int      `json:"total_count"`
	SuccessCount  int      `json:"success_count"`
	FailedCount   int      `json:"failed_count"`
	ErrorCount    int      `json:"error_count"`
	SkippedCount  int      `json:"skipped_count"`
	Errors        []string `json:"errors,omitempty"`
	Warnings      []string `json:"warnings,omitempty"`
}

// exportDiaryToJSON 导出单篇日记为JSON
func (s *ExportService) exportDiaryToJSON(diary *models.DiaryEntry, moodRecord *models.MoodRecord, outputPath string) error {
	// 确保输出目录存在
	if err := s.ensureOutputDir(outputPath); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 创建导出数据
	diaryWithMood := &DiaryWithMood{
		DiaryEntry: diary,
		MoodRecord: moodRecord,
	}

	exportData := &DiaryExportData{
		Version:    "1.0",
		ExportTime: time.Now(),
		TotalCount: 1,
		Diaries:    []*DiaryWithMood{diaryWithMood},
		Metadata: &ExportMetadata{
			IncludeMood: moodRecord != nil,
			ExportBy:    "心语日记",
		},
	}

	// 序列化为JSON
	jsonData, err := json.MarshalIndent(exportData, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化JSON失败: %w", err)
	}

	// 写入文件
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建JSON文件失败: %w", err)
	}
	defer file.Close()

	_, err = file.Write(jsonData)
	if err != nil {
		return fmt.Errorf("写入JSON文件失败: %w", err)
	}

	return nil
}

// exportDiariesToJSON 导出多篇日记为JSON
func (s *ExportService) exportDiariesToJSON(diaries []*models.DiaryEntry, outputPath string, includeMood bool, options *ExportOptions) error {
	// 确保输出目录存在
	if err := s.ensureOutputDir(outputPath); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 构建导出数据
	diariesWithMood := make([]*DiaryWithMood, 0, len(diaries))
	for _, diary := range diaries {
		diaryWithMood := &DiaryWithMood{
			DiaryEntry: diary,
		}

		// 获取心情记录
		if includeMood {
			moodRecords, _ := s.moodDAO.GetByDiaryID(diary.ID)
			if len(moodRecords) > 0 {
				diaryWithMood.MoodRecord = moodRecords[0] // 取第一个心情记录
			}
		}

		diariesWithMood = append(diariesWithMood, diaryWithMood)
	}

	// 创建元数据
	metadata := &ExportMetadata{
		IncludeMood: includeMood,
		ExportBy:    "心语日记",
	}

	if options != nil {
		metadata.DateRange = options.DateRange
		metadata.Notes = options.Notes
	}

	exportData := &DiaryExportData{
		Version:    "1.0",
		ExportTime: time.Now(),
		TotalCount: len(diaries),
		Diaries:    diariesWithMood,
		Metadata:   metadata,
	}

	// 序列化为JSON
	jsonData, err := json.MarshalIndent(exportData, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化JSON失败: %w", err)
	}

	// 写入文件
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建JSON文件失败: %w", err)
	}
	defer file.Close()

	_, err = file.Write(jsonData)
	if err != nil {
		return fmt.Errorf("写入JSON文件失败: %w", err)
	}

	return nil
}

// importDiariesFromJSON 从JSON文件导入日记
func importDiariesFromJSON(diaryDAO *models.DiaryDAO, moodDAO *models.MoodDAO, filePath string, overwrite bool) (*ImportResult, error) {
	// 读取JSON文件
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开JSON文件失败: %w", err)
	}
	defer file.Close()

	// 解析JSON数据
	var exportData DiaryExportData
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&exportData); err != nil {
		return nil, fmt.Errorf("解析JSON文件失败: %w", err)
	}

	// 验证数据格式
	if err := validateJSONFile(&exportData); err != nil {
		return nil, fmt.Errorf("数据格式验证失败: %v", err)
	}

	if len(exportData.Diaries) == 0 {
		return &ImportResult{
			TotalCount: 0,
		}, nil
	}

	// 开始导入
	result := &ImportResult{
		TotalCount: len(exportData.Diaries),
	}

	for _, diaryData := range exportData.Diaries {
		err := importSingleDiary(diaryDAO, moodDAO, diaryData, overwrite)
		if err != nil {
			result.ErrorCount++
			continue
		}
		result.SuccessCount++
	}

	result.SkippedCount = result.TotalCount - result.SuccessCount - result.ErrorCount

	return result, nil
}

// importSingleDiary 导入单篇日记
func importSingleDiary(diaryDAO *models.DiaryDAO, moodDAO *models.MoodDAO, diaryData *DiaryWithMood, overwrite bool) error {
	diary := diaryData.DiaryEntry
	if diary == nil {
		return fmt.Errorf("日记数据为空")
	}

	// 验证必要字段
	if diary.Title == "" {
		return fmt.Errorf("日记标题不能为空")
	}
	if diary.Content == "" {
		return fmt.Errorf("日记内容不能为空")
	}

	// 检查是否已存在相同标题和创建时间的日记
	existingDiary, err := diaryDAO.GetByTitleAndDate(diary.UserID, diary.Title, diary.CreatedAt)
	if err == nil && existingDiary != nil {
		if !overwrite {
			return nil // 跳过已存在的日记
		}
		// 覆盖现有日记
		diary.ID = existingDiary.ID
		if err := diaryDAO.Update(diary); err != nil {
			return fmt.Errorf("更新日记失败: %w", err)
		}
	} else {
		// 创建新日记
		diary.ID = 0 // 重置ID
		if err := diaryDAO.Create(diary); err != nil {
			return fmt.Errorf("创建日记失败: %w", err)
		}
	}

	// 导入心情记录
	if diaryData.MoodRecord != nil {
		moodRecord := diaryData.MoodRecord
		moodRecord.ID = 0 // 重置ID
		moodRecord.DiaryID = diary.ID
		// MoodRecord doesn't have UserID field, it's linked via DiaryID

		// 检查是否已存在心情记录
		existingMoods, err := moodDAO.GetByDiaryID(diary.ID)
		if err == nil && len(existingMoods) > 0 {
			// 更新现有心情记录
			moodRecord.ID = existingMoods[0].ID
			if err := moodDAO.Update(moodRecord); err != nil {
				return fmt.Errorf("更新心情记录失败: %w", err)
			}
		} else {
			// 创建新心情记录
			if err := moodDAO.Create(moodRecord); err != nil {
				return fmt.Errorf("创建心情记录失败: %w", err)
			}
		}
	}

	return nil
}

// validateJSONFile 验证JSON文件格式
func validateJSONFile(exportData *DiaryExportData) error {
	if exportData.Version == "" {
		return fmt.Errorf("缺少版本信息")
	}

	if len(exportData.Diaries) == 0 {
		return fmt.Errorf("没有找到日记数据")
	}

	// 验证每篇日记的基本字段
	for i, diaryData := range exportData.Diaries {
		if diaryData.DiaryEntry == nil {
			return fmt.Errorf("第%d篇日记数据为空", i+1)
		}
		if diaryData.DiaryEntry.Title == "" {
			return fmt.Errorf("第%d篇日记标题为空", i+1)
		}
		if diaryData.DiaryEntry.Content == "" {
			return fmt.Errorf("第%d篇日记内容为空", i+1)
		}
	}

	return nil
}