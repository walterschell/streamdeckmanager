package streamdeckmanager

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
)

type JpegImage interface {
	image.Image
	JPEG() []byte
	Width() int
	Height() int
}

type JpegImageImpl struct {
	img  image.Image
	data []byte
}

func (j *JpegImageImpl) JPEG() []byte {
	return j.data
}

func (j *JpegImageImpl) Width() int {
	return j.img.Bounds().Dx()
}

func (j *JpegImageImpl) Height() int {
	return j.img.Bounds().Dy()
}

func (j *JpegImageImpl) ColorModel() color.Model {
	return j.img.ColorModel()
}

func (j *JpegImageImpl) Bounds() image.Rectangle {
	return j.img.Bounds()
}

func (j *JpegImageImpl) At(x, y int) color.Color {
	return j.img.At(x, y)
}

func NewJpegImage(img image.Image) (JpegImage, error) {
	var buf bytes.Buffer

	err := jpeg.Encode(&buf, img, nil)
	if err != nil {
		return nil, err
	}
	imageBytes := buf.Bytes()
	return &JpegImageImpl{
		img:  img,
		data: imageBytes,
	}, nil
}
