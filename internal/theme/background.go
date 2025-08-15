package theme

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"mood-diary/internal/models"
)

// GradientDirection 渐变方向
type GradientDirection int

const (
	GradientVertical GradientDirection = iota
	GradientHorizontal
	GradientDiagonal
	GradientRadial
)

// BackgroundConfig 背景配置
type BackgroundConfig struct {
	Mood      models.MoodType
	Intensity int
	Direction GradientDirection
	Animated  bool
}

// MoodBackground 心情背景组件
type MoodBackground struct {
	widget.BaseWidget
	themeService *ThemeService
	config       *BackgroundConfig
	gradient     *canvas.LinearGradient
	radialGrad   *canvas.RadialGradient
	content      fyne.CanvasObject
}

// NewMoodBackground 创建心情背景
func NewMoodBackground(themeService *ThemeService, content fyne.CanvasObject) *MoodBackground {
	mb := &MoodBackground{
		themeService: themeService,
		content:      content,
		config: &BackgroundConfig{
			Mood:      models.MoodNeutral,
			Intensity: 5,
			Direction: GradientVertical,
			Animated:  false,
		},
	}
	
	mb.ExtendBaseWidget(mb)
	mb.updateBackground()
	
	return mb
}

// SetMood 设置心情
func (mb *MoodBackground) SetMood(mood models.MoodType, intensity int) {
	mb.config.Mood = mood
	mb.config.Intensity = intensity
	mb.updateBackground()
	mb.Refresh()
}

// SetDirection 设置渐变方向
func (mb *MoodBackground) SetDirection(direction GradientDirection) {
	mb.config.Direction = direction
	mb.updateBackground()
	mb.Refresh()
}

// SetAnimated 设置是否启用动画
func (mb *MoodBackground) SetAnimated(animated bool) {
	mb.config.Animated = animated
	mb.updateBackground()
	mb.Refresh()
}

// CreateRenderer 实现fyne.Widget接口
func (mb *MoodBackground) CreateRenderer() fyne.WidgetRenderer {
	return &moodBackgroundRenderer{
		background: mb,
		objects:    []fyne.CanvasObject{},
	}
}

// updateBackground 更新背景
func (mb *MoodBackground) updateBackground() {
	moodTheme := mb.themeService.GetMoodTheme(mb.config.Mood)
	
	// 根据强度调整颜色
	startColor := mb.adjustColorIntensity(moodTheme.GradientStart, mb.config.Intensity)
	endColor := mb.adjustColorIntensity(moodTheme.GradientEnd, mb.config.Intensity)
	
	switch mb.config.Direction {
	case GradientVertical:
		mb.gradient = canvas.NewLinearGradient(startColor, endColor, 90)
		mb.radialGrad = nil
	case GradientHorizontal:
		mb.gradient = canvas.NewLinearGradient(startColor, endColor, 0)
		mb.radialGrad = nil
	case GradientDiagonal:
		mb.gradient = canvas.NewLinearGradient(startColor, endColor, 45)
		mb.radialGrad = nil
	case GradientRadial:
		mb.gradient = nil
		mb.radialGrad = canvas.NewRadialGradient(startColor, endColor)
		mb.radialGrad.CenterOffsetX = 0.5
		mb.radialGrad.CenterOffsetY = 0.5
	}
}

// adjustColorIntensity 根据强度调整颜色
func (mb *MoodBackground) adjustColorIntensity(c color.Color, intensity int) color.Color {
	r, g, b, a := c.RGBA()
	
	// 强度范围 1-10，5为正常
	factor := float64(intensity) / 5.0
	if factor > 2.0 {
		factor = 2.0
	}
	if factor < 0.2 {
		factor = 0.2
	}
	
	newR := uint8(math.Min(255, float64(r>>8)*factor))
	newG := uint8(math.Min(255, float64(g>>8)*factor))
	newB := uint8(math.Min(255, float64(b>>8)*factor))
	
	return color.RGBA{newR, newG, newB, uint8(a >> 8)}
}

// moodBackgroundRenderer 背景渲染器
type moodBackgroundRenderer struct {
	background *MoodBackground
	objects    []fyne.CanvasObject
}

// Layout 实现fyne.WidgetRenderer接口
func (r *moodBackgroundRenderer) Layout(size fyne.Size) {
	if r.background.gradient != nil {
		r.background.gradient.Resize(size)
	}
	if r.background.radialGrad != nil {
		r.background.radialGrad.Resize(size)
	}
	
	if r.background.content != nil {
		r.background.content.Resize(size)
	}
}

// MinSize 实现fyne.WidgetRenderer接口
func (r *moodBackgroundRenderer) MinSize() fyne.Size {
	if r.background.content != nil {
		return r.background.content.MinSize()
	}
	return fyne.NewSize(200, 200)
}

// Refresh 实现fyne.WidgetRenderer接口
func (r *moodBackgroundRenderer) Refresh() {
	r.objects = []fyne.CanvasObject{}
	
	// 添加背景
	if r.background.gradient != nil {
		r.objects = append(r.objects, r.background.gradient)
	} else if r.background.radialGrad != nil {
		r.objects = append(r.objects, r.background.radialGrad)
	}
	
	// 添加内容
	if r.background.content != nil {
		r.objects = append(r.objects, r.background.content)
	}
	
	canvas.Refresh(r.background)
}

// Objects 实现fyne.WidgetRenderer接口
func (r *moodBackgroundRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

// Destroy 实现fyne.WidgetRenderer接口
func (r *moodBackgroundRenderer) Destroy() {
	// 清理资源
}

// CreateMoodBackgroundContainer 创建带心情背景的容器
func CreateMoodBackgroundContainer(themeService *ThemeService, content fyne.CanvasObject, mood models.MoodType, intensity int) *fyne.Container {
	background := NewMoodBackground(themeService, content)
	background.SetMood(mood, intensity)
	
	return container.NewWithoutLayout(background)
}

// CreateAnimatedMoodBackground 创建动画心情背景
func CreateAnimatedMoodBackground(themeService *ThemeService, content fyne.CanvasObject) *MoodBackground {
	background := NewMoodBackground(themeService, content)
	background.SetAnimated(true)
	return background
}

// GetGradientDirectionName 获取渐变方向名称
func GetGradientDirectionName(direction GradientDirection) string {
	switch direction {
	case GradientVertical:
		return "垂直渐变"
	case GradientHorizontal:
		return "水平渐变"
	case GradientDiagonal:
		return "对角渐变"
	case GradientRadial:
		return "径向渐变"
	default:
		return "未知渐变"
	}
}

// GetAllGradientDirections 获取所有渐变方向
func GetAllGradientDirections() []GradientDirection {
	return []GradientDirection{
		GradientVertical,
		GradientHorizontal,
		GradientDiagonal,
		GradientRadial,
	}
}