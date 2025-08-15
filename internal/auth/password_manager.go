package auth

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// PasswordStrength 密码强度等级
type PasswordStrength int

const (
	PasswordWeak PasswordStrength = iota
	PasswordMedium
	PasswordStrong
	PasswordVeryStrong
)

// PasswordPolicy 密码策略
type PasswordPolicy struct {
	MinLength    int  // 最小长度
	MaxLength    int  // 最大长度
	RequireUpper bool // 需要大写字母
	RequireLower bool // 需要小写字母
	RequireDigit bool // 需要数字
	RequireSymbol bool // 需要特殊字符
}

// DefaultPasswordPolicy 默认密码策略
var DefaultPasswordPolicy = PasswordPolicy{
	MinLength:    6,
	MaxLength:    128,
	RequireUpper: false,
	RequireLower: false,
	RequireDigit: false,
	RequireSymbol: false,
}

// StrictPasswordPolicy 严格密码策略
var StrictPasswordPolicy = PasswordPolicy{
	MinLength:    8,
	MaxLength:    128,
	RequireUpper: true,
	RequireLower: true,
	RequireDigit: true,
	RequireSymbol: true,
}

// PasswordManager 密码管理器
type PasswordManager struct {
	policy PasswordPolicy
}

// NewPasswordManager 创建新的密码管理器
func NewPasswordManager(policy PasswordPolicy) *PasswordManager {
	return &PasswordManager{
		policy: policy,
	}
}

// NewDefaultPasswordManager 创建使用默认策略的密码管理器
func NewDefaultPasswordManager() *PasswordManager {
	return NewPasswordManager(DefaultPasswordPolicy)
}

// ValidatePassword 验证密码是否符合策略
func (pm *PasswordManager) ValidatePassword(password string) error {
	// 检查长度
	if len(password) < pm.policy.MinLength {
		return fmt.Errorf("密码长度不能少于%d位", pm.policy.MinLength)
	}
	if len(password) > pm.policy.MaxLength {
		return fmt.Errorf("密码长度不能超过%d位", pm.policy.MaxLength)
	}
	
	// 检查字符要求
	var hasUpper, hasLower, hasDigit, hasSymbol bool
	
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSymbol = true
		}
	}
	
	if pm.policy.RequireUpper && !hasUpper {
		return fmt.Errorf("密码必须包含大写字母")
	}
	if pm.policy.RequireLower && !hasLower {
		return fmt.Errorf("密码必须包含小写字母")
	}
	if pm.policy.RequireDigit && !hasDigit {
		return fmt.Errorf("密码必须包含数字")
	}
	if pm.policy.RequireSymbol && !hasSymbol {
		return fmt.Errorf("密码必须包含特殊字符")
	}
	
	return nil
}

// CheckPasswordStrength 检查密码强度
func (pm *PasswordManager) CheckPasswordStrength(password string) PasswordStrength {
	score := 0
	
	// 长度评分
	if len(password) >= 8 {
		score += 2
	} else if len(password) >= 6 {
		score += 1
	}
	
	// 字符类型评分
	var hasUpper, hasLower, hasDigit, hasSymbol bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSymbol = true
		}
	}
	
	if hasUpper {
		score++
	}
	if hasLower {
		score++
	}
	if hasDigit {
		score++
	}
	if hasSymbol {
		score++
	}
	
	// 复杂度评分
	if len(password) >= 12 {
		score++
	}
	if !pm.hasCommonPatterns(password) {
		score++
	}
	
	// 根据评分返回强度等级
	switch {
	case score >= 7:
		return PasswordVeryStrong
	case score >= 5:
		return PasswordStrong
	case score >= 3:
		return PasswordMedium
	default:
		return PasswordWeak
	}
}

// GetPasswordStrengthText 获取密码强度文本描述
func (pm *PasswordManager) GetPasswordStrengthText(strength PasswordStrength) string {
	switch strength {
	case PasswordWeak:
		return "弱"
	case PasswordMedium:
		return "中等"
	case PasswordStrong:
		return "强"
	case PasswordVeryStrong:
		return "很强"
	default:
		return "未知"
	}
}

// GetPasswordStrengthColor 获取密码强度对应的颜色
func (pm *PasswordManager) GetPasswordStrengthColor(strength PasswordStrength) string {
	switch strength {
	case PasswordWeak:
		return "#FF6B6B" // 红色
	case PasswordMedium:
		return "#FFA500" // 橙色
	case PasswordStrong:
		return "#32CD32" // 绿色
	case PasswordVeryStrong:
		return "#228B22" // 深绿色
	default:
		return "#808080" // 灰色
	}
}

// hasCommonPatterns 检查是否包含常见的弱密码模式
func (pm *PasswordManager) hasCommonPatterns(password string) bool {
	lowerPassword := strings.ToLower(password)
	
	// 常见弱密码列表
	commonPasswords := []string{
		"password", "123456", "123456789", "qwerty", "abc123",
		"password123", "admin", "letmein", "welcome", "monkey",
		"dragon", "master", "sunshine", "princess", "football",
	}
	
	for _, common := range commonPasswords {
		if strings.Contains(lowerPassword, common) {
			return true
		}
	}
	
	// 检查连续字符模式
	if pm.hasSequentialChars(password) {
		return true
	}
	
	// 检查重复字符模式
	if pm.hasRepeatingChars(password) {
		return true
	}
	
	return false
}

// hasSequentialChars 检查是否包含连续字符
func (pm *PasswordManager) hasSequentialChars(password string) bool {
	sequences := []string{
		"abcdefghijklmnopqrstuvwxyz",
		"0123456789",
		"qwertyuiopasdfghjklzxcvbnm",
	}
	
	lowerPassword := strings.ToLower(password)
	
	for _, seq := range sequences {
		for i := 0; i <= len(seq)-3; i++ {
			subSeq := seq[i : i+3]
			if strings.Contains(lowerPassword, subSeq) {
				return true
			}
			// 检查反向序列
			reversed := pm.reverseString(subSeq)
			if strings.Contains(lowerPassword, reversed) {
				return true
			}
		}
	}
	
	return false
}

// hasRepeatingChars 检查是否包含重复字符
func (pm *PasswordManager) hasRepeatingChars(password string) bool {
	// 检查连续重复字符（如aaa, 111）
	pattern := regexp.MustCompile(`(.)\1{2,}`)
	return pattern.MatchString(password)
}

// reverseString 反转字符串
func (pm *PasswordManager) reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// GeneratePasswordSuggestions 生成密码建议
func (pm *PasswordManager) GeneratePasswordSuggestions(password string) []string {
	var suggestions []string
	
	strength := pm.CheckPasswordStrength(password)
	if strength == PasswordVeryStrong {
		return []string{"密码强度很好！"}
	}
	
	if len(password) < 8 {
		suggestions = append(suggestions, "建议密码长度至少8位")
	}
	
	var hasUpper, hasLower, hasDigit, hasSymbol bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSymbol = true
		}
	}
	
	if !hasUpper {
		suggestions = append(suggestions, "建议添加大写字母")
	}
	if !hasLower {
		suggestions = append(suggestions, "建议添加小写字母")
	}
	if !hasDigit {
		suggestions = append(suggestions, "建议添加数字")
	}
	if !hasSymbol {
		suggestions = append(suggestions, "建议添加特殊字符（如!@#$%）")
	}
	
	if pm.hasCommonPatterns(password) {
		suggestions = append(suggestions, "避免使用常见密码模式")
	}
	
	return suggestions
}