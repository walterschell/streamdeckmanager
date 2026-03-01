package korrybutton

import (
	"image"
	"image/color"
)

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
