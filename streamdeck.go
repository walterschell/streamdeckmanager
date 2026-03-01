package streamdeckmanager

import (
	"fmt"
	"image"
)

// ScreenDimensions represents the width and height of a screen area in pixels.
type ScreenDimensions struct {
	Width  int
	Height int
}

// Rect returns an image.Rectangle from (0,0) to (Width, Height).
func (sd ScreenDimensions) Rect() image.Rectangle {
	return image.Rect(0, 0, sd.Width, sd.Height)
}

// String returns the dimensions formatted as "WxH".
func (sd ScreenDimensions) String() string {
	return fmt.Sprintf("%dx%d", sd.Width, sd.Height)
}

// StreamDeckCallbacks holds the set of callback functions for Stream Deck input events.
type StreamDeckCallbacks struct {
	ButtonStateChange     ButtonStateChangeCB
	DialButtonStateChange ButtonStateChangeCB
	DialRotation          DialRotationCB
	TouchContact          TouchContactCB
	LongTouch             LongTouchCB
	TouchSwipe            TouchSwipeCB
}

// StreamDeck defines the interface for interacting with a Stream Deck hardware device.
type StreamDeck interface {
	NumButtons() int
	NumDials() int
	HasTouchBar() bool
	ButtonDimensions() ScreenDimensions
	BarDimensions() ScreenDimensions
	SetKeyImage(buttonIndex int, img image.Image) error
	SetBarImageSegment(startX, startY int, img image.Image) error
	Reset() error

	RegisterCallbacks(callbacks StreamDeckCallbacks)
	GetCurrentCallbacks() StreamDeckCallbacks

	GetButtonStates() []bool
	GetDialButtonStates() []bool
	Done() <-chan struct{}
	Close() error
}

// Called when registered button state changes
// buttonIndex - which button was pressed
// pressed - indicates if the new state is pressed or not
type ButtonStateChangeCB func(buttonIndex int, pressed bool)

// Called when a dial is rotated
// dialIndex - which dial was rotated
// amount - how many clicks it was rotated. positive amount means clockwise
type DialRotationCB func(dialIndex int, amount int)

// Called for momentary touch of touch bar
// x,y - coordinates touch happened at
type TouchContactCB func(x, y int)

// Called for long touch of touch bar
// x, y - coordinates touch happened at
type LongTouchCB func(x, y int)

// Called for swipe of touch bar
// xStart, yStart - coordinates swipe started at
// xEnd, yEnd - coordinates swipe ended at
type TouchSwipeCB func(xStart, yStart, xEnd, yEnd int)
