package streamdeckmanager

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	"rafaelmartins.com/p/usbhid"
)

var StreamDeckPlusDeviceType = DeviceType{
	USBVendorId:  ELGATO_VENDOR_ID,
	USBProductId: 0x0084,
}
var StreamDeckPlusDescription = StreamDeckDescription{
	Type:        StreamDeckPlusDeviceType,
	ProductName: "Stream Deck Plus",
	NumButtons:  8,
	ButtonDimensions: ScreenDimensions{
		Width:  120,
		Height: 120,
	},
	NumDials: 4,
	TouchBarDimensions: &ScreenDimensions{
		Width:  800,
		Height: 100,
	},
	Opener: func(d *usbhid.Device) (StreamDeck, error) { return NewStreamDeckPlus(d) },
}

func init() {
	allDescriptions[StreamDeckPlusDeviceType] = StreamDeckPlusDescription
}

type StreamDeckPlus struct {
	Device           *usbhid.Device
	deviceLock       sync.Mutex
	buttonStates     [8]bool
	dialButtonStates [4]bool
	donech           chan struct{}
	callbacks        atomic.Pointer[StreamDeckCallbacks]
}

func NewStreamDeckPlus(device *usbhid.Device) (*StreamDeckPlus, error) {
	err := device.Open(true)
	if err != nil {
		return nil, fmt.Errorf("could not open %s: %w", device.Path(), err)
	}
	result := &StreamDeckPlus{
		Device: device,
		donech: make(chan struct{}),
	}
	go result.recvLoop()

	return result, nil
}

func (s *StreamDeckPlus) recvLoop() {
	slog.Info("Starting input report reader")
	for {
		reportId, reportContent, err := s.Device.GetInputReport()
		//slog.Info("Input Report", "ReportID", reportId, "Content", reportContent)
		if err != nil {
			slog.Error("Failed to get input report", "error", err)
			close(s.donech)
			return
		}
		if reportId != 1 {
			slog.Warn("Unexpected report ID", "ReportID", reportId)
			continue
		}
		callbacks := s.callbacks.Load()
		if callbacks == nil {
			slog.Debug("No callbacks registered, skipping report")
			continue
		}
		discriminator := binary.BigEndian.Uint16(reportContent[0:2])
		reportContent = reportContent[2:]
		switch discriminator {
		case 0x0008:
			// Button state report
			reportContent = reportContent[1:] // Skip the next byte
			for i := 0; i < 8; i++ {
				newState := reportContent[i] != 0
				if newState != s.buttonStates[i] {
					slog.Debug("Button state changed", "Button", i, "State", newState)
					s.buttonStates[i] = newState
					if callbacks.ButtonStateChange != nil {
						callbacks.ButtonStateChange(i, newState)
					}
				}
			}
		case 0x0305:
			subType := binary.BigEndian.Uint16(reportContent[0:2])
			reportContent = reportContent[2:]
			switch subType {
			case 0x0000:
				for i := 0; i < 4; i++ {
					newState := reportContent[i] != 0
					if newState != s.dialButtonStates[i] {
						slog.Debug("Dial button state changed", "Dial", i, "State", newState)
						s.dialButtonStates[i] = newState
						if callbacks.DialButtonStateChange != nil {
							callbacks.DialButtonStateChange(i, newState)
						}
					}
				}
			case 0x0001:
				for i := 0; i < 4; i++ {
					amount := int8(reportContent[i])
					if amount != 0 {
						slog.Debug("Dial state changed", "Dial", i, "Amount", amount)
						if callbacks.DialRotation != nil {
							callbacks.DialRotation(i, amount)
						}
					}
				}

			default:
				slog.Warn("Unknown dial state report subtype", "SubType", subType, "Content", reportContent)
			}
		case 0x020e:
			subType := binary.BigEndian.Uint16(reportContent[0:2])
			reportContent = reportContent[2:]
			switch subType {
			case 0x0001:
				reportContent = reportContent[1:] // Skip the next byte
				x := binary.LittleEndian.Uint16(reportContent[0:2])
				y := reportContent[2]
				slog.Debug("Touch contact state report", "X", x, "Y", y)
				if callbacks.TouchContact != nil {
					callbacks.TouchContact(int(x), int(y))
				}
			case 0x0002:
				reportContent = reportContent[1:] // Skip the next byte
				x := binary.LittleEndian.Uint16(reportContent[0:2])
				y := reportContent[2]
				slog.Debug("Long Touch Report", "X", x, "Y", y)
				if callbacks.LongTouch != nil {
					callbacks.LongTouch(int(x), int(y))
				}
			case 0x0003:
				reportContent = reportContent[1:] // Skip the next byte
				xStart := binary.LittleEndian.Uint16(reportContent[0:2])
				yStart := reportContent[2]
				xEnd := binary.LittleEndian.Uint16(reportContent[4:6])
				yEnd := reportContent[6]
				slog.Debug("Touch swipe state report", "XStart", xStart, "YStart", yStart, "XEnd", xEnd, "YEnd", yEnd)
				if callbacks.TouchSwipe != nil {
					callbacks.TouchSwipe(int(xStart), int(yStart), int(xEnd), int(yEnd))
				}
			default:
				slog.Warn("Unknown touch state report subtype", "SubType", subType, "Content", reportContent)
			}

		default:
			slog.Warn("Unknown report discriminator", "Discriminator", discriminator, "Content", reportContent)
		}
	}
}

func (s *StreamDeckPlus) Done() <-chan struct{} {
	return s.donech
}

const streamdeck_plus_IMG_PACKET_LEN = 1024 // Max size for a data packet when setting images
// const streamdeck_plus_KEY_IMAGE_PAYLOAD_SIZE = streamdeck_plus_IMG_PACKET_LEN - 8
const streamdeck_plus_KEY_IMAGE_PAYLOAD_SIZE = streamdeck_plus_IMG_PACKET_LEN - 8
const streamdeck_plus_BAR_IMAGE_PAYLOAD_SIZE = streamdeck_plus_IMG_PACKET_LEN - 16

type setKeyImageMessage struct {
	KeyIndex   uint8
	IsLast     bool
	ByteCount  uint16
	PageNumber uint16
	Payload    [streamdeck_plus_KEY_IMAGE_PAYLOAD_SIZE]byte
}

func (m *setKeyImageMessage) EncodeBinary() []byte {
	if m.ByteCount > streamdeck_plus_KEY_IMAGE_PAYLOAD_SIZE {
		panic("invalid ")
	}
	out := &bytes.Buffer{}
	out.Grow(streamdeck_plus_IMG_PACKET_LEN)
	out.WriteByte(0x02)
	out.WriteByte(0x07)
	out.WriteByte(m.KeyIndex)
	IsLastByte := 0x00
	if m.IsLast {
		IsLastByte = 0x01
	}
	out.WriteByte(byte(IsLastByte))
	binary.Write(out, binary.LittleEndian, m.ByteCount)
	binary.Write(out, binary.LittleEndian, m.PageNumber)
	out.Write(m.Payload[:])
	return out.Bytes()
}

func SplitImage(keyIndex int, img JpegImage) []setKeyImageMessage {
	remaining := img.JPEG()
	numMessages := (len(remaining) + streamdeck_plus_KEY_IMAGE_PAYLOAD_SIZE - 1) / streamdeck_plus_KEY_IMAGE_PAYLOAD_SIZE
	messages := make([]setKeyImageMessage, numMessages)
	for i := range numMessages {
		messageSize := streamdeck_plus_KEY_IMAGE_PAYLOAD_SIZE
		isLast := false
		if i == (numMessages - 1) {
			messageSize = len(remaining)
			isLast = true
		}
		messages[i] = setKeyImageMessage{
			KeyIndex:   uint8(keyIndex),
			IsLast:     isLast,
			ByteCount:  uint16(messageSize),
			PageNumber: uint16(i),
		}
		copy(messages[i].Payload[:], remaining[:messageSize])
		remaining = remaining[messageSize:]
	}
	slog.Debug("Split message", "num_message", numMessages, "key_index", keyIndex, "height", img.DimY(), "width", img.DimX())
	return messages

}

type setBarSegmentMessage struct {
	X           uint16
	Y           uint16
	Width       uint16
	Height      uint16
	IsLast      bool
	PageNumber  uint16
	PayloadSize uint16
	Payload     [streamdeck_plus_BAR_IMAGE_PAYLOAD_SIZE]byte
}

func (m *setBarSegmentMessage) EncodeBinary() []byte {
	result := &bytes.Buffer{}
	result.Grow(streamdeck_plus_IMG_PACKET_LEN)
	result.WriteByte(0x02)
	result.WriteByte(0x0c)
	binary.Write(result, binary.LittleEndian, m.X)
	binary.Write(result, binary.LittleEndian, m.Y)
	binary.Write(result, binary.LittleEndian, m.Width)
	binary.Write(result, binary.LittleEndian, m.Height)
	var isLast byte = 0x00
	if m.IsLast {
		isLast = 0x01
	}
	result.WriteByte(isLast)
	binary.Write(result, binary.LittleEndian, m.PageNumber)
	binary.Write(result, binary.LittleEndian, m.PayloadSize)
	result.WriteByte(0x00) // Padding
	result.Write(m.Payload[:])
	return result.Bytes()
}

func splitBarImage(x, y int, img JpegImage) []setBarSegmentMessage {
	remaining := img.JPEG()
	width := uint16(img.DimX())
	height := uint16(img.DimY())
	numMessages := (len(remaining) + streamdeck_plus_BAR_IMAGE_PAYLOAD_SIZE - 1) / streamdeck_plus_BAR_IMAGE_PAYLOAD_SIZE
	result := make([]setBarSegmentMessage, numMessages)
	for i := range numMessages {
		lastMessage := false
		payloadSize := streamdeck_plus_BAR_IMAGE_PAYLOAD_SIZE
		if i == (numMessages)-1 {
			lastMessage = true
			payloadSize = len(remaining)
		}

		result[i] = setBarSegmentMessage{
			X:           uint16(x),
			Y:           uint16(y),
			Height:      uint16(height),
			Width:       uint16(width),
			IsLast:      lastMessage,
			PageNumber:  uint16(i),
			PayloadSize: uint16(payloadSize),
		}
		copy(result[i].Payload[:], remaining[:payloadSize])
		remaining = remaining[payloadSize:]
	}
	return result
}

func (s *StreamDeckPlus) SetKeyImage(buttonIndex int, img JpegImage) error {
	if img.DimX() != StreamDeckPlusDescription.ButtonDimensions.Width || img.DimY() != StreamDeckPlusDescription.ButtonDimensions.Height {
		return IncorrectDimensionsError{
			ExpectedDimensions: StreamDeckPlusDescription.ButtonDimensions,
			ActualDimensions:   ScreenDimensions{Width: img.DimX(), Height: img.DimY()},
		}
	}
	messages := SplitImage(buttonIndex, img)
	s.deviceLock.Lock()
	defer s.deviceLock.Unlock()
	for _, message := range messages {
		outputReportPayload := message.EncodeBinary()
		slog.Debug("Sending key image fragment output report", "key_index", buttonIndex, "report_size", len(outputReportPayload))
		err := s.Device.SetOutputReport(outputReportPayload[0], outputReportPayload[1:])
		if err != nil {
			return fmt.Errorf("failed to set output report: %w", err)
		}
	}
	return nil
}

func (s *StreamDeckPlus) SetBarImageSegment(startX, startY int, img JpegImage) error {
	if startX < 0 || startY < 0 {
		return fmt.Errorf("Invalid coords")
	}

	if startX+img.DimX() > StreamDeckPlusDescription.TouchBarDimensions.Width || startY+img.DimY() > StreamDeckPlusDescription.TouchBarDimensions.Height {
		return fmt.Errorf("Invalid coords")
	}

	messages := splitBarImage(startX, startY, img)
	if len(messages) == 0 {
		return fmt.Errorf("No messages to send")
	}
	s.deviceLock.Lock()
	defer s.deviceLock.Unlock()
	for _, message := range messages {
		msgBytes := message.EncodeBinary()
		err := s.Device.SetOutputReport(msgBytes[0], msgBytes[1:])
		if err != nil {
			return fmt.Errorf("failed to set output report: %w", err)
		}
	}
	return nil
}

func (s *StreamDeckPlus) Reset() error {
	contents := make([]byte, 31)
	contents[0] = 0x02
	return s.Device.SetFeatureReport(0x03, contents)
}

func (s *StreamDeckPlus) ButtonDimensions() ScreenDimensions {
	return StreamDeckPlusDescription.ButtonDimensions
}

func (s *StreamDeckPlus) BarDimensions() ScreenDimensions {
	return *StreamDeckPlusDescription.TouchBarDimensions
}
func (s *StreamDeckPlus) NumButtons() int {
	return 8
}
func (s *StreamDeckPlus) NumDials() int {
	return 4
}
func (s *StreamDeckPlus) HasTouchBar() bool {
	return true
}
func (s *StreamDeckPlus) GetButtonStates() []bool {
	result := make([]bool, 8)
	copy(result, s.buttonStates[:])
	return result
}
func (s *StreamDeckPlus) GetDialButtonStates() []bool {
	result := make([]bool, 4)
	copy(result, s.dialButtonStates[:])
	return result
}
func (s *StreamDeckPlus) RegisterCallbacks(callbacks StreamDeckCallbacks) {
	s.callbacks.Store(&callbacks)
}
func (s *StreamDeckPlus) GetCurrentCallbacks() StreamDeckCallbacks {
	callbacks := s.callbacks.Load()
	if callbacks == nil {
		return StreamDeckCallbacks{}
	}
	return *callbacks
}
func (s *StreamDeckPlus) Close() error {
	s.Reset()
	return s.Device.Close()
}

func OpenFirstStreamDeckPlus() (StreamDeck, error) {
	return OpenFirstOfType(StreamDeckPlusDescription)
}
