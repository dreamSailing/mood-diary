package models

import (
	"database/sql"
	"fmt"
	"time"

	"mood-diary/internal/database"
)

// MoodDAO 心情记录数据访问对象
type MoodDAO struct {
	db *sql.DB
}

// NewMoodDAO 创建新的心情记录DAO
func NewMoodDAO() *MoodDAO {
	return &MoodDAO{
		db: database.GetDB(),
	}
}

// Create 创建新心情记录
func (dao *MoodDAO) Create(mood *MoodRecord) error {
	query := `INSERT INTO mood_records (diary_id, mood_name, mood_intensity, color_theme, recorded_at) 
			  VALUES (?, ?, ?, ?, ?)`
	now := time.Now()
	mood.RecordedAt = now
	
	result, err := dao.db.Exec(query, mood.DiaryID, mood.MoodName, mood.MoodIntensity, 
		mood.ColorTheme, mood.RecordedAt)
	if err != nil {
		return fmt.Errorf("创建心情记录失败: %v", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("获取心情记录ID失败: %v", err)
	}
	
	mood.ID = id
	return nil
}

// GetByDiaryID 根据日记ID获取心情记录
func (dao *MoodDAO) GetByDiaryID(diaryID int64) ([]*MoodRecord, error) {
	query := `SELECT id, diary_id, mood_name, mood_intensity, color_theme, recorded_at 
			  FROM mood_records WHERE diary_id = ? ORDER BY recorded_at DESC`
	
	rows, err := dao.db.Query(query, diaryID)
	if err != nil {
		return nil, fmt.Errorf("查询心情记录失败: %v", err)
	}
	defer rows.Close()
	
	var moods []*MoodRecord
	for rows.Next() {
		mood := &MoodRecord{}
		err := rows.Scan(
			&mood.ID,
			&mood.DiaryID,
			&mood.MoodName,
			&mood.MoodIntensity,
			&mood.ColorTheme,
			&mood.RecordedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描心情记录数据失败: %v", err)
		}
		moods = append(moods, mood)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历心情记录数据失败: %v", err)
	}
	
	return moods, nil
}

// Update 更新心情记录
func (dao *MoodDAO) Update(mood *MoodRecord) error {
	query := `UPDATE mood_records SET mood_name = ?, mood_intensity = ?, color_theme = ? 
			  WHERE id = ?`
	
	result, err := dao.db.Exec(query, mood.MoodName, mood.MoodIntensity, 
		mood.ColorTheme, mood.ID)
	if err != nil {
		return fmt.Errorf("更新心情记录失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查更新结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("心情记录不存在")
	}
	
	return nil
}

// Delete 删除心情记录
func (dao *MoodDAO) Delete(id int64) error {
	query := `DELETE FROM mood_records WHERE id = ?`
	
	result, err := dao.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("删除心情记录失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查删除结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("心情记录不存在")
	}
	
	return nil
}

// DeleteByDiaryID 根据日记ID删除所有相关心情记录
func (dao *MoodDAO) DeleteByDiaryID(diaryID int64) error {
	query := `DELETE FROM mood_records WHERE diary_id = ?`
	
	_, err := dao.db.Exec(query, diaryID)
	if err != nil {
		return fmt.Errorf("删除日记相关心情记录失败: %v", err)
	}
	
	return nil
}