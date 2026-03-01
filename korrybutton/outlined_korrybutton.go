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
)

// OutlinedKorryButton is a concrete implementation of the KorryTypeButton interface
// With the secondary LED implemented as an outline around the button image.
// When the secondary LED is on, an outline is drawn around the button using the specified color and width.
type OutlinedKorryButton struct {
	cfg               outlinedKorryButtonConfig
	baseEnabledImage  image.Image
	baseDisabledImage image.Image
	outlineColor      color.Color
	outlineWidth      int
	enabled           atomic.Bool
	secondaryEnabled  atomic.Bool
	screen            atomic.Pointer[streamdeckmanager.ButtonScreen]
	enabledImage      streamdeckmanager.JpegImage
	disabledImage     streamdeckmanager.JpegImage
	secondaryImage    streamdeckmanager.JpegImage
	onButtonPress     func()
	onButtonRelease   func()
}

func NewOutlinedKorryButton(onButtonPress func(), baseEnabledImage image.Image, opts ...OutlinedKorryButtonOption) (*OutlinedKorryButton, error) {
	cfg := &outlinedKorryButtonConfig{
		outlineColor: color.RGBA{R: 255, G: 255, B: 255, A: 255},
		outlineWidth: 5,
	}
	for _, opt := range opts {
		opt(cfg)
	}
	if cfg.baseDisabledImage == nil {
		cfg.baseDisabledImage = utils.NewBlackImage(baseEnabledImage.Bounds().Dx(), baseEnabledImage.Bounds().Dy())
	}

	enabledImage, err := streamdeckmanager.NewJpegImage(baseEnabledImage)
	if err != nil {
		return nil, fmt.Errorf("failed to encode enabled image: %w", err)
	}

	disabledImage, err := streamdeckmanager.NewJpegImage(cfg.baseDisabledImage)
	if err != nil {
		return nil, fmt.Errorf("failed to encode disabled image: %w", err)
	}

	computedSecondaryImage := utils.DrawOutline(baseEnabledImage, cfg.outlineColor, cfg.outlineWidth)
	secondaryImage, err := streamdeckmanager.NewJpegImage(computedSecondaryImage)
	if err != nil {
		return nil, fmt.Errorf("failed to encode secondary image: %w", err)
	}

	return &OutlinedKorryButton{
		baseEnabledImage:  baseEnabledImage,
		baseDisabledImage: cfg.baseDisabledImage,
		outlineColor:      cfg.outlineColor,
		outlineWidth:      cfg.outlineWidth,
		enabledImage:      enabledImage,
		disabledImage:     disabledImage,
		secondaryImage:    secondaryImage,
		onButtonPress:     onButtonPress,
		onButtonRelease:   cfg.onButtonRelease,
	}, nil
}

func (b *OutlinedKorryButton) render() error {
	screenPtr := b.screen.Load()
	if screenPtr == nil {
		return nil
	}
	screen := *screenPtr
	if screen == nil {
		return nil
	}
	enabled := b.enabled.Load()
	secondaryEnabled := b.secondaryEnabled.Load()
	if enabled && secondaryEnabled {
		return screen.SetImage(b.secondaryImage)
	} else if enabled {
		return screen.SetImage(b.enabledImage)
	} else {
		return screen.SetImage(b.disabledImage)
	}
}

func (b *OutlinedKorryButton) SetButtonEnabledLED(enabled bool) error {
	b.enabled.Store(enabled)
	if !enabled {
		// If main LED is off, secondary LED must also be off
		b.secondaryEnabled.Store(false)
	}
	return b.render()
}

func (b *OutlinedKorryButton) SetSecondaryLED(on bool) error {
	if !b.enabled.Load() {
		// Secondary LED only works when main LED is on
		slog.Warn("Secondary LED cannot be set when main LED is off")
		return nil
	}
	b.secondaryEnabled.Store(on)
	return b.render()
}

func (b *OutlinedKorryButton) SetUnderlyingButtonScreen(scrn streamdeckmanager.ButtonScreen) {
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

func (b *OutlinedKorryButton) HandleButtonPress() {
	b.onButtonPress()
}

func (b *OutlinedKorryButton) HandleButtonRelease() {
	if b.onButtonRelease != nil {
		b.onButtonRelease()
	}
}

// NewOutlinedKorryButtonFromText creates a Korry button with text and configurable options including margins
// Example usage:
//
//	button, err := NewOutlinedKorryButtonFromText(
//	    func() { fmt.Println("Button pressed!") },
//	    "HELLO",
//	    WithMargin(10),
//	    WithBackgroundColor(color.RGBA{0, 100, 200, 255}), // Blue background
//	    WithTextColor(color.RGBA{255, 255, 255, 255}),     // White text
//	    WithOutlineColor(color.RGBA{255, 0, 0, 255}),      // Red outline
//	    WithOutlineWidth(3),
//	)
func NewOutlinedKorryButtonFromText(onButtonPress func(), text string, dimensions streamdeckmanager.ScreenDimensions, opts ...OutlinedKorryButtonOption) (*OutlinedKorryButton, error) {
	// Configure options
	cfg := &outlinedKorryButtonConfig{
		outlineColor:    color.RGBA{R: 255, G: 255, B: 255, A: 255},
		outlineWidth:    5,
		margin:          5,                                          // Default 5px margin
		backgroundColor: color.RGBA{R: 75, G: 75, B: 75, A: 255},    // Default gray background
		textColor:       color.RGBA{R: 255, G: 255, B: 255, A: 255}, // Default white text
	}
	for _, opt := range opts {
		opt(cfg)
	}

	parsedFont, err := textutils.LoadDefaultFont()
	if err != nil {
		return nil, err
	}

	// Create base image with specified background color
	baseEnabledImage := image.NewRGBA(dimensions.Rect())
	for y := range dimensions.Height {
		for x := range dimensions.Width {
			baseEnabledImage.Set(x, y, cfg.backgroundColor)
		}
	}
	// Calculate text area with margins and outline safe zone
	// Text must stay clear of both margin and outline areas
	textMargin := cfg.margin + cfg.outlineWidth
	textX := textMargin
	textY := textMargin
	textWidth := dimensions.Width - (2 * textMargin)
	textHeight := dimensions.Height - (2 * textMargin)

	// Render text onto the image with margins
	baseEnabledImageWithText, err := textutils.RenderTextOnImage(baseEnabledImage, text, textX, textY, textWidth, textHeight, 0, parsedFont, cfg.textColor)
	if err != nil {
		return nil, err
	}

	return NewOutlinedKorryButton(onButtonPress, baseEnabledImageWithText, opts...)
}

var _ KorryTypeButton = (*OutlinedKorryButton)(nil)
