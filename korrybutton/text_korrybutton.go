package korrybutton

import (
	"fmt"
	"image"
	"image/color"
	"log/slog"
	"sync/atomic"

	"github.com/walterschell/streamdeckmanager"
	"github.com/walterschell/streamdeckmanager/internal/utils"
	"github.com/walterschell/streamdeckmanager/textutils"
	"golang.org/x/image/font/opentype"
)

// A TextKorryButton is a KorryTypeButton that allows dynamically changing the text displayed on the button
type TextKorryButton struct {
	cfg              outlinedKorryButtonConfig
	text             atomic.Pointer[string]
	onButtonPress    func()
	onButtonRelease  func()
	enabled          atomic.Bool
	secondaryEnabled atomic.Bool
	screen           atomic.Pointer[streamdeckmanager.ButtonScreen]
	font             *opentype.Font
}

func NewTextKorryButton(text string, onButtonPress func(), opts ...OutlinedKorryButtonOption) (*TextKorryButton, error) {
	font, err := textutils.LoadDefaultFont()
	if err != nil {
		return nil, fmt.Errorf("failed to load default font: %w", err)
	}
	result := &TextKorryButton{
		cfg: outlinedKorryButtonConfig{
			outlineColor:      color.RGBA{R: 0, G: 255, B: 0, A: 255},
			outlineWidth:      5,
			margin:            5,                                          // Default 5px margin
			backgroundColor:   color.RGBA{R: 0, G: 0, B: 0, A: 255},       // Default black background
			textColor:         color.RGBA{R: 255, G: 255, B: 255, A: 255}, // Default white text
			disabledTextColor: color.RGBA{R: 100, G: 100, B: 100, A: 255}, // Default gray disabled text
		},
		onButtonPress: onButtonPress,
		font:          font,
	}
	result.text.Store(&text)
	// Apply options
	for _, opt := range opts {
		opt(&result.cfg)
	}
	return result, nil
}

func (b *TextKorryButton) generateDisabledImage() (streamdeckmanager.JpegImage, error) {
	screen := b.screen.Load()
	if screen == nil {
		return nil, fmt.Errorf("no screen")
	}
	dimensions := (*screen).GetDimensions()
	// Create base image with specified background color
	baseDisabledImage := image.NewRGBA(image.Rect(0, 0, dimensions.Width, dimensions.Height))
	for y := 0; y < dimensions.Height; y++ {
		for x := 0; x < dimensions.Width; x++ {
			baseDisabledImage.Set(x, y, b.cfg.backgroundColor)
		}
	}

	// Calculate text area with margins and outline safe zone
	// Text must stay clear of both margin and outline areas
	textMargin := b.cfg.margin + b.cfg.outlineWidth
	textX := textMargin
	textY := textMargin
	textWidth := dimensions.Width - (2 * textMargin)
	textHeight := dimensions.Height - (2 * textMargin)

	// Render text onto the image with margins
	baseDisabledImageWithText, err := textutils.RenderTextOnImage(baseDisabledImage, *b.text.Load(), textX, textY, textWidth, textHeight, 0, b.font, b.cfg.disabledTextColor)
	if err != nil {
		return nil, err
	}

	return streamdeckmanager.NewJpegImage(baseDisabledImageWithText)
}

func (b *TextKorryButton) generateEnabledImage() (streamdeckmanager.JpegImage, error) {
	screen := b.screen.Load()
	if screen == nil {
		return nil, fmt.Errorf("no screen")
	}
	dimensions := (*screen).GetDimensions()
	// Create base image with specified background color
	baseEnabledImage := image.NewRGBA(image.Rect(0, 0, dimensions.Width, dimensions.Height))
	for y := 0; y < dimensions.Height; y++ {
		for x := 0; x < dimensions.Width; x++ {
			baseEnabledImage.Set(x, y, b.cfg.backgroundColor)
		}
	}

	// Calculate text area with margins and outline safe zone
	// Text must stay clear of both margin and outline areas
	textMargin := b.cfg.margin + b.cfg.outlineWidth
	textX := textMargin
	textY := textMargin
	textWidth := dimensions.Width - (2 * textMargin)
	textHeight := dimensions.Height - (2 * textMargin)

	// Render text onto the image with margins
	baseEnabledImageWithText, err := textutils.RenderTextOnImage(baseEnabledImage, *b.text.Load(), textX, textY, textWidth, textHeight, 0, b.font, b.cfg.textColor)
	if err != nil {
		return nil, err
	}

	if b.secondaryEnabled.Load() {
		// Draw outline if secondary LED is enabled
		baseEnabledImageWithText = utils.DrawOutline(baseEnabledImageWithText, b.cfg.outlineColor, b.cfg.outlineWidth)
	}

	return streamdeckmanager.NewJpegImage(baseEnabledImageWithText)
}

func (b *TextKorryButton) render() error {
	screenPtr := b.screen.Load()
	if screenPtr == nil {
		return nil
	}
	screen := *screenPtr
	if screen == nil {
		return nil
	}
	enabled := b.enabled.Load()
	if enabled {
		enabledImage, err := b.generateEnabledImage()
		if err != nil {
			return err
		}
		return screen.SetImage(enabledImage)
	} else {
		disabledImage, err := b.generateDisabledImage()
		if err != nil {
			return err
		}
		return screen.SetImage(disabledImage)
	}
}

func (b *TextKorryButton) SetButtonEnabledLED(enabled bool) error {
	b.enabled.Store(enabled)
	return b.render()
}

func (b *TextKorryButton) SetSecondaryLED(on bool) error {
	if !b.enabled.Load() {
		// Secondary LED only works when main LED is on
		slog.Warn("Secondary LED cannot be set when main LED is off")
		return nil
	}
	b.secondaryEnabled.Store(on)
	return b.render()
}

func (b *TextKorryButton) SetText(newText string) error {
	b.text.Store(&newText)
	return b.render()
}

func (b *TextKorryButton) SetUnderlyingButtonScreen(scrn streamdeckmanager.ButtonScreen) {
	if scrn == nil {
		b.screen.Store(nil)
		return
	}
	b.screen.Store(&scrn)
	err := b.render()
	if err != nil {
		slog.Error("Failed to render button image", "error", err)
	}
}

func (b *TextKorryButton) HandleButtonPress() {
	b.onButtonPress()
}

func (b *TextKorryButton) HandleButtonRelease() {
	if b.cfg.onButtonRelease != nil {
		b.cfg.onButtonRelease()
	}
}

var _ KorryTypeButton = (*TextKorryButton)(nil)
