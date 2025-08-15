package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)







// GetMoodDisplayName 获取心情的显示名称（可以用于国际化）
func GetMoodDisplayName(moodType string) string {
	// 目前直接返回原名称，后续可以扩展为支持多语言
	return moodType
}

// GetMoodIntensityColor 根据强度获取颜色
func GetMoodIntensityColor(intensity int) string {
	switch {
	case intensity <= 2:
		return "#C8C8C8" // 浅灰色
	case intensity <= 4:
		return "#FFFF96" // 浅黄色
	case intensity <= 6:
		return "#FFC864" // 橙色
	case intensity <= 8:
		return "#FF9664" // 深橙色
	default:
		return "#FF6464" // 红色
	}
}

// CreateIntensityBar 创建强度条
func CreateIntensityBar(intensity int) fyne.CanvasObject {
	// 创建进度条
	progressBar := widget.NewProgressBar()
	progressBar.SetValue(float64(intensity) / 10.0)
	
	return progressBar
}