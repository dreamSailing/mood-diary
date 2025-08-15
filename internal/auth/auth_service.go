package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"time"

	"golang.org/x/crypto/bcrypt"
	"mood-diary/internal/models"
)

// AuthService 认证服务
type AuthService struct {
	userDAO     *models.UserDAO
	settingsDAO *models.SettingsDAO
	currentUser *models.User
	encryptKey  []byte
}

// NewAuthService 创建新的认证服务
func NewAuthService() *AuthService {
	return &AuthService{
		userDAO:     models.NewUserDAO(),
		settingsDAO: models.NewSettingsDAO(),
	}
}

// HashPassword 对密码进行哈希加密
func (s *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("密码加密失败: %v", err)
	}
	return string(hash), nil
}

// VerifyPassword 验证密码
func (s *AuthService) VerifyPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// CreateUser 创建新用户
func (s *AuthService) CreateUser(password string) (*models.User, error) {
	// 检查是否已有用户
	count, err := s.userDAO.Count()
	if err != nil {
		return nil, fmt.Errorf("检查用户数量失败: %v", err)
	}
	
	if count > 0 {
		return nil, fmt.Errorf("系统已存在用户，不允许创建新用户")
	}
	
	// 加密密码
	hashedPassword, err := s.HashPassword(password)
	if err != nil {
		return nil, err
	}
	
	// 创建用户
	user := &models.User{
		PasswordHash: hashedPassword,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	
	err = s.userDAO.Create(user)
	if err != nil {
		return nil, err
	}
	
	// 创建默认用户设置
	_, err = s.settingsDAO.GetOrCreateDefault(user.ID)
	if err != nil {
		return nil, fmt.Errorf("创建默认用户设置失败: %v", err)
	}
	
	return user, nil
}

// Login 用户登录
func (s *AuthService) Login(password string) (*models.User, error) {
	// 获取第一个用户（主用户）
	user, err := s.userDAO.GetFirst()
	if err != nil {
		return nil, fmt.Errorf("用户不存在，请先设置密码")
	}
	
	// 验证密码
	if !s.VerifyPassword(user.PasswordHash, password) {
		return nil, fmt.Errorf("密码错误")
	}
	
	// 设置当前用户和加密密钥
	s.currentUser = user
	s.encryptKey = s.generateEncryptKey(password)
	
	return user, nil
}

// Logout 用户登出
func (s *AuthService) Logout() {
	s.currentUser = nil
	s.encryptKey = nil
}

// IsLoggedIn 检查是否已登录
func (s *AuthService) IsLoggedIn() bool {
	return s.currentUser != nil
}

// GetCurrentUser 获取当前用户
func (s *AuthService) GetCurrentUser() *models.User {
	return s.currentUser
}

// ChangePassword 修改密码
func (s *AuthService) ChangePassword(oldPassword, newPassword string) error {
	if !s.IsLoggedIn() {
		return fmt.Errorf("用户未登录")
	}
	
	// 验证旧密码
	if !s.VerifyPassword(s.currentUser.PasswordHash, oldPassword) {
		return fmt.Errorf("原密码错误")
	}
	
	// 加密新密码
	newHashedPassword, err := s.HashPassword(newPassword)
	if err != nil {
		return err
	}
	
	// 更新密码
	err = s.userDAO.UpdatePassword(s.currentUser.ID, newHashedPassword)
	if err != nil {
		return err
	}
	
	// 更新当前用户信息和加密密钥
	s.currentUser.PasswordHash = newHashedPassword
	s.encryptKey = s.generateEncryptKey(newPassword)
	
	return nil
}

// generateEncryptKey 生成数据加密密钥
func (s *AuthService) generateEncryptKey(password string) []byte {
	hash := sha256.Sum256([]byte(password + "mood-diary-salt"))
	return hash[:32] // AES-256需要32字节密钥
}

// EncryptData 加密数据
func (s *AuthService) EncryptData(data string) (string, error) {
	if s.encryptKey == nil {
		return "", fmt.Errorf("用户未登录，无法加密数据")
	}
	
	block, err := aes.NewCipher(s.encryptKey)
	if err != nil {
		return "", fmt.Errorf("创建加密器失败: %v", err)
	}
	
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("创建GCM失败: %v", err)
	}
	
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("生成随机数失败: %v", err)
	}
	
	ciphertext := gcm.Seal(nonce, nonce, []byte(data), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptData 解密数据
func (s *AuthService) DecryptData(encryptedData string) (string, error) {
	if s.encryptKey == nil {
		return "", fmt.Errorf("用户未登录，无法解密数据")
	}
	
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return "", fmt.Errorf("解码加密数据失败: %v", err)
	}
	
	block, err := aes.NewCipher(s.encryptKey)
	if err != nil {
		return "", fmt.Errorf("创建解密器失败: %v", err)
	}
	
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("创建GCM失败: %v", err)
	}
	
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("加密数据格式错误")
	}
	
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("解密数据失败: %v", err)
	}
	
	return string(plaintext), nil
}

// HasUser 检查系统是否已有用户
func (s *AuthService) HasUser() (bool, error) {
	count, err := s.userDAO.Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetUserSettings 获取当前用户设置
func (s *AuthService) GetUserSettings() (*models.UserSettings, error) {
	if !s.IsLoggedIn() {
		return nil, fmt.Errorf("用户未登录")
	}
	
	return s.settingsDAO.GetOrCreateDefault(s.currentUser.ID)
}

// UpdateUserSettings 更新用户设置
func (s *AuthService) UpdateUserSettings(settings *models.UserSettings) error {
	if !s.IsLoggedIn() {
		return fmt.Errorf("用户未登录")
	}
	
	settings.UserID = s.currentUser.ID
	return s.settingsDAO.Update(settings)
}