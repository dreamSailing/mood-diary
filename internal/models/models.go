package models

import (
	"fmt"
	"time"
)

// User 用户模型
type User struct {
	ID           int64     `json:"id" db:"id"`
	PasswordHash string    `json:"-" db:"password_hash"` // 不在JSON中暴露密码哈希
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// DiaryEntry 日记条目模型
type DiaryEntry struct {
	ID          int64     `json:"id" db:"id"`
	UserID      int64     `json:"user_id" db:"user_id"`
	Title       string    `json:"title" db:"title"`
	Content     string    `json:"content" db:"content"`
	MoodType    string    `json:"mood_type" db:"mood_type"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	IsEncrypted bool      `json:"is_encrypted" db:"is_encrypted"`
	
	// 关联的心情记录（不存储在数据库中）
	MoodRecords []MoodRecord `json:"mood_records,omitempty" db:"-"`
}

// MoodRecord 心情记录模型
type MoodRecord struct {
	ID            int64     `json:"id" db:"id"`
	DiaryID       int64     `json:"diary_id" db:"diary_id"`
	MoodType      MoodType  `json:"mood_type" db:"mood_type"`
	MoodName      string    `json:"mood_name" db:"mood_name"`
	MoodIntensity int       `json:"mood_intensity" db:"mood_intensity"` // 1-10的强度
	ColorTheme    string    `json:"color_theme" db:"color_theme"`
	RecordedAt    time.Time `json:"recorded_at" db:"recorded_at"`
}

// UserSettings 用户设置模型
type UserSettings struct {
	ID              int64     `json:"id" db:"id"`
	UserID          int64     `json:"user_id" db:"user_id"`
	ThemePreference string    `json:"theme_preference" db:"theme_preference"`
	FontSize        string    `json:"font_size" db:"font_size"`
	AutoBackup      bool      `json:"auto_backup" db:"auto_backup"`
	BackupPath      string    `json:"backup_path" db:"backup_path"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// DiaryFilter 日记查询过滤器
type DiaryFilter struct {
	UserID    int64     `json:"user_id"`
	MoodType  string    `json:"mood_type,omitempty"`
	Keyword   string    `json:"keyword,omitempty"`
	StartDate time.Time `json:"start_date,omitempty"`
	EndDate   time.Time `json:"end_date,omitempty"`
	Limit     int       `json:"limit,omitempty"`
	Offset    int       `json:"offset,omitempty"`
}

// MoodStatistics 心情统计数据
type MoodStatistics struct {
	MoodType  string  `json:"mood_type"`
	Count     int     `json:"count"`
	Percentage float64 `json:"percentage"`
	ColorTheme string  `json:"color_theme"`
}

// ExportFormat 导出格式枚举
type ExportFormat string

const (
	ExportFormatPDF  ExportFormat = "pdf"
	ExportFormatDOCX ExportFormat = "docx"
	ExportFormatPNG  ExportFormat = "png"
	ExportFormatJPG  ExportFormat = "jpg"
	ExportFormatJSON ExportFormat = "json"
)

// MoodType 心情类型
type MoodType string

// MoodType 心情类型常量
const (
	MoodHappy   MoodType = "happy"
	MoodSad     MoodType = "sad"
	MoodAngry   MoodType = "angry"
	MoodCalm    MoodType = "calm"
	MoodExcited MoodType = "excited"
	MoodAnxious MoodType = "anxious"
	MoodNeutral MoodType = "neutral"
)

// GetMoodColor 根据心情类型获取对应颜色
func GetMoodColor(moodType MoodType) string {
	colors := map[MoodType]string{
		MoodHappy:   "#FFD700", // 金黄色
		MoodSad:     "#87CEEB", // 天蓝色
		MoodAngry:   "#FF6B6B", // 红色
		MoodCalm:    "#98FB98", // 淡绿色
		MoodExcited: "#FFA500", // 橙色
		MoodAnxious: "#DDA0DD", // 紫色
		MoodNeutral: "#F5F5DC", // 米色
	}
	
	if color, exists := colors[moodType]; exists {
		return color
	}
	return colors[MoodNeutral] // 默认返回中性色
}

// GetAllMoodTypes 获取所有心情类型
func GetAllMoodTypes() []MoodType {
	return []MoodType{
		MoodHappy,
		MoodSad,
		MoodAngry,
		MoodCalm,
		MoodExcited,
		MoodAnxious,
		MoodNeutral,
	}
}

// Validate 验证日记条目数据
func (d *DiaryEntry) Validate() error {
	if d.Title == "" {
		return fmt.Errorf("日记标题不能为空")
	}
	if d.Content == "" {
		return fmt.Errorf("日记内容不能为空")
	}
	if d.MoodType == "" {
		return fmt.Errorf("心情类型不能为空")
	}
	return nil
}