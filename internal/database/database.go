package database

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB 全局数据库连接
var DB *sql.DB

// InitDatabase 初始化数据库连接和表结构
func InitDatabase(dbPath string) error {
	// 确保数据目录存在
	dataDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("创建数据目录失败: %v", err)
	}

	// 打开数据库连接
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %v", err)
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		return fmt.Errorf("数据库连接测试失败: %v", err)
	}

	// 设置连接池参数
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	DB = db

	// 初始化表结构
	if err := createTables(); err != nil {
		return fmt.Errorf("创建表结构失败: %v", err)
	}

	log.Println("数据库初始化成功")
	return nil
}

// createTables 创建数据库表结构
func createTables() error {
	// 读取SQL脚本文件
	schemaPath := "internal/database/schema.sql"
	sqlBytes, err := ioutil.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("读取SQL脚本失败: %v", err)
	}

	// 执行SQL脚本
	_, err = DB.Exec(string(sqlBytes))
	if err != nil {
		return fmt.Errorf("执行SQL脚本失败: %v", err)
	}

	return nil
}

// CloseDatabase 关闭数据库连接
func CloseDatabase() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// GetDB 获取数据库连接
func GetDB() *sql.DB {
	return DB
}

// IsTableExists 检查表是否存在
func IsTableExists(tableName string) (bool, error) {
	query := `SELECT name FROM sqlite_master WHERE type='table' AND name=?`
	var name string
	err := DB.QueryRow(query, tableName).Scan(&name)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetTableCount 获取表中记录数量
func GetTableCount(tableName string) (int, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", tableName)
	var count int
	err := DB.QueryRow(query).Scan(&count)
	return count, err
}