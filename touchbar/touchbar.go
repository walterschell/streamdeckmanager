package touchbar

import (
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/walterschell/streamdeckmanager"
)

type ScreenSegment struct {
	x              int
	y              int
	w              int
	h              int
	lastImage      atomic.Pointer[streamdeckmanager.JpegImage]
	screenTouchBar *ScreenTouchBar
}

func (ss *ScreenSegment) Dimensions() streamdeckmanager.ScreenDimensions {
	return streamdeckmanager.ScreenDimensions{
		Width:  ss.w,
		Height: ss.h,
	}
}

func (ss *ScreenSegment) UpdateImage(img streamdeckmanager.JpegImage) error {
	if img == nil {
		return fmt.Errorf("nil image")
	}

	if img.Width() > ss.w {
		return fmt.Errorf("image width %d exceeds segment width %d", img.Width(), ss.w)
	}

	if img.Height() > ss.h {
		return fmt.Errorf("image height %d exceeds segment height %d", img.Height(), ss.h)
	}

	ss.lastImage.Store(&img)

	sd := ss.screenTouchBar.touchBar.Load()
	if sd == nil || *sd == nil {
		return nil // Not attached to a SegmentedScreen yet, so nothing to update
	}

	return (*sd).SetBarImageSegment(ss.x, ss.y, img)
}

func (ss *ScreenSegment) onScreenAssigned() error {
	img := ss.lastImage.Load()
	if img == nil {
		return nil // No image to set yet
	}
	sd := ss.screenTouchBar.touchBar.Load()
	if sd == nil || *sd == nil {
		return nil // Not attached to a SegmentedScreen yet, so nothing to update
	}
	return (*sd).SetBarImageSegment(ss.x, ss.y, *img)
}

type config struct {
	touchHandler             streamdeckmanager.TouchContactCB
	longTouchHandler         streamdeckmanager.LongTouchCB
	swipeHandler             streamdeckmanager.TouchSwipeCB
	expectedScreenDimensions *streamdeckmanager.ScreenDimensions
}

type Option func(*config)

func WithTouchHandler(handler streamdeckmanager.TouchContactCB) Option {
	return func(cfg *config) {
		cfg.touchHandler = handler
	}
}

func WithLongTouchHandler(handler streamdeckmanager.LongTouchCB) Option {
	return func(cfg *config) {
		cfg.longTouchHandler = handler
	}
}

func WithSwipeHandler(handler streamdeckmanager.TouchSwipeCB) Option {
	return func(cfg *config) {
		cfg.swipeHandler = handler
	}
}

func WithExpectedScreenDimensions(dimensions streamdeckmanager.ScreenDimensions) Option {
	return func(cfg *config) {
		cfg.expectedScreenDimensions = &dimensions
	}
}

func defaultConfig() *config {
	return &config{}
}

func applyOptions(opts ...Option) *config {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

type ScreenTouchBar struct {
	touchHandler             streamdeckmanager.TouchContactCB
	longTouchHandler         streamdeckmanager.LongTouchCB
	swipeHandler             streamdeckmanager.TouchSwipeCB
	expectedScreenDimensions *streamdeckmanager.ScreenDimensions
	segments                 []*ScreenSegment
	segmentsLock             sync.Mutex

	touchBar atomic.Pointer[streamdeckmanager.SegmentedScreen]
}

func New(options ...Option) *ScreenTouchBar {
	cfg := applyOptions(options...)
	return &ScreenTouchBar{
		touchHandler:             cfg.touchHandler,
		longTouchHandler:         cfg.longTouchHandler,
		swipeHandler:             cfg.swipeHandler,
		expectedScreenDimensions: cfg.expectedScreenDimensions,
		segments:                 []*ScreenSegment{},
	}
}

func (tb *ScreenTouchBar) HandleTouchContact(x, y int) {
	if tb.touchHandler != nil {
		tb.touchHandler(x, y)
	}
}

func (tb *ScreenTouchBar) HandleLongTouch(x, y int) {
	if tb.longTouchHandler != nil {
		tb.longTouchHandler(x, y)
	}
}

func (tb *ScreenTouchBar) HandleTouchSwipe(x1, y1, x2, y2 int) {
	if tb.swipeHandler != nil {
		tb.swipeHandler(x1, y1, x2, y2)
	}
}

func (tb *ScreenTouchBar) SetUnderlyingSegmentedScreen(ss streamdeckmanager.SegmentedScreen) {
	if tb.expectedScreenDimensions != nil && ss != nil {
		dimensions := ss.GetDimensions()
		if dimensions != *tb.expectedScreenDimensions {
			panic("Attached SegmentedScreen has incorrect dimensions: expected " + tb.expectedScreenDimensions.String() + ", got " + dimensions.String())
		}
	}
	tb.segmentsLock.Lock()
	defer tb.segmentsLock.Unlock()
	tb.touchBar.Store(&ss)
	for _, segment := range tb.segments {
		segment.onScreenAssigned()
	}
}

func (tb *ScreenTouchBar) AddSegment(x, y, w, h int) (*ScreenSegment, error) {
	screen := tb.touchBar.Load()
	if screen != nil && *screen != nil {
		dimensions := (*screen).GetDimensions()
		if x < 0 || y < 0 || w <= 0 || h <= 0 || x+w > dimensions.Width || y+h > dimensions.Height {
			return nil, fmt.Errorf("segment dimensions out of bounds: segment at (%d, %d) with size (%d, %d) exceeds screen dimensions (%d, %d)", x, y, w, h, dimensions.Width, dimensions.Height)
		}
	} else {
		if tb.expectedScreenDimensions == nil {
			return nil, fmt.Errorf("cannot validate segment dimensions without an attached SegmentedScreen or expected screen dimensions")
		}
		if x < 0 || y < 0 || w <= 0 || h <= 0 || x+w > tb.expectedScreenDimensions.Width || y+h > tb.expectedScreenDimensions.Height {
			return nil, fmt.Errorf("segment dimensions out of bounds: segment at (%d, %d) with size (%d, %d) exceeds expected screen dimensions (%d, %d)", x, y, w, h, tb.expectedScreenDimensions.Width, tb.expectedScreenDimensions.Height)
		}
	}

	segment := &ScreenSegment{
		x:              x,
		y:              y,
		w:              w,
		h:              h,
		screenTouchBar: tb,
	}
	tb.segmentsLock.Lock()
	tb.segments = append(tb.segments, segment)
	tb.segmentsLock.Unlock()
	return segment, nil
}

var _ streamdeckmanager.ScreenTouchBar = (*ScreenTouchBar)(nil)
