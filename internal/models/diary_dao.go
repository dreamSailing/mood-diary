package models

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"mood-diary/internal/database"
)

// DiaryDAO 日记数据访问对象
type DiaryDAO struct {
	db *sql.DB
}

// NewDiaryDAO 创建新的日记DAO
func NewDiaryDAO() *DiaryDAO {
	return &DiaryDAO{
		db: database.GetDB(),
	}
}

// Create 创建新日记
func (dao *DiaryDAO) Create(diary *DiaryEntry) error {
	if err := diary.Validate(); err != nil {
		return err
	}
	
	query := `INSERT INTO diary_entries (user_id, title, content, mood_type, created_at, updated_at, is_encrypted) 
			  VALUES (?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	diary.CreatedAt = now
	diary.UpdatedAt = now
	
	result, err := dao.db.Exec(query, diary.UserID, diary.Title, diary.Content, 
		diary.MoodType, diary.CreatedAt, diary.UpdatedAt, diary.IsEncrypted)
	if err != nil {
		return fmt.Errorf("创建日记失败: %v", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("获取日记ID失败: %v", err)
	}
	
	diary.ID = id
	return nil
}

// GetByID 根据ID获取日记
func (dao *DiaryDAO) GetByID(id int64) (*DiaryEntry, error) {
	query := `SELECT id, user_id, title, content, mood_type, created_at, updated_at, is_encrypted 
			  FROM diary_entries WHERE id = ?`
	diary := &DiaryEntry{}
	
	err := dao.db.QueryRow(query, id).Scan(
		&diary.ID,
		&diary.UserID,
		&diary.Title,
		&diary.Content,
		&diary.MoodType,
		&diary.CreatedAt,
		&diary.UpdatedAt,
		&diary.IsEncrypted,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("日记不存在")
		}
		return nil, fmt.Errorf("查询日记失败: %v", err)
	}
	
	return diary, nil
}

// GetByFilter 根据过滤条件获取日记列表
func (dao *DiaryDAO) GetByFilter(filter *DiaryFilter) ([]*DiaryEntry, error) {
	var conditions []string
	var args []interface{}
	
	// 构建WHERE条件
	conditions = append(conditions, "user_id = ?")
	args = append(args, filter.UserID)
	
	if filter.MoodType != "" {
		conditions = append(conditions, "mood_type = ?")
		args = append(args, filter.MoodType)
	}
	
	if filter.Keyword != "" {
		conditions = append(conditions, "(title LIKE ? OR content LIKE ?)")
		keyword := "%" + filter.Keyword + "%"
		args = append(args, keyword, keyword)
	}
	
	if !filter.StartDate.IsZero() {
		conditions = append(conditions, "created_at >= ?")
		args = append(args, filter.StartDate)
	}
	
	if !filter.EndDate.IsZero() {
		conditions = append(conditions, "created_at <= ?")
		args = append(args, filter.EndDate)
	}
	
	// 构建查询语句
	query := `SELECT id, user_id, title, content, mood_type, created_at, updated_at, is_encrypted 
			  FROM diary_entries WHERE ` + strings.Join(conditions, " AND ") + 
			  ` ORDER BY created_at DESC`
	
	// 添加分页
	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
		
		if filter.Offset > 0 {
			query += " OFFSET ?"
			args = append(args, filter.Offset)
		}
	}
	
	rows, err := dao.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询日记列表失败: %v", err)
	}
	defer rows.Close()
	
	var diaries []*DiaryEntry
	for rows.Next() {
		diary := &DiaryEntry{}
		err := rows.Scan(
			&diary.ID,
			&diary.UserID,
			&diary.Title,
			&diary.Content,
			&diary.MoodType,
			&diary.CreatedAt,
			&diary.UpdatedAt,
			&diary.IsEncrypted,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描日记数据失败: %v", err)
		}
		diaries = append(diaries, diary)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历日记数据失败: %v", err)
	}
	
	return diaries, nil
}

// Update 更新日记
func (dao *DiaryDAO) Update(diary *DiaryEntry) error {
	if err := diary.Validate(); err != nil {
		return err
	}
	
	query := `UPDATE diary_entries SET title = ?, content = ?, mood_type = ?, updated_at = ?, is_encrypted = ? 
			  WHERE id = ? AND user_id = ?`
	diary.UpdatedAt = time.Now()
	
	result, err := dao.db.Exec(query, diary.Title, diary.Content, diary.MoodType, 
		diary.UpdatedAt, diary.IsEncrypted, diary.ID, diary.UserID)
	if err != nil {
		return fmt.Errorf("更新日记失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查更新结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("日记不存在或无权限修改")
	}
	
	return nil
}

// Delete 删除日记
func (dao *DiaryDAO) Delete(id, userID int64) error {
	query := `DELETE FROM diary_entries WHERE id = ? AND user_id = ?`
	
	result, err := dao.db.Exec(query, id, userID)
	if err != nil {
		return fmt.Errorf("删除日记失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查删除结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("日记不存在或无权限删除")
	}
	
	return nil
}

// GetMoodStatistics 获取心情统计数据
func (dao *DiaryDAO) GetMoodStatistics(userID int64, startDate, endDate time.Time) ([]*MoodStatistics, error) {
	query := `SELECT mood_type, COUNT(*) as count 
			  FROM diary_entries 
			  WHERE user_id = ? AND created_at BETWEEN ? AND ? 
			  GROUP BY mood_type 
			  ORDER BY count DESC`
	
	rows, err := dao.db.Query(query, userID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("查询心情统计失败: %v", err)
	}
	defer rows.Close()
	
	var stats []*MoodStatistics
	totalCount := 0
	
	// 第一次遍历获取数据和总数
	for rows.Next() {
		stat := &MoodStatistics{}
		err := rows.Scan(&stat.MoodType, &stat.Count)
		if err != nil {
			return nil, fmt.Errorf("扫描统计数据失败: %v", err)
		}
		stat.ColorTheme = GetMoodColor(MoodType(stat.MoodType))
		totalCount += stat.Count
		stats = append(stats, stat)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历统计数据失败: %v", err)
	}
	
	// 计算百分比
	for _, stat := range stats {
		if totalCount > 0 {
			stat.Percentage = float64(stat.Count) / float64(totalCount) * 100
		}
	}
	
	return stats, nil
}

// Count 获取用户日记总数
func (dao *DiaryDAO) Count(userID int64) (int, error) {
	query := `SELECT COUNT(*) FROM diary_entries WHERE user_id = ?`
	var count int
	
	err := dao.db.QueryRow(query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("获取日记数量失败: %v", err)
	}
	
	return count, nil
}

// GetByDateRange 根据日期范围获取日记
func (dao *DiaryDAO) GetByDateRange(userID int64, startDate, endDate time.Time) ([]*DiaryEntry, error) {
	filter := &DiaryFilter{
		UserID:    userID,
		StartDate: startDate,
		EndDate:   endDate,
	}
	return dao.GetByFilter(filter)
}

// GetByUserID 根据用户ID获取所有日记
func (dao *DiaryDAO) GetByUserID(userID int64) ([]*DiaryEntry, error) {
	filter := &DiaryFilter{
		UserID: userID,
	}
	return dao.GetByFilter(filter)
}

// GetByTitleAndDate 根据标题和日期获取日记
func (dao *DiaryDAO) GetByTitleAndDate(userID int64, title string, date time.Time) (*DiaryEntry, error) {
	// 将日期转换为当天的开始和结束时间
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)
	
	query := `SELECT id, user_id, title, content, mood_type, created_at, updated_at, is_encrypted 
			  FROM diary_entries 
			  WHERE user_id = ? AND title = ? AND created_at >= ? AND created_at < ?`
	
	diary := &DiaryEntry{}
	err := dao.db.QueryRow(query, userID, title, startOfDay, endOfDay).Scan(
		&diary.ID,
		&diary.UserID,
		&diary.Title,
		&diary.Content,
		&diary.MoodType,
		&diary.CreatedAt,
		&diary.UpdatedAt,
		&diary.IsEncrypted,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // 没有找到匹配的日记
		}
		return nil, fmt.Errorf("查询日记失败: %v", err)
	}
	
	return diary, nil
}