package models

import (
	"database/sql"
	"fmt"
	"time"

	"mood-diary/internal/database"
)

// SettingsDAO 用户设置数据访问对象
type SettingsDAO struct {
	db *sql.DB
}

// NewSettingsDAO 创建新的用户设置DAO
func NewSettingsDAO() *SettingsDAO {
	return &SettingsDAO{
		db: database.GetDB(),
	}
}

// Create 创建新用户设置
func (dao *SettingsDAO) Create(settings *UserSettings) error {
	query := `INSERT INTO user_settings (user_id, theme_preference, font_size, auto_backup, backup_path, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?)`
	now := time.Now()
	settings.UpdatedAt = now
	
	result, err := dao.db.Exec(query, settings.UserID, settings.ThemePreference, 
		settings.FontSize, settings.AutoBackup, settings.BackupPath, settings.UpdatedAt)
	if err != nil {
		return fmt.Errorf("创建用户设置失败: %v", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("获取用户设置ID失败: %v", err)
	}
	
	settings.ID = id
	return nil
}

// GetByUserID 根据用户ID获取设置
func (dao *SettingsDAO) GetByUserID(userID int64) (*UserSettings, error) {
	query := `SELECT id, user_id, theme_preference, font_size, auto_backup, backup_path, updated_at 
			  FROM user_settings WHERE user_id = ?`
	settings := &UserSettings{}
	
	err := dao.db.QueryRow(query, userID).Scan(
		&settings.ID,
		&settings.UserID,
		&settings.ThemePreference,
		&settings.FontSize,
		&settings.AutoBackup,
		&settings.BackupPath,
		&settings.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("用户设置不存在")
		}
		return nil, fmt.Errorf("查询用户设置失败: %v", err)
	}
	
	return settings, nil
}

// Update 更新用户设置
func (dao *SettingsDAO) Update(settings *UserSettings) error {
	query := `UPDATE user_settings SET theme_preference = ?, font_size = ?, auto_backup = ?, 
			  backup_path = ?, updated_at = ? WHERE user_id = ?`
	settings.UpdatedAt = time.Now()
	
	result, err := dao.db.Exec(query, settings.ThemePreference, settings.FontSize, 
		settings.AutoBackup, settings.BackupPath, settings.UpdatedAt, settings.UserID)
	if err != nil {
		return fmt.Errorf("更新用户设置失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查更新结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("用户设置不存在")
	}
	
	return nil
}

// Delete 删除用户设置
func (dao *SettingsDAO) Delete(userID int64) error {
	query := `DELETE FROM user_settings WHERE user_id = ?`
	
	result, err := dao.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("删除用户设置失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查删除结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("用户设置不存在")
	}
	
	return nil
}

// GetOrCreateDefault 获取用户设置，如果不存在则创建默认设置
func (dao *SettingsDAO) GetOrCreateDefault(userID int64) (*UserSettings, error) {
	// 先尝试获取现有设置
	settings, err := dao.GetByUserID(userID)
	if err == nil {
		return settings, nil
	}
	
	// 如果不存在，创建默认设置
	defaultSettings := &UserSettings{
		UserID:          userID,
		ThemePreference: "auto",
		FontSize:        "medium",
		AutoBackup:      true,
		BackupPath:      "./backups",
	}
	
	err = dao.Create(defaultSettings)
	if err != nil {
		return nil, fmt.Errorf("创建默认用户设置失败: %v", err)
	}
	
	return defaultSettings, nil
}

// UpdateTheme 更新主题偏好
func (dao *SettingsDAO) UpdateTheme(userID int64, theme string) error {
	query := `UPDATE user_settings SET theme_preference = ?, updated_at = ? WHERE user_id = ?`
	now := time.Now()
	
	result, err := dao.db.Exec(query, theme, now, userID)
	if err != nil {
		return fmt.Errorf("更新主题设置失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查更新结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("用户设置不存在")
	}
	
	return nil
}

// UpdateBackupSettings 更新备份设置
func (dao *SettingsDAO) UpdateBackupSettings(userID int64, autoBackup bool, backupPath string) error {
	query := `UPDATE user_settings SET auto_backup = ?, backup_path = ?, updated_at = ? WHERE user_id = ?`
	now := time.Now()
	
	result, err := dao.db.Exec(query, autoBackup, backupPath, now, userID)
	if err != nil {
		return fmt.Errorf("更新备份设置失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查更新结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("用户设置不存在")
	}
	
	return nil
}