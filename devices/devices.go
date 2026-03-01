package devices

import (
	"fmt"
	"log/slog"

	"github.com/walterschell/streamdeckmanager"
	"rafaelmartins.com/p/usbhid"
)

const ELGATO_VENDOR_ID uint16 = 0x0fd9

type DeviceType struct {
	USBVendorId  uint16
	USBProductId uint16
}

type StreamDeckDescription struct {
	Type               DeviceType
	ProductName        string
	NumButtons         int
	ButtonDimensions   streamdeckmanager.ScreenDimensions
	NumDials           int
	TouchBarDimensions *streamdeckmanager.ScreenDimensions
	Opener             DeviceOpener
}
type OpenableStreamDeck struct {
	Device      *usbhid.Device
	Description StreamDeckDescription
}

var allDescriptions = map[DeviceType]StreamDeckDescription{}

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

type DeviceOpener func(*usbhid.Device) (streamdeckmanager.StreamDeck, error)

func OpenFirstOfType(deviceType DeviceType) (streamdeckmanager.StreamDeck, error) {
	devices, err := EnumerateConnectedStreamDecks()
	if err != nil {
		return nil, err
	}
	for _, device := range devices {
		if deviceType == device.Description.Type {
			return device.Description.Opener(device.Device)
		}
	}
	return nil, streamdeckmanager.ErrDeviceNotFound
}
