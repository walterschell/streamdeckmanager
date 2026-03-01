package streamdeckmanager

import "errors"

var (
	// ErrIndexOutOfRange is returned when a button or dial index is outside the valid range.
	ErrIndexOutOfRange = errors.New("index out of range")
	// ErrDeviceNotFound is returned when no matching Stream Deck device is found.
	ErrDeviceNotFound = errors.New("device not found")
	// ErrInvalidCoords is returned when image coordinates fall outside the valid screen area.
	ErrInvalidCoords = errors.New("invalid coords")
)

type IncorrectDimensionsError struct {
	ExpectedDimensions ScreenDimensions
	ActualDimensions   ScreenDimensions
}

func (e IncorrectDimensionsError) Error() string {
	return "incorrect dimensions: expected " + e.ExpectedDimensions.String() + ", got " + e.ActualDimensions.String()
}
