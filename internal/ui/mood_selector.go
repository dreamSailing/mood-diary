package ui

import (
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/models"
)

// MoodSelector 心情选择器
type MoodSelector struct {
	app          *App
	moodButtons  map[string]*widget.Button
	selectedMood string
	intensitySlider *widget.Slider
	intensityLabel  *widget.Label
	OnMoodChanged   func(mood models.MoodType, intensity int) // 心情改变回调
}

// NewMoodSelector 创建心情选择器
func NewMoodSelector(app *App) *MoodSelector {
	return &MoodSelector{
		app:         app,
		moodButtons: make(map[string]*widget.Button),
	}
}

// Build 构建心情选择器界面
func (m *MoodSelector) Build() fyne.CanvasObject {
	// 获取所有心情类型
	moodTypes := models.GetAllMoodTypes()
	
	// 创建心情按钮网格
	moodGrid := container.NewGridWithColumns(3)
	
	for _, mood := range moodTypes {
		moodStr := string(mood)
		moodButton := m.createMoodButton(moodStr)
		m.moodButtons[moodStr] = moodButton
		moodGrid.Add(moodButton)
	}
	
	// 创建强度滑块
	m.intensitySlider = widget.NewSlider(1, 10)
	m.intensitySlider.SetValue(5)
	m.intensitySlider.Step = 1
	m.intensitySlider.OnChanged = func(value float64) {
		m.intensityLabel.SetText(m.getIntensityText(int(value)))
		// 触发回调
		if m.OnMoodChanged != nil && m.selectedMood != "" {
			m.OnMoodChanged(models.MoodType(m.selectedMood), int(value))
		}
	}
	
	m.intensityLabel = widget.NewLabel(m.getIntensityText(5))
	
	// 创建强度选择区域
	intensityContainer := container.NewVBox(
		widget.NewLabel("情感强度:"),
		m.intensitySlider,
		m.intensityLabel,
	)
	
	// 创建重置按钮
	resetButton := widget.NewButton("重置选择", func() {
		m.Reset()
	})
	resetButton.Importance = widget.LowImportance
	
	// 组合所有组件
	return container.NewVBox(
		widget.NewLabel("选择当前心情:"),
		container.NewPadded(),
		moodGrid,
		container.NewPadded(),
		intensityContainer,
		container.NewPadded(),
		resetButton,
	)
}

// createMoodButton 创建心情按钮
func (m *MoodSelector) createMoodButton(mood string) *widget.Button {
	// 创建按钮
	button := widget.NewButton(mood, func() {
		m.selectMood(mood)
	})
	
	// 设置按钮样式（这里简化处理，实际可以自定义样式）
	button.Resize(fyne.NewSize(80, 40))
	
	return button
}

// selectMood 选择心情
func (m *MoodSelector) selectMood(mood string) {
	// 重置所有按钮状态
	for _, button := range m.moodButtons {
		button.Importance = widget.MediumImportance
	}
	
	// 设置选中按钮的状态
	if selectedButton, exists := m.moodButtons[mood]; exists {
		selectedButton.Importance = widget.HighImportance
		m.selectedMood = mood
	}
	
	// 刷新按钮显示
	for _, button := range m.moodButtons {
		button.Refresh()
	}
	
	// 触发回调
	if m.OnMoodChanged != nil {
		m.OnMoodChanged(models.MoodType(m.selectedMood), m.GetIntensity())
	}
}

// GetSelectedMood 获取选中的心情
func (m *MoodSelector) GetSelectedMood() string {
	return m.selectedMood
}

// GetIntensity 获取情感强度
func (m *MoodSelector) GetIntensity() int {
	if m.intensitySlider == nil {
		return 5
	}
	return int(m.intensitySlider.Value)
}

// Reset 重置选择
func (m *MoodSelector) Reset() {
	// 重置选中状态
	m.selectedMood = ""
	
	// 重置所有按钮状态
	for _, button := range m.moodButtons {
		button.Importance = widget.MediumImportance
		button.Refresh()
	}
	
	// 重置强度滑块
	if m.intensitySlider != nil {
		m.intensitySlider.SetValue(5)
	}
	
	if m.intensityLabel != nil {
		m.intensityLabel.SetText(m.getIntensityText(5))
	}
	
	// 触发回调
	if m.OnMoodChanged != nil {
		m.OnMoodChanged("", 5)
	}
}

// SetMood 设置心情（用于编辑时回显）
func (m *MoodSelector) SetMood(mood string, intensity int) {
	m.selectMood(mood)
	
	if m.intensitySlider != nil {
		m.intensitySlider.SetValue(float64(intensity))
	}
	
	if m.intensityLabel != nil {
		m.intensityLabel.SetText(m.getIntensityText(intensity))
	}
}

// getIntensityText 获取强度描述文本
func (m *MoodSelector) getIntensityText(intensity int) string {
	switch {
	case intensity <= 2:
		return "很轻微"
	case intensity <= 4:
		return "轻微"
	case intensity <= 6:
		return "中等"
	case intensity <= 8:
		return "强烈"
	default:
		return "非常强烈"
	}
}

// CreateMoodIndicator 创建心情指示器（用于显示）
func CreateMoodIndicator(mood string, size float32) fyne.CanvasObject {
	if mood == "" {
		return widget.NewLabel("未选择")
	}
	
	// 获取心情颜色
	moodColorStr := models.GetMoodColor(models.MoodType(mood))
	moodColor := parseHexColor(moodColorStr)
	
	// 创建彩色圆圈
	circle := canvas.NewCircle(moodColor)
	circle.Resize(fyne.NewSize(size, size))
	
	// 创建心情文本
	label := widget.NewLabel(mood)
	label.Alignment = fyne.TextAlignCenter
	
	// 组合显示
	return container.NewVBox(
		container.NewHBox(
			layout.NewSpacer(),
			circle,
			layout.NewSpacer(),
		),
		label,
	)
}

// CreateMoodBadge 创建心情徽章（紧凑显示）
func CreateMoodBadge(mood string) fyne.CanvasObject {
	if mood == "" {
		return widget.NewLabel("-")
	}
	
	// 获取心情颜色
	moodColorStr := models.GetMoodColor(models.MoodType(mood))
	moodColor := parseHexColor(moodColorStr)
	
	// 创建小圆点
	dot := canvas.NewCircle(moodColor)
	dot.Resize(fyne.NewSize(12, 12))
	
	// 创建文本
	label := widget.NewLabel(mood)
	
	// 水平排列
	return container.NewHBox(
		dot,
		label,
	)
}

// GetMoodEmoji 获取心情对应的表情符号
func GetMoodEmoji(mood string) string {
	emojiMap := map[string]string{
		"开心":   "😊",
		"兴奋":   "😃",
		"平静":   "😌",
		"放松":   "😎",
		"满足":   "😌",
		"悲伤":   "😢",
		"沮丧":   "😞",
		"愤怒":   "😠",
		"焦虑":   "😰",
		"紧张":   "😬",
		"困惑":   "😕",
		"疲惫":   "😴",
		"无聊":   "😑",
		"惊讶":   "😲",
		"感激":   "🙏",
		"希望":   "🌟",
		"孤独":   "😔",
		"恐惧":   "😨",
		"羞愧":   "😳",
		"内疚":   "😓",
		"嫉妒":   "😒",
		"骄傲":   "😤",
		"爱":    "❤️",
		"讨厌":   "😤",
		"失望":   "😞",
		"后悔":   "😔",
		"尴尬":   "😅",
		"同情":   "🥺",
		"怀疑":   "🤔",
		"乐观":   "😄",
	}
	
	if emoji, exists := emojiMap[mood]; exists {
		return emoji
	}
	return "😐" // 默认表情
}

// parseHexColor 解析十六进制颜色字符串为color.Color
func parseHexColor(hexColor string) color.Color {
	// 移除 # 前缀
	hexColor = strings.TrimPrefix(hexColor, "#")
	
	// 如果是3位颜色，扩展为6位
	if len(hexColor) == 3 {
		hexColor = string(hexColor[0]) + string(hexColor[0]) +
			string(hexColor[1]) + string(hexColor[1]) +
			string(hexColor[2]) + string(hexColor[2])
	}
	
	// 解析RGB值
	if len(hexColor) == 6 {
		if r, err := strconv.ParseUint(hexColor[0:2], 16, 8); err == nil {
			if g, err := strconv.ParseUint(hexColor[2:4], 16, 8); err == nil {
				if b, err := strconv.ParseUint(hexColor[4:6], 16, 8); err == nil {
					return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
				}
			}
		}
	}
	
	// 默认返回灰色
	return color.RGBA{R: 128, G: 128, B: 128, A: 255}
}