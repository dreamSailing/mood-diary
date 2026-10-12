-- 心语日记数据库初始化脚本
-- 创建时间: 2025-01-15

-- 启用外键约束
PRAGMA foreign_keys = ON;

-- 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    password_hash TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 创建用户表索引
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);

-- 创建日记条目表
CREATE TABLE IF NOT EXISTS diary_entries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    mood_type TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    is_encrypted BOOLEAN DEFAULT FALSE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 创建日记条目表索引
CREATE INDEX IF NOT EXISTS idx_diary_entries_user_id ON diary_entries(user_id);
CREATE INDEX IF NOT EXISTS idx_diary_entries_created_at ON diary_entries(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_diary_entries_mood_type ON diary_entries(mood_type);

-- 创建心情记录表
CREATE TABLE IF NOT EXISTS mood_records (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    diary_id INTEGER NOT NULL,
    mood_name TEXT NOT NULL,
    mood_intensity INTEGER CHECK (mood_intensity >= 1 AND mood_intensity <= 10),
    color_theme TEXT NOT NULL,
    recorded_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (diary_id) REFERENCES diary_entries(id) ON DELETE CASCADE
);

-- 创建心情记录表索引
CREATE INDEX IF NOT EXISTS idx_mood_records_diary_id ON mood_records(diary_id);
CREATE INDEX IF NOT EXISTS idx_mood_records_recorded_at ON mood_records(recorded_at DESC);

-- 创建用户设置表
CREATE TABLE IF NOT EXISTS user_settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    theme_preference TEXT DEFAULT 'auto',
    font_size TEXT DEFAULT 'medium',
    auto_backup BOOLEAN DEFAULT FALSE,
    backup_path TEXT,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 创建用户设置表索引
CREATE INDEX IF NOT EXISTS idx_user_settings_user_id ON user_settings(user_id);

-- 插入默认数据
-- 演示用户密码为公开示例 123456，仅用于本地演示，不是真实用户密码。
INSERT OR IGNORE INTO users (id, password_hash) VALUES (1, '$2a$10$2kiYUcMhE0n4QrgX/enP4O71OIGQ7UXnoZNqIXcTTDA62BbPGifcC');

-- 插入默认用户设置
INSERT OR IGNORE INTO user_settings (user_id, theme_preference, font_size, auto_backup) 
VALUES (1, 'auto', 'medium', FALSE);

-- 插入示例日记条目（仅用于演示）
INSERT OR IGNORE INTO diary_entries (id, user_id, title, content, mood_type) VALUES 
(1, 1, '欢迎使用心语日记', '这是您的第一篇日记，开始记录您的心情之旅吧！\n\n心语日记将帮助您：\n- 记录每日心情变化\n- 分析情感趋势\n- 保护您的隐私\n- 导出重要回忆\n\n愿您在这里找到内心的平静与成长。', 'happy');

-- 插入示例心情记录
INSERT OR IGNORE INTO mood_records (diary_id, mood_name, mood_intensity, color_theme) VALUES 
(1, '开心', 8, '#FFD700');