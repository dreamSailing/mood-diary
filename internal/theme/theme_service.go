package theme

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"

	"mood-diary/internal/models"
)

// ThemeType 主题类型
type ThemeType string

const (
	ThemeLight ThemeType = "light"
	ThemeDark  ThemeType = "dark"
	ThemeAuto  ThemeType = "auto"
)

// MoodTheme 心情主题配置
type MoodTheme struct {
	PrimaryColor   color.Color
	SecondaryColor color.Color
	BackgroundColor color.Color
	SurfaceColor   color.Color
	TextColor      color.Color
	AccentColor    color.Color
	GradientStart  color.Color
	GradientEnd    color.Color
}

// ThemeService 主题服务
type ThemeService struct {
	mu           sync.RWMutex
	currentTheme ThemeType
	currentMood  models.MoodType
	moodThemes   map[models.MoodType]*MoodTheme
	app          fyne.App
}

// NewThemeService 创建主题服务
func NewThemeService(app fyne.App) *ThemeService {
	ts := &ThemeService{
		app:          app,
		currentTheme: ThemeLight,
		currentMood:  models.MoodNeutral,
		moodThemes:   make(map[models.MoodType]*MoodTheme),
	}
	
	// 初始化心情主题
	ts.initMoodThemes()
	
	return ts
}

// initMoodThemes 初始化心情主题配置
func (ts *ThemeService) initMoodThemes() {
	// 快乐主题 - 温暖的橙黄色调
	ts.moodThemes[models.MoodHappy] = &MoodTheme{
		PrimaryColor:    color.RGBA{255, 193, 7, 255},   // 金黄色
		SecondaryColor:  color.RGBA{255, 152, 0, 255},   // 橙色
		BackgroundColor: color.RGBA{255, 248, 225, 255}, // 浅黄色背景
		SurfaceColor:    color.RGBA{255, 255, 255, 255}, // 白色
		TextColor:       color.RGBA{51, 51, 51, 255},    // 深灰色
		AccentColor:     color.RGBA{255, 87, 34, 255},   // 深橙色
		GradientStart:   color.RGBA{255, 235, 59, 255},  // 亮黄色
		GradientEnd:     color.RGBA{255, 193, 7, 255},   // 金黄色
	}
	
	// 悲伤主题 - 冷静的蓝色调
	ts.moodThemes[models.MoodSad] = &MoodTheme{
		PrimaryColor:    color.RGBA{33, 150, 243, 255},  // 蓝色
		SecondaryColor:  color.RGBA{63, 81, 181, 255},   // 靛蓝色
		BackgroundColor: color.RGBA{227, 242, 253, 255}, // 浅蓝色背景
		SurfaceColor:    color.RGBA{255, 255, 255, 255}, // 白色
		TextColor:       color.RGBA{51, 51, 51, 255},    // 深灰色
		AccentColor:     color.RGBA{25, 118, 210, 255},  // 深蓝色
		GradientStart:   color.RGBA{144, 202, 249, 255}, // 浅蓝色
		GradientEnd:     color.RGBA{33, 150, 243, 255},  // 蓝色
	}
	
	// 愤怒主题 - 强烈的红色调
	ts.moodThemes[models.MoodAngry] = &MoodTheme{
		PrimaryColor:    color.RGBA{244, 67, 54, 255},   // 红色
		SecondaryColor:  color.RGBA{233, 30, 99, 255},   // 粉红色
		BackgroundColor: color.RGBA{255, 235, 238, 255}, // 浅红色背景
		SurfaceColor:    color.RGBA{255, 255, 255, 255}, // 白色
		TextColor:       color.RGBA{51, 51, 51, 255},    // 深灰色
		AccentColor:     color.RGBA{211, 47, 47, 255},   // 深红色
		GradientStart:   color.RGBA{255, 138, 128, 255}, // 浅红色
		GradientEnd:     color.RGBA{244, 67, 54, 255},   // 红色
	}
	
	// 焦虑主题 - 紫色调
	ts.moodThemes[models.MoodAnxious] = &MoodTheme{
		PrimaryColor:    color.RGBA{156, 39, 176, 255},  // 紫色
		SecondaryColor:  color.RGBA{103, 58, 183, 255},  // 深紫色
		BackgroundColor: color.RGBA{243, 229, 245, 255}, // 浅紫色背景
		SurfaceColor:    color.RGBA{255, 255, 255, 255}, // 白色
		TextColor:       color.RGBA{51, 51, 51, 255},    // 深灰色
		AccentColor:     color.RGBA{142, 36, 170, 255},  // 深紫色
		GradientStart:   color.RGBA{206, 147, 216, 255}, // 浅紫色
		GradientEnd:     color.RGBA{156, 39, 176, 255},  // 紫色
	}
	
	// 平静主题 - 绿色调
	ts.moodThemes[models.MoodCalm] = &MoodTheme{
		PrimaryColor:    color.RGBA{76, 175, 80, 255},   // 绿色
		SecondaryColor:  color.RGBA{139, 195, 74, 255},  // 浅绿色
		BackgroundColor: color.RGBA{232, 245, 233, 255}, // 浅绿色背景
		SurfaceColor:    color.RGBA{255, 255, 255, 255}, // 白色
		TextColor:       color.RGBA{51, 51, 51, 255},    // 深灰色
		AccentColor:     color.RGBA{67, 160, 71, 255},   // 深绿色
		GradientStart:   color.RGBA{165, 214, 167, 255}, // 浅绿色
		GradientEnd:     color.RGBA{76, 175, 80, 255},   // 绿色
	}
	
	// 兴奋主题 - 橙红色调
	ts.moodThemes[models.MoodExcited] = &MoodTheme{
		PrimaryColor:    color.RGBA{255, 87, 34, 255},   // 橙红色
		SecondaryColor:  color.RGBA{255, 152, 0, 255},   // 橙色
		BackgroundColor: color.RGBA{255, 243, 224, 255}, // 浅橙色背景
		SurfaceColor:    color.RGBA{255, 255, 255, 255}, // 白色
		TextColor:       color.RGBA{51, 51, 51, 255},    // 深灰色
		AccentColor:     color.RGBA{230, 74, 25, 255},   // 深橙红色
		GradientStart:   color.RGBA{255, 183, 77, 255},  // 浅橙色
		GradientEnd:     color.RGBA{255, 87, 34, 255},   // 橙红色
	}
	
	// 中性主题 - 灰色调
	ts.moodThemes[models.MoodNeutral] = &MoodTheme{
		PrimaryColor:    color.RGBA{96, 125, 139, 255},  // 蓝灰色
		SecondaryColor:  color.RGBA{120, 144, 156, 255}, // 浅蓝灰色
		BackgroundColor: color.RGBA{250, 250, 250, 255}, // 浅灰色背景
		SurfaceColor:    color.RGBA{255, 255, 255, 255}, // 白色
		TextColor:       color.RGBA{51, 51, 51, 255},    // 深灰色
		AccentColor:     color.RGBA{84, 110, 122, 255},  // 深蓝灰色
		GradientStart:   color.RGBA{176, 190, 197, 255}, // 浅灰色
		GradientEnd:     color.RGBA{96, 125, 139, 255},  // 蓝灰色
	}
}

// SetTheme 设置主题类型
func (ts *ThemeService) SetTheme(themeType ThemeType) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	
	ts.currentTheme = themeType
	ts.applyTheme()
}

// SetMoodTheme 设置心情主题
func (ts *ThemeService) SetMoodTheme(mood models.MoodType) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	
	ts.currentMood = mood
	ts.applyTheme()
}

// GetCurrentTheme 获取当前主题类型
func (ts *ThemeService) GetCurrentTheme() ThemeType {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	return ts.currentTheme
}

// GetCurrentMood 获取当前心情
func (ts *ThemeService) GetCurrentMood() models.MoodType {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	return ts.currentMood
}

// GetMoodTheme 获取指定心情的主题配置
func (ts *ThemeService) GetMoodTheme(mood models.MoodType) *MoodTheme {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	
	if moodTheme, exists := ts.moodThemes[mood]; exists {
		return moodTheme
	}
	
	// 如果没有找到对应的心情主题，返回中性主题
	return ts.moodThemes[models.MoodNeutral]
}

// GetCurrentMoodTheme 获取当前心情主题配置
func (ts *ThemeService) GetCurrentMoodTheme() *MoodTheme {
	return ts.GetMoodTheme(ts.GetCurrentMood())
}

// applyTheme 应用主题
func (ts *ThemeService) applyTheme() {
	switch ts.currentTheme {
	case ThemeDark:
		ts.app.Settings().SetTheme(&DarkMoodTheme{themeService: ts})
	case ThemeLight:
		ts.app.Settings().SetTheme(&LightMoodTheme{themeService: ts})
	case ThemeAuto:
		// 根据系统主题自动选择
		if ts.isSystemDarkMode() {
			ts.app.Settings().SetTheme(&DarkMoodTheme{themeService: ts})
		} else {
			ts.app.Settings().SetTheme(&LightMoodTheme{themeService: ts})
		}
	}
}

// isSystemDarkMode 检查系统是否为深色模式
func (ts *ThemeService) isSystemDarkMode() bool {
	// 这里可以根据系统API检查深色模式
	// 暂时返回false，使用浅色模式
	return false
}

// GetThemeDisplayName 获取主题显示名称
func GetThemeDisplayName(themeType ThemeType) string {
	switch themeType {
	case ThemeLight:
		return "浅色主题"
	case ThemeDark:
		return "深色主题"
	case ThemeAuto:
		return "跟随系统"
	default:
		return "未知主题"
	}
}

// GetAllThemeTypes 获取所有主题类型
func GetAllThemeTypes() []ThemeType {
	return []ThemeType{ThemeLight, ThemeDark, ThemeAuto}
}