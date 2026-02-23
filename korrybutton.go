package streamdeckmanager

// This file defines the KorryTypeButton, which is a specialized button type for Stream Deck devices that supports two LED states (main and secondary).
// The KorryTypeButton can be used to create buttons that have a primary enabled/disabled state (main LED) and an additional secondary state (secondary LED)
// that can be used for features like indicating an active status or alert condition.

import (
	"fmt"
	"image"
	"image/color"
	"log/slog"
	"sync/atomic"
)

// KorryTypeButton is an interface that extends ImageButton with additional methods for controlling the main and secondary LED states.
type KorryTypeButton interface {
	ImageButton
	// SetButtonEnabledLED controls the main LED state of the button. When enabled is true, the main LED is on; when false, it is off.
	SetButtonEnabledLED(enabled bool) error
	// SetSecondaryLED controls the secondary LED state of the button. This can only be set when the main LED is enabled.
	// When on is true, the secondary LED is on; when false, it is off. If the main LED is off, this method should not have any effect.
	SetSecondaryLED(on bool) error
}

func newBlackImage(dimX, dimY int) *image.RGBA {
	rect := image.Rect(0, 0, dimX, dimY)
	img := image.NewRGBA(rect)
	black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	for y := range dimY {
		for x := range dimX {
			img.Set(x, y, black)
		}
	}
	return img
}

func drawOutline(src image.Image, outlineColor color.Color, outlineWidth int) image.Image {
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)
	// Copy the original image to the destination
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dst.Set(x, y, src.At(x, y))

			if x < bounds.Min.X+outlineWidth || x >= bounds.Max.X-outlineWidth ||
				y < bounds.Min.Y+outlineWidth || y >= bounds.Max.Y-outlineWidth {
				dst.Set(x, y, outlineColor)
			}
		}
	}
	return dst
}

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
	screen            atomic.Pointer[ButtonScreen]
	enabledImage      JpegImage
	disabledImage     JpegImage
	secondaryImage    JpegImage
	onButtonPress     func()
	onBottonRelease   func()
}

type outlinedKorryButtonConfig struct {
	baseDisabledImage image.Image
	outlineColor      color.Color
	outlineWidth      int
	onButtonRelease   func()
	margin            int         // New margin configuration
	backgroundColor   color.Color // Background color for text buttons
	textColor         color.Color // Text color
	disabledTextColor color.Color // Disabled text color
}

type OutlinedKorryButtonOption func(*outlinedKorryButtonConfig)

func WithBaseDisabledImage(img image.Image) OutlinedKorryButtonOption {
	return func(cfg *outlinedKorryButtonConfig) {
		cfg.baseDisabledImage = img
	}
}
func WithOutlineColor(c color.Color) OutlinedKorryButtonOption {
	return func(cfg *outlinedKorryButtonConfig) {
		cfg.outlineColor = c
	}
}

func WithOutlineWidth(w int) OutlinedKorryButtonOption {
	return func(cfg *outlinedKorryButtonConfig) {
		cfg.outlineWidth = w
	}
}

func WithOnButtonRelease(onButtonRelease func()) OutlinedKorryButtonOption {
	return func(cfg *outlinedKorryButtonConfig) {
		cfg.onButtonRelease = onButtonRelease
	}
}

func WithMargin(margin int) OutlinedKorryButtonOption {
	return func(cfg *outlinedKorryButtonConfig) {
		cfg.margin = margin
	}
}

func WithBackgroundColor(c color.Color) OutlinedKorryButtonOption {
	return func(cfg *outlinedKorryButtonConfig) {
		cfg.backgroundColor = c
	}
}

func WithTextColor(c color.Color) OutlinedKorryButtonOption {
	return func(cfg *outlinedKorryButtonConfig) {
		cfg.textColor = c
	}
}

func WithDisabledTextColor(c color.Color) OutlinedKorryButtonOption {
	return func(cfg *outlinedKorryButtonConfig) {
		cfg.disabledTextColor = c
	}
}

func NewOutlinedKorryButton(onButtonPress func(), baseEnabledImage image.Image, opts ...OutlinedKorryButtonOption) *OutlinedKorryButton {
	cfg := &outlinedKorryButtonConfig{
		outlineColor: color.RGBA{R: 255, G: 255, B: 255, A: 255},
		outlineWidth: 5,
	}
	for _, opt := range opts {
		opt(cfg)
	}
	if cfg.baseDisabledImage == nil {
		cfg.baseDisabledImage = newBlackImage(baseEnabledImage.Bounds().Dx(), baseEnabledImage.Bounds().Dy())
	}

	enabledImage, err := NewJpegImage(baseEnabledImage)
	if err != nil {
		return nil
	}

	disabledImage, err := NewJpegImage(cfg.baseDisabledImage)
	if err != nil {
		return nil
	}

	computedSecondaryImage := drawOutline(baseEnabledImage, cfg.outlineColor, cfg.outlineWidth)
	secondaryImage, err := NewJpegImage(computedSecondaryImage)
	if err != nil {
		return nil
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
		onBottonRelease:   cfg.onButtonRelease,
	}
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

func (b *OutlinedKorryButton) SetUnderlyingButtonScreen(scrn ButtonScreen) {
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
	if b.onBottonRelease != nil {
		b.onBottonRelease()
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
func NewOutlinedKorryButtonFromText(onButtonPress func(), text string, dimensions ScreenDimensions, opts ...OutlinedKorryButtonOption) (*OutlinedKorryButton, error) {
	// Configure options
	cfg := &outlinedKorryButtonConfig{
		outlineColor:    color.RGBA{R: 255, G: 255, B: 255, A: 255},
		outlineWidth:    5,
		margin:          5,                                          // Default no margin
		backgroundColor: color.RGBA{R: 75, G: 75, B: 75, A: 255},    // Default black background
		textColor:       color.RGBA{R: 255, G: 255, B: 255, A: 255}, // Default white text
	}
	for _, opt := range opts {
		opt(cfg)
	}

	parsedFont, err := LoadDefaultFont()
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
	baseEnabledImageWithText, err := RenderTextOnImage(baseEnabledImage, text, textX, textY, textWidth, textHeight, 0, parsedFont, cfg.textColor)
	if err != nil {
		return nil, err
	}

	return NewOutlinedKorryButton(onButtonPress, baseEnabledImageWithText, opts...), nil
}

// A TextKorryButton is a KorryTypeButton that allows dynamically changing the text displayed on the button
type TextKorryButton struct {
	cfg              outlinedKorryButtonConfig
	text             string
	onButtonPress    func()
	onButtonRelease  func()
	enabled          atomic.Bool
	secondaryEnabled atomic.Bool
	screen           atomic.Pointer[ButtonScreen]
}

func NewTextKorryButton(text string, onButtonPress func(), opts ...OutlinedKorryButtonOption) (*TextKorryButton, error) {
	result := &TextKorryButton{
		cfg: outlinedKorryButtonConfig{
			outlineColor:      color.RGBA{R: 0, G: 255, B: 0, A: 255},
			outlineWidth:      5,
			margin:            5,                                          // Default no margin
			backgroundColor:   color.RGBA{R: 0, G: 0, B: 0, A: 255},       // Default black background
			textColor:         color.RGBA{R: 255, G: 255, B: 255, A: 255}, // Default white text
			disabledTextColor: color.RGBA{R: 100, G: 100, B: 100, A: 255}, // Default gray disabled text
		},
		text:          text,
		onButtonPress: onButtonPress,
	}
	// Apply options
	for _, opt := range opts {
		opt(&result.cfg)
	}
	return result, nil
}

func (b *TextKorryButton) generateDisabledImage() (JpegImage, error) {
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

	parsedFont, err := LoadDefaultFont()
	if err != nil {
		return nil, err
	}

	// Render text onto the image with margins
	baseDisabledImageWithText, err := RenderTextOnImage(baseDisabledImage, b.text, textX, textY, textWidth, textHeight, 0, parsedFont, b.cfg.disabledTextColor)
	if err != nil {
		return nil, err
	}

	return NewJpegImage(baseDisabledImageWithText)
}

func (b *TextKorryButton) generateEnabledImage() (JpegImage, error) {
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

	parsedFont, err := LoadDefaultFont()
	if err != nil {
		return nil, err
	}

	// Render text onto the image with margins
	baseEnabledImageWithText, err := RenderTextOnImage(baseEnabledImage, b.text, textX, textY, textWidth, textHeight, 0, parsedFont, b.cfg.textColor)
	if err != nil {
		return nil, err
	}

	if b.secondaryEnabled.Load() {
		// Draw outline if secondary LED is enabled
		baseEnabledImageWithText = drawOutline(baseEnabledImageWithText, b.cfg.outlineColor, b.cfg.outlineWidth)
	}

	return NewJpegImage(baseEnabledImageWithText)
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
	b.text = newText
	return b.render()
}

func (b *TextKorryButton) SetUnderlyingButtonScreen(scrn ButtonScreen) {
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
