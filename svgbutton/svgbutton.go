package svgbutton

import (
	"fmt"
	"image/color"
	"log/slog"
	"sync"

	"github.com/walterschell/go-rasterize"
	"github.com/walterschell/streamdeckmanager"
)

type State string

const (
	Inactive     State = "Inactive"
	Activating   State = "Activating"
	Operational  State = "Operational"
	Unknown      State = "Unknown"
	Warning      State = "Warning"
	Error        State = "Error"
	Deactivating State = "Deactivating"
)

type Svg interface {
	Bytes(State) ([]byte, error)
}

type StaticSvg []byte

func (ss StaticSvg) Bytes(s State) ([]byte, error) {
	return ss, nil
}

func NewDefaultColorMap() map[State]color.Color {
	gray := &color.RGBA{50, 50, 50, 255}
	white := &color.White
	green := &color.RGBA{0, 255, 0, 255}
	orange := &color.RGBA{255, 100, 0, 255}
	yellow := &color.RGBA{255, 255, 0, 255}
	red := &color.RGBA{255, 0, 0, 255}

	return map[State]color.Color{
		Inactive:     gray,
		Activating:   white,
		Operational:  green,
		Unknown:      orange,
		Warning:      yellow,
		Error:        red,
		Deactivating: gray,
	}
}

type Options struct {
	BackgroundColor  color.Color
	Colors           map[State]color.Color
	ScreenDimensions *streamdeckmanager.ScreenDimensions
}

func DefaultOptions() *Options {
	return &Options{
		BackgroundColor: color.Black,
		Colors:          NewDefaultColorMap(),
	}
}

type Option func(*Options) error

func applyOptions(opts []Option) (*Options, error) {
	result := DefaultOptions()
	for _, opt := range opts {
		err := opt(result)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

type SvgButtonPressHandler func(state State)

type SvgButton struct {
	icon     Svg
	options  *Options
	jpgCache map[State]streamdeckmanager.JpegImage

	currentState     State
	currentStateLock sync.RWMutex

	screen     streamdeckmanager.ButtonScreen
	screenLock sync.Mutex

	pressHandler SvgButtonPressHandler
}

func New(svgBytes []byte, handler SvgButtonPressHandler, options ...Option) (*SvgButton, error) {
	opts, err := applyOptions(options)
	if err != nil {
		return nil, err
	}

	svg := StaticSvg(svgBytes)

	result := &SvgButton{
		icon:         svg,
		options:      opts,
		jpgCache:     map[State]streamdeckmanager.JpegImage{},
		currentState: Unknown,
		pressHandler: handler,
	}

	if opts.ScreenDimensions != nil {
		err = result.rebuildImageCache()
		if err != nil {
			return nil, fmt.Errorf("could not build initial image cache: %w", err)
		}
	}

	return result, nil
}

func (sb *SvgButton) rebuildImageCache() error {
	if sb.options.ScreenDimensions == nil {
		return fmt.Errorf("screen dimensions are unset")
	}

	if sb.options.ScreenDimensions.Width <= 0 || sb.options.ScreenDimensions.Height <= 0 {
		return fmt.Errorf("invalid screen dimensions")
	}

	width := sb.options.ScreenDimensions.Width
	height := sb.options.ScreenDimensions.Height

	newCache := map[State]streamdeckmanager.JpegImage{}

	for state, clr := range sb.options.Colors {
		stateBytes, err := sb.icon.Bytes(state)
		if err != nil {
			return fmt.Errorf("could not render svg for %s: %w", state, err)
		}
		rasterizerOpts := []rasterize.Option{rasterize.WithBackgroundColor(sb.options.BackgroundColor)}
		if clr != nil {
			rasterizerOpts = append(rasterizerOpts, rasterize.WithUniformColor(clr))
		}
		rasterized, err := rasterize.Rasterize(stateBytes, width, height, rasterizerOpts...)
		if err != nil {
			return fmt.Errorf("could not rasterize svg for %s: %w", state, err)
		}
		jpgImg, err := streamdeckmanager.NewJpegImage(rasterized)
		if err != nil {
			return fmt.Errorf("could not convert rasterized image to jpeg for %s: %w", state, err)
		}
		newCache[state] = jpgImg
	}
	sb.jpgCache = newCache
	return nil
}

func (sb *SvgButton) SetState(state State) error {
	sb.currentStateLock.Lock()

	if sb.currentState == state {
		sb.currentStateLock.Unlock()
		return nil
	}
	sb.currentState = state
	sb.currentStateLock.Unlock()
	return sb.updateUnderlyingButtonScreenImage(state)
}

func (sb *SvgButton) updateUnderlyingButtonScreenImage(state State) error {
	sb.screenLock.Lock()
	defer sb.screenLock.Unlock()
	screen := sb.screen
	if screen == nil {
		return nil
	}

	jpgImg, ok := sb.jpgCache[state]
	if !ok {
		return fmt.Errorf("no cached image for state %s", state)
	}
	return screen.SetImage(jpgImg)
}

func (sb *SvgButton) SetUnderlyingButtonScreen(screen streamdeckmanager.ButtonScreen) {
	sb.screenLock.Lock()
	defer sb.screenLock.Unlock()
	sb.screen = screen
	if screen == nil {
		return
	}
	dimensions := screen.GetDimensions()
	if sb.options.ScreenDimensions == nil ||
		sb.options.ScreenDimensions.Width != dimensions.Width ||
		sb.options.ScreenDimensions.Height != dimensions.Height {
		slog.Info("Screen dimensions changed, rebuilding image cache", "old_dimensions", sb.options.ScreenDimensions, "new_dimensions", dimensions)
		sb.options.ScreenDimensions = &dimensions
		err := sb.rebuildImageCache()
		if err != nil {
			slog.Error("Failed to rebuild image cache", "error", err)
			return
		}
	}
	sb.currentStateLock.RLock()
	currentState := sb.currentState
	sb.currentStateLock.RUnlock()

	jpgImg, ok := sb.jpgCache[currentState]
	if !ok {
		slog.Error("no underlying jpg image cached for current state", "current_state", currentState)
		return
	}
	if err := screen.SetImage(jpgImg); err != nil {
		slog.Error("failed to set initial button image", "current_state", currentState, "error", err)
	}
}

func (sb *SvgButton) HandleButtonPress() {
	if sb.pressHandler == nil {
		return
	}

	sb.currentStateLock.RLock()
	currentState := sb.currentState
	sb.currentStateLock.RUnlock()

	sb.pressHandler(currentState)
}
func (sb *SvgButton) HandleButtonRelease() {
	// No action on release
}

var _ streamdeckmanager.ImageButton = &SvgButton{}
