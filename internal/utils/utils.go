package utils

import (
	"image"
	"image/color"
)

func NewBlackImage(dimX, dimY int) *image.RGBA {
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

func DrawOutline(src image.Image, outlineColor color.Color, outlineWidth int) image.Image {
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
