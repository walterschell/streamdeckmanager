package streamdeckmanager

import (
	"bytes"
	"image"
	"image/jpeg"
)

type JpegImage interface {
	JPEG() []byte
	DimX() int
	DimY() int
}

type JpegImageImpl struct {
	data []byte
	dimX int
	dimY int
}

func (j *JpegImageImpl) JPEG() []byte {
	return j.data
}

func (j *JpegImageImpl) DimX() int {
	return j.dimX
}

func (j *JpegImageImpl) DimY() int {
	return j.dimY
}

func NewJpegImage(img image.Image) (JpegImage, error) {
	var buf bytes.Buffer

	err := jpeg.Encode(&buf, img, nil)
	if err != nil {
		return nil, err
	}
	imageBytes := buf.Bytes()
	return &JpegImageImpl{
		data: imageBytes,
		dimX: img.Bounds().Dx(),
		dimY: img.Bounds().Dy(),
	}, nil
}
