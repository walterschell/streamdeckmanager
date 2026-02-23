package textsegment

import (
	"image"
	"image/color"
	"image/draw"
	"log/slog"
	"sync/atomic"

	"github.com/walterschell/streamdeckmanager"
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
	text string
	x    int
	y    int
	w    int
	h    int
	cfg  *textSegmentConfig
	sd   atomic.Value // of streamdeckmanager.StreamDeck
}

// NewTextSegment creates a new TextSegment with the provided options
func NewTextSegment(x, y, w, h int, opts ...TextSegmentOption) *TextSegment {
	if w <= 0 || h <= 0 {
		panic("Width and height must be positive and non-zero")
	}
	cfg := applyTextSegmentOptions(opts...)
	return &TextSegment{
		x:   x,
		y:   y,
		w:   w,
		h:   h,
		cfg: cfg,
	}
}

func (ts *TextSegment) BoundsAbsolute() (x0, y0, x1, y1 int) {
	return ts.x, ts.y, ts.x + ts.w - 1, ts.y + ts.h - 1
}

func (ts *TextSegment) Image() (streamdeckmanager.JpegImage, error) {
	slog.Debug("Rendering TextSegment", "Text", ts.text, "x", ts.x, "y", ts.y, "w", ts.w, "h", ts.h)
	backgroundImage := image.NewRGBA(image.Rect(0, 0, ts.w, ts.h))
	draw.Draw(backgroundImage, backgroundImage.Bounds(), &image.Uniform{ts.cfg.backgroundColor}, image.Point{}, draw.Src)

	img, err := streamdeckmanager.RenderTextOnImage(backgroundImage,
		ts.text,
		ts.cfg.margin,
		ts.cfg.margin,
		ts.w-2*ts.cfg.margin,
		ts.h-2*ts.cfg.margin,
		ts.cfg.fontSize,
		streamdeckmanager.DefaultFontMustLoad(),
		ts.cfg.textColor)
	if err != nil {
		return nil, err
	}

	return streamdeckmanager.NewJpegImage(img)
}

func (ts *TextSegment) onUpdate() error {
	sdp := ts.sd.Load()
	if sdp != nil {
		sd := sdp.(streamdeckmanager.StreamDeck)
		if sd != nil {
			img, err := ts.Image()
			if err != nil {
				return err
			}
			return sd.SetBarImageSegment(ts.x, ts.y, img)
		}
	}
	return nil
}

func (ts *TextSegment) SetText(text string) error {
	ts.text = text
	ts.onUpdate()
	return nil
}

func (ts *TextSegment) SetStreamDeck(sd streamdeckmanager.StreamDeck) error {
	ts.sd.Store(sd)
	if sd != nil {
		return ts.onUpdate()
	}
	return nil
}
