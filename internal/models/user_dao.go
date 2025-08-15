package models

import (
	"database/sql"
	"fmt"
	"time"

	"mood-diary/internal/database"
)

// UserDAO 用户数据访问对象
type UserDAO struct {
	db *sql.DB
}

// NewUserDAO 创建新的用户DAO
func NewUserDAO() *UserDAO {
	return &UserDAO{
		db: database.GetDB(),
	}
}

// Create 创建新用户
func (dao *UserDAO) Create(user *User) error {
	query := `INSERT INTO users (password_hash, created_at, updated_at) VALUES (?, ?, ?)`
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	
	result, err := dao.db.Exec(query, user.PasswordHash, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("创建用户失败: %v", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("获取用户ID失败: %v", err)
	}
	
	user.ID = id
	return nil
}

// GetByID 根据ID获取用户
func (dao *UserDAO) GetByID(id int64) (*User, error) {
	query := `SELECT id, password_hash, created_at, updated_at FROM users WHERE id = ?`
	user := &User{}
	
	err := dao.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %v", err)
	}
	
	return user, nil
}

// GetFirst 获取第一个用户（通常是主用户）
func (dao *UserDAO) GetFirst() (*User, error) {
	query := `SELECT id, password_hash, created_at, updated_at FROM users ORDER BY id LIMIT 1`
	user := &User{}
	
	err := dao.db.QueryRow(query).Scan(
		&user.ID,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("没有找到用户")
		}
		return nil, fmt.Errorf("查询用户失败: %v", err)
	}
	
	return user, nil
}

// UpdatePassword 更新用户密码
func (dao *UserDAO) UpdatePassword(userID int64, passwordHash string) error {
	query := `UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	
	result, err := dao.db.Exec(query, passwordHash, now, userID)
	if err != nil {
		return fmt.Errorf("更新密码失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查更新结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("用户不存在")
	}
	
	return nil
}

// Delete 删除用户
func (dao *UserDAO) Delete(id int64) error {
	query := `DELETE FROM users WHERE id = ?`
	
	result, err := dao.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("删除用户失败: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("检查删除结果失败: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("用户不存在")
	}
	
	return nil
}

// Exists 检查用户是否存在
func (dao *UserDAO) Exists(id int64) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE id = ?`
	var count int
	
	err := dao.db.QueryRow(query, id).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("检查用户存在性失败: %v", err)
	}
	
	return count > 0, nil
}

// Count 获取用户总数
func (dao *UserDAO) Count() (int, error) {
	query := `SELECT COUNT(*) FROM users`
	var count int
	
	err := dao.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("获取用户数量失败: %v", err)
	}
	
	return count, nil
}