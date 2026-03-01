package textutils

import (
	"image"
	"image/color"
	"image/draw"
	"log"
	"log/slog"
	"os"
	"sync/atomic"

	"github.com/walterschell/streamdeckmanager/internal/assets"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// LoadFont loads and parses a font from the specified file path
func LoadFont(fontPath string) (*opentype.Font, error) {
	fontBytes, err := os.ReadFile(fontPath)
	if err != nil {
		return nil, err
	}

	return opentype.Parse(fontBytes)
}

var defaultFont atomic.Pointer[opentype.Font]

// LoadDefaultFont loads the default Office Code Pro font
func LoadDefaultFont() (*opentype.Font, error) {
	result := defaultFont.Load()
	if result != nil {
		return result, nil
	}
	result, err := opentype.Parse(assets.DefaultFontBytes)
	if err != nil {
		slog.Error("Failed to parse default font", "error", err)
		return nil, err
	}
	defaultFont.Store(result)
	return result, nil
}

// DefaultFontMustLoad loads the default font and panics if it fails
func DefaultFontMustLoad() *opentype.Font {
	result, err := LoadDefaultFont()
	if err != nil {
		panic(err)
	}
	return result
}

// LargestFontSize computes the largest font size that can accommodate the given text
// within the specified pixel dimensions (width x height).
// It uses binary search to find the optimal font size.
func LargestFontSize(text string, maxWidth, maxHeight int, parsedFont *opentype.Font) (float64, error) {

	// Binary search for the largest font size
	minSize := 1.0
	maxSize := float64(maxHeight) // Start with height as upper bound
	tolerance := 0.1

	for maxSize-minSize > tolerance {
		testSize := (minSize + maxSize) / 2.0

		if textFitsInArea(text, testSize, maxWidth, maxHeight, parsedFont) {
			minSize = testSize
		} else {
			maxSize = testSize
		}
	}

	return minSize, nil
}

// textFitsInArea checks if the given text fits within the specified area at the given font size
func textFitsInArea(text string, fontSize float64, maxWidth, maxHeight int, parsedFont *opentype.Font) bool {
	face, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size: fontSize,
		DPI:  72,
	})
	if err != nil {
		log.Printf("Error creating font face: %v", err)
		return false
	}
	defer face.Close()

	// Measure the text
	drawer := &font.Drawer{
		Face: face,
	}

	// Get text metrics
	metrics := face.Metrics()
	textBounds, _ := drawer.BoundString(text)

	// Calculate text dimensions
	textWidth := (textBounds.Max.X - textBounds.Min.X).Ceil()
	textHeight := (metrics.Ascent + metrics.Descent).Ceil()

	// Check if text fits within the specified area
	return textWidth <= maxWidth && textHeight <= maxHeight
}

// RenderTextWithOptimalFont renders text with the largest possible font size that fits
// within the given dimensions and returns an image
func RenderTextWithOptimalFont(text string, width, height int, parsedFont *opentype.Font, textColor color.Color) (image.Image, error) {
	// Find the optimal font size
	fontSize, err := LargestFontSize(text, width, height, parsedFont)
	if err != nil {
		return nil, err
	}

	// Create font face with optimal size
	face, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size: fontSize,
		DPI:  72,
	})
	if err != nil {
		return nil, err
	}
	defer face.Close()

	// Create image
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill with transparent background
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{0, 0, 0, 0}}, image.Point{}, draw.Src)

	// Create drawer
	drawer := &font.Drawer{
		Dst:  img,
		Src:  &image.Uniform{textColor},
		Face: face,
	}

	// Calculate text position for centering
	textBounds, _ := drawer.BoundString(text)
	textWidth := (textBounds.Max.X - textBounds.Min.X).Ceil()
	metrics := face.Metrics()
	textHeight := (metrics.Ascent + metrics.Descent).Ceil()

	// Center the text
	// Account for any negative text bounds offset
	x := (width-textWidth)/2 - textBounds.Min.X.Ceil()
	y := (height-textHeight)/2 + metrics.Ascent.Ceil()

	drawer.Dot = fixed.Point26_6{
		X: fixed.I(x),
		Y: fixed.I(y),
	}

	// Draw the text
	drawer.DrawString(text)

	return img, nil
}

// RenderTextOnImage renders text onto a specific sub-area of an existing image
// If fontSize is 0, it automatically computes the optimal font size for the area
func RenderTextOnImage(img image.Image, text string, x, y, width, height int, fontSize float64, parsedFont *opentype.Font, textColor color.Color) (image.Image, error) {
	if parsedFont == nil {
		panic("parsedFont cannot be nil")
	}

	// Create a drawable image if the input image is not drawable
	var drawableImg draw.Image
	if rgba, ok := img.(*image.RGBA); ok {
		drawableImg = rgba
	} else {
		// Create a new RGBA image and copy the original
		bounds := img.Bounds()
		drawableImg = image.NewRGBA(bounds)
		draw.Draw(drawableImg, bounds, img, bounds.Min, draw.Src)
	}

	// Auto-compute font size if fontSize is 0
	if fontSize == 0 {
		var err error
		fontSize, err = LargestFontSize(text, width, height, parsedFont)
		if err != nil {
			return nil, err
		}
	}

	// Create font face with the specified or computed size
	face, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size: fontSize,
		DPI:  72,
	})
	if err != nil {
		return nil, err
	}
	defer face.Close()

	// Create drawer
	drawer := &font.Drawer{
		Dst:  drawableImg,
		Src:  &image.Uniform{textColor},
		Face: face,
	}

	// Calculate text position for centering within the specified area
	textBounds, _ := drawer.BoundString(text)
	textWidth := (textBounds.Max.X - textBounds.Min.X).Ceil()
	metrics := face.Metrics()
	textHeight := (metrics.Ascent + metrics.Descent).Ceil()

	// Center the text within the specified sub-area
	// Account for any negative text bounds offset
	centerX := x + (width-textWidth)/2 - textBounds.Min.X.Ceil()
	centerY := y + (height-textHeight)/2 + metrics.Ascent.Ceil()

	drawer.Dot = fixed.Point26_6{
		X: fixed.I(centerX),
		Y: fixed.I(centerY),
	}

	// Draw the text
	drawer.DrawString(text)

	return drawableImg, nil
}
