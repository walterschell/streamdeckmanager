package textsegment

import (
	"image"
	"image/color"
	"image/draw"
	"sync/atomic"

	"github.com/walterschell/streamdeckmanager"
	"github.com/walterschell/streamdeckmanager/textutils"
	"github.com/walterschell/streamdeckmanager/touchbar"
)

type textSegmentConfig struct {
	backgroundColor color.Color
	textColor       color.Color
	fontSize        float64
	margin          int
}

type TextSegmentOption func(*textSegmentConfig)

func WithBackgroundColor(c color.Color) TextSegmentOption {
	return func(cfg *textSegmentConfig) {
		cfg.backgroundColor = c
	}
}

func WithTextColor(c color.Color) TextSegmentOption {
	return func(cfg *textSegmentConfig) {
		cfg.textColor = c
	}
}

func WithFontSize(size float64) TextSegmentOption {
	return func(cfg *textSegmentConfig) {
		cfg.fontSize = size
	}
}

func WithMargin(margin int) TextSegmentOption {
	return func(cfg *textSegmentConfig) {
		cfg.margin = margin
	}
}

func defaultTextSegmentConfig() *textSegmentConfig {
	return &textSegmentConfig{
		backgroundColor: color.Black,
		textColor:       color.White,
		fontSize:        20,
		margin:          4,
	}
}
func applyTextSegmentOptions(opts ...TextSegmentOption) *textSegmentConfig {
	cfg := defaultTextSegmentConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

type TextSegment struct {
	text       atomic.Pointer[string]
	dimensions streamdeckmanager.ScreenDimensions
	cfg        *textSegmentConfig
	segment    *touchbar.ScreenSegment
}

// NewTextSegment creates a new TextSegment with the provided options
func NewTextSegment(segment *touchbar.ScreenSegment, opts ...TextSegmentOption) *TextSegment {

	cfg := applyTextSegmentOptions(opts...)
	return &TextSegment{
		dimensions: segment.Dimensions(),
		cfg:        cfg,
		segment:    segment,
	}
}

func (ts *TextSegment) Image() (streamdeckmanager.JpegImage, error) {
	text := ts.text.Load()
	if text == nil {
		text = new(string)
		*text = ""
	}
	backgroundImage := image.NewRGBA(ts.dimensions.Rect())
	draw.Draw(backgroundImage, backgroundImage.Bounds(), &image.Uniform{ts.cfg.backgroundColor}, image.Point{}, draw.Src)

	img, err := textutils.RenderTextOnImage(backgroundImage,
		*text,
		ts.cfg.margin,
		ts.cfg.margin,
		ts.dimensions.Width-2*ts.cfg.margin,
		ts.dimensions.Height-2*ts.cfg.margin,
		ts.cfg.fontSize,
		textutils.DefaultFontMustLoad(),
		ts.cfg.textColor)
	if err != nil {
		return nil, err
	}

	return streamdeckmanager.NewJpegImage(img)
}

func (ts *TextSegment) SetText(text string) error {
	ts.text.Store(&text)
	img, err := ts.Image()
	if err != nil {
		return err
	}
	return ts.segment.UpdateImage(img)
}
