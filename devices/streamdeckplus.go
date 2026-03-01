package devices

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/walterschell/streamdeckmanager"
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
	ButtonDimensions: streamdeckmanager.ScreenDimensions{
		Width:  120,
		Height: 120,
	},
	NumDials: 4,
	TouchBarDimensions: &streamdeckmanager.ScreenDimensions{
		Width:  800,
		Height: 100,
	},
	Opener: func(d *usbhid.Device) (streamdeckmanager.StreamDeck, error) { return NewStreamDeckPlus(d) },
}

func init() {
	allDescriptions[StreamDeckPlusDeviceType] = StreamDeckPlusDescription
}

type StreamDeckPlus struct {
	device           *usbhid.Device
	deviceLock       sync.Mutex
	buttonStates     [8]bool
	dialButtonStates [4]bool
	donech           chan struct{}
	callbacks        atomic.Pointer[streamdeckmanager.StreamDeckCallbacks]
}

func NewStreamDeckPlus(device *usbhid.Device) (*StreamDeckPlus, error) {
	err := device.Open(true)
	if err != nil {
		return nil, fmt.Errorf("could not open %s: %w", device.Path(), err)
	}
	result := &StreamDeckPlus{
		device: device,
		donech: make(chan struct{}),
	}
	go result.recvLoop()

	return result, nil
}

func (s *StreamDeckPlus) recvLoop() {
	slog.Info("Starting input report reader")
	for {
		reportId, reportContent, err := s.device.GetInputReport()
		// slog.Info("Input Report", "ReportID", reportId, "Content", reportContent)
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
							callbacks.DialRotation(i, int(amount))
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

const (
	imgPacketLen        = 1024 // Max size for a data packet when setting images
	keyImagePayloadSize = imgPacketLen - 8
	barImagePayloadSize = imgPacketLen - 16
)

type setKeyImageMessage struct {
	KeyIndex   uint8
	IsLast     bool
	ByteCount  uint16
	PageNumber uint16
	Payload    [keyImagePayloadSize]byte
}

func (m *setKeyImageMessage) EncodeBinary() []byte {
	if m.ByteCount > keyImagePayloadSize {
		panic("internal bug")
	}
	out := &bytes.Buffer{}
	out.Grow(imgPacketLen)
	out.WriteByte(0x02)
	out.WriteByte(0x07)
	out.WriteByte(m.KeyIndex)
	isLastByte := byte(0x00)
	if m.IsLast {
		isLastByte = 0x01
	}
	out.WriteByte(isLastByte)
	binary.Write(out, binary.LittleEndian, m.ByteCount)
	binary.Write(out, binary.LittleEndian, m.PageNumber)
	out.Write(m.Payload[:])
	return out.Bytes()
}

func splitImage(keyIndex int, img streamdeckmanager.JpegImage) []setKeyImageMessage {
	remaining := img.JPEG()
	numMessages := (len(remaining) + keyImagePayloadSize - 1) / keyImagePayloadSize
	messages := make([]setKeyImageMessage, numMessages)
	for i := range numMessages {
		messageSize := keyImagePayloadSize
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
	slog.Debug("Split message", "num_message", numMessages, "key_index", keyIndex, "height", img.Height(), "width", img.Width())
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
	Payload     [barImagePayloadSize]byte
}

func (m *setBarSegmentMessage) EncodeBinary() []byte {
	result := &bytes.Buffer{}
	result.Grow(imgPacketLen)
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

func splitBarImage(x, y int, img streamdeckmanager.JpegImage) []setBarSegmentMessage {
	remaining := img.JPEG()
	width := uint16(img.Width())
	height := uint16(img.Height())
	numMessages := (len(remaining) + barImagePayloadSize - 1) / barImagePayloadSize
	result := make([]setBarSegmentMessage, numMessages)
	for i := range numMessages {
		lastMessage := false
		payloadSize := barImagePayloadSize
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

func (s *StreamDeckPlus) SetKeyImage(buttonIndex int, img image.Image) error {
	var err error
	jimg, ok := img.(streamdeckmanager.JpegImage)
	if !ok {
		jimg, err = streamdeckmanager.NewJpegImage(img)
		if err != nil {
			return fmt.Errorf("failed to convert image to jpeg: %w", err)
		}
	}
	if jimg.Width() != StreamDeckPlusDescription.ButtonDimensions.Width || jimg.Height() != StreamDeckPlusDescription.ButtonDimensions.Height {
		return streamdeckmanager.IncorrectDimensionsError{
			ExpectedDimensions: StreamDeckPlusDescription.ButtonDimensions,
			ActualDimensions:   streamdeckmanager.ScreenDimensions{Width: jimg.Width(), Height: jimg.Height()},
		}
	}
	messages := splitImage(buttonIndex, jimg)
	s.deviceLock.Lock()
	defer s.deviceLock.Unlock()
	for _, message := range messages {
		outputReportPayload := message.EncodeBinary()
		slog.Debug("Sending key image fragment output report", "key_index", buttonIndex, "report_size", len(outputReportPayload))
		err := s.device.SetOutputReport(outputReportPayload[0], outputReportPayload[1:])
		if err != nil {
			return fmt.Errorf("failed to set output report: %w", err)
		}
	}
	return nil
}

func (s *StreamDeckPlus) SetBarImageSegment(startX, startY int, img image.Image) error {
	var err error
	jimg, ok := img.(streamdeckmanager.JpegImage)
	if !ok {
		jimg, err = streamdeckmanager.NewJpegImage(img)
		if err != nil {
			return fmt.Errorf("failed to convert image to jpeg: %w", err)
		}
	}

	if startX < 0 || startY < 0 {
		return streamdeckmanager.ErrInvalidCoords
	}

	if startX+jimg.Width() > StreamDeckPlusDescription.TouchBarDimensions.Width || startY+jimg.Height() > StreamDeckPlusDescription.TouchBarDimensions.Height {
		return streamdeckmanager.ErrInvalidCoords
	}

	messages := splitBarImage(startX, startY, jimg)
	if len(messages) == 0 {
		return fmt.Errorf("no messages to send")
	}
	s.deviceLock.Lock()
	defer s.deviceLock.Unlock()
	for _, message := range messages {
		msgBytes := message.EncodeBinary()
		err := s.device.SetOutputReport(msgBytes[0], msgBytes[1:])
		if err != nil {
			return fmt.Errorf("failed to set output report: %w", err)
		}
	}
	return nil
}

func (s *StreamDeckPlus) Reset() error {
	contents := make([]byte, 31)
	contents[0] = 0x02
	return s.device.SetFeatureReport(0x03, contents)
}

func (s *StreamDeckPlus) ButtonDimensions() streamdeckmanager.ScreenDimensions {
	return StreamDeckPlusDescription.ButtonDimensions
}

func (s *StreamDeckPlus) BarDimensions() streamdeckmanager.ScreenDimensions {
	return *StreamDeckPlusDescription.TouchBarDimensions
}

func (s *StreamDeckPlus) NumButtons() int {
	return StreamDeckPlusDescription.NumButtons
}

func (s *StreamDeckPlus) NumDials() int {
	return StreamDeckPlusDescription.NumDials
}

func (s *StreamDeckPlus) HasTouchBar() bool {
	return StreamDeckPlusDescription.TouchBarDimensions != nil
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

func (s *StreamDeckPlus) RegisterCallbacks(callbacks streamdeckmanager.StreamDeckCallbacks) {
	s.callbacks.Store(&callbacks)
}

func (s *StreamDeckPlus) GetCurrentCallbacks() streamdeckmanager.StreamDeckCallbacks {
	callbacks := s.callbacks.Load()
	if callbacks == nil {
		return streamdeckmanager.StreamDeckCallbacks{}
	}
	return *callbacks
}

func (s *StreamDeckPlus) Close() error {
	s.Reset()
	return s.device.Close()
}

func OpenFirstStreamDeckPlus() (streamdeckmanager.StreamDeck, error) {
	return OpenFirstOfType(StreamDeckPlusDeviceType)
}

var _ streamdeckmanager.StreamDeck = (*StreamDeckPlus)(nil)
