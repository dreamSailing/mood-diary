package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// LightMoodTheme 浅色心情主题
type LightMoodTheme struct {
	themeService *ThemeService
}

// DarkMoodTheme 深色心情主题
type DarkMoodTheme struct {
	themeService *ThemeService
}

// Color 实现fyne.Theme接口 - 浅色主题
func (t *LightMoodTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	moodTheme := t.themeService.GetCurrentMoodTheme()
	
	switch name {
	case theme.ColorNamePrimary:
		return moodTheme.PrimaryColor
	case theme.ColorNameBackground:
		return moodTheme.BackgroundColor
	case theme.ColorNameButton:
		return moodTheme.PrimaryColor
	case theme.ColorNameDisabledButton:
		return color.RGBA{200, 200, 200, 255}
	case theme.ColorNameDisabled:
		return color.RGBA{150, 150, 150, 255}
	case theme.ColorNameError:
		return color.RGBA{244, 67, 54, 255}
	case theme.ColorNameFocus:
		return moodTheme.AccentColor
	case theme.ColorNameForeground:
		return moodTheme.TextColor
	case theme.ColorNameHover:
		return t.lightenColor(moodTheme.PrimaryColor, 0.1)
	case theme.ColorNameInputBackground:
		return moodTheme.SurfaceColor
	case theme.ColorNameInputBorder:
		return color.RGBA{200, 200, 200, 255}
	case theme.ColorNameMenuBackground:
		return moodTheme.SurfaceColor
	case theme.ColorNameOverlayBackground:
		return color.RGBA{0, 0, 0, 128}
	case theme.ColorNamePlaceHolder:
		return color.RGBA{150, 150, 150, 255}
	case theme.ColorNamePressed:
		return t.darkenColor(moodTheme.PrimaryColor, 0.1)
	case theme.ColorNameScrollBar:
		return color.RGBA{200, 200, 200, 255}
	case theme.ColorNameSelection:
		return t.lightenColor(moodTheme.PrimaryColor, 0.3)
	case theme.ColorNameSeparator:
		return color.RGBA{220, 220, 220, 255}
	case theme.ColorNameShadow:
		return color.RGBA{0, 0, 0, 50}
	case theme.ColorNameSuccess:
		return color.RGBA{76, 175, 80, 255}
	case theme.ColorNameWarning:
		return color.RGBA{255, 152, 0, 255}
	default:
		return theme.DefaultTheme().Color(name, variant)
	}
}

// Color 实现fyne.Theme接口 - 深色主题
func (t *DarkMoodTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	moodTheme := t.themeService.GetCurrentMoodTheme()
	
	switch name {
	case theme.ColorNamePrimary:
		return moodTheme.PrimaryColor
	case theme.ColorNameBackground:
		return color.RGBA{33, 33, 33, 255} // 深色背景
	case theme.ColorNameButton:
		return moodTheme.PrimaryColor
	case theme.ColorNameDisabledButton:
		return color.RGBA{80, 80, 80, 255}
	case theme.ColorNameDisabled:
		return color.RGBA{120, 120, 120, 255}
	case theme.ColorNameError:
		return color.RGBA{244, 67, 54, 255}
	case theme.ColorNameFocus:
		return moodTheme.AccentColor
	case theme.ColorNameForeground:
		return color.RGBA{255, 255, 255, 255} // 白色文字
	case theme.ColorNameHover:
		return t.lightenColor(moodTheme.PrimaryColor, 0.1)
	case theme.ColorNameInputBackground:
		return color.RGBA{66, 66, 66, 255} // 深色输入框背景
	case theme.ColorNameInputBorder:
		return color.RGBA{120, 120, 120, 255}
	case theme.ColorNameMenuBackground:
		return color.RGBA{48, 48, 48, 255}
	case theme.ColorNameOverlayBackground:
		return color.RGBA{0, 0, 0, 180}
	case theme.ColorNamePlaceHolder:
		return color.RGBA{150, 150, 150, 255}
	case theme.ColorNamePressed:
		return t.darkenColor(moodTheme.PrimaryColor, 0.1)
	case theme.ColorNameScrollBar:
		return color.RGBA{120, 120, 120, 255}
	case theme.ColorNameSelection:
		return t.lightenColor(moodTheme.PrimaryColor, 0.3)
	case theme.ColorNameSeparator:
		return color.RGBA{80, 80, 80, 255}
	case theme.ColorNameShadow:
		return color.RGBA{0, 0, 0, 100}
	case theme.ColorNameSuccess:
		return color.RGBA{76, 175, 80, 255}
	case theme.ColorNameWarning:
		return color.RGBA{255, 152, 0, 255}
	default:
		return theme.DarkTheme().Color(name, variant)
	}
}

// Font 实现fyne.Theme接口 - 浅色主题
func (t *LightMoodTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

// Font 实现fyne.Theme接口 - 深色主题
func (t *DarkMoodTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DarkTheme().Font(style)
}

// Icon 实现fyne.Theme接口 - 浅色主题
func (t *LightMoodTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

// Icon 实现fyne.Theme接口 - 深色主题
func (t *DarkMoodTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DarkTheme().Icon(name)
}

// Size 实现fyne.Theme接口 - 浅色主题
func (t *LightMoodTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

// Size 实现fyne.Theme接口 - 深色主题
func (t *DarkMoodTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DarkTheme().Size(name)
}

// lightenColor 使颜色变亮
func (t *LightMoodTheme) lightenColor(c color.Color, factor float64) color.Color {
	r, g, b, a := c.RGBA()
	factor = 1 + factor
	
	newR := uint8(min(255, float64(r>>8)*factor))
	newG := uint8(min(255, float64(g>>8)*factor))
	newB := uint8(min(255, float64(b>>8)*factor))
	
	return color.RGBA{newR, newG, newB, uint8(a >> 8)}
}

// darkenColor 使颜色变暗
func (t *LightMoodTheme) darkenColor(c color.Color, factor float64) color.Color {
	r, g, b, a := c.RGBA()
	factor = 1 - factor
	
	newR := uint8(float64(r>>8) * factor)
	newG := uint8(float64(g>>8) * factor)
	newB := uint8(float64(b>>8) * factor)
	
	return color.RGBA{newR, newG, newB, uint8(a >> 8)}
}

// lightenColor 使颜色变亮 - 深色主题
func (t *DarkMoodTheme) lightenColor(c color.Color, factor float64) color.Color {
	r, g, b, a := c.RGBA()
	factor = 1 + factor
	
	newR := uint8(min(255, float64(r>>8)*factor))
	newG := uint8(min(255, float64(g>>8)*factor))
	newB := uint8(min(255, float64(b>>8)*factor))
	
	return color.RGBA{newR, newG, newB, uint8(a >> 8)}
}

// darkenColor 使颜色变暗 - 深色主题
func (t *DarkMoodTheme) darkenColor(c color.Color, factor float64) color.Color {
	r, g, b, a := c.RGBA()
	factor = 1 - factor
	
	newR := uint8(float64(r>>8) * factor)
	newG := uint8(float64(g>>8) * factor)
	newB := uint8(float64(b>>8) * factor)
	
	return color.RGBA{newR, newG, newB, uint8(a >> 8)}
}

// min 返回两个数中的较小值
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}