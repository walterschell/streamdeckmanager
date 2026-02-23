package streamdeckmanager

import (
	"fmt"
	"image"
	"log/slog"

	"rafaelmartins.com/p/usbhid"
)

type DeviceType struct {
	USBVendorId  uint16
	USBProductId uint16
}

type ScreenDimensions struct {
	Width  int
	Height int
}

func (sd ScreenDimensions) Rect() image.Rectangle {
	return image.Rect(0, 0, sd.Width, sd.Height)
}

func (sd ScreenDimensions) String() string {
	return fmt.Sprintf("%dx%d", sd.Width, sd.Height)
}

type DeviceOpener func(*usbhid.Device) (StreamDeck, error)

type StreamDeckDescription struct {
	Type               DeviceType
	ProductName        string
	NumButtons         int
	ButtonDimensions   ScreenDimensions
	NumDials           int
	TouchBarDimensions *ScreenDimensions
	Opener             DeviceOpener
}

var allDescriptions = map[DeviceType]StreamDeckDescription{}

const ELGATO_VENDOR_ID uint16 = 0x0fd9

type StreamDeckCallbacks struct {
	ButtonStateChange     ButtonStateChangeCB
	DialButtonStateChange ButtonStateChangeCB
	DialRotation          DialRotationCB
	TouchContact          TouchContactCB
	LongTouch             LongTouchCB
	TouchSwipe            TouchSwipeCB
}

type StreamDeck interface {
	NumButtons() int
	NumDials() int
	HasTouchBar() bool
	ButtonDimensions() ScreenDimensions
	BarDimensions() ScreenDimensions
	SetKeyImage(buttonIndex int, img JpegImage) error
	SetBarImageSegment(startX, startY int, img JpegImage) error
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
// pressed - inicates if the new state is pressed or not
type ButtonStateChangeCB func(buttonIndex int, pressed bool)

// Called when a dial is rotated
// dialIndex - which dial was rotated
// amount - how many clicks it was rotated. positive amount means clockwise
type DialRotationCB func(dialIndex int, amount int8)

// Called for momentary touch of touch bar
// x,y - coordinates touch happened at
type TouchContactCB func(x, y int)

// Called for long touch of touch bar
// x, y - coordinates touch happened at
type LongTouchCB func(x, y int)

// Called for swipe of touch bard
// xStart, yStart - coordiates swipe started at
// xEnd, yEnd - coordinates swipe ended at
type TouchSwipeCB func(xStart, yStart, xEnd, yEnd int)

type OpenableStreamDeck struct {
	Device      *usbhid.Device
	Description StreamDeckDescription
}

func EnumerateConnectedStreamDecks() ([]OpenableStreamDeck, error) {
	devices, err := usbhid.Enumerate(func(d *usbhid.Device) bool { return d.VendorId() == ELGATO_VENDOR_ID })
	if err != nil {
		return nil, fmt.Errorf("unable to enumerate devices: %w", err)
	}

	results := []OpenableStreamDeck{}
	for _, device := range devices {
		deviceType := DeviceType{
			USBVendorId:  device.VendorId(),
			USBProductId: device.ProductId(),
		}
		description, ok := allDescriptions[deviceType]
		if !ok {
			slog.Warn("Unknown product", "vendor_id", deviceType.USBVendorId, "product_id", deviceType.USBProductId)
			continue
		}
		results = append(results, OpenableStreamDeck{Device: device, Description: description})
	}
	return results, nil
}

func OpenFirstOfType(description StreamDeckDescription) (StreamDeck, error) {
	devices, err := EnumerateConnectedStreamDecks()
	if err != nil {
		return nil, err
	}
	for _, device := range devices {
		if description.Type == device.Description.Type {
			return device.Description.Opener(device.Device)
		}
	}
	return nil, fmt.Errorf("not found")
}
