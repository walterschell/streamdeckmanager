package streamdeckmanager

import (
	"image"
	"log/slog"
	"sync/atomic"
)

// This file defines the StreamDeckManager which provides a high-level interface for managing buttons and dials on a Stream Deck device.
// It abstracts away the details of handling button presses, releases, and dial rotations, allowing users to focus on defining the behavior of their buttons and dials.

// Dial represents a rotary encoder on the Stream Deck that can be rotated to trigger actions.
type Dial interface {

	// HandleRotation is called when the dial is rotated, with delta indicating the direction and amount of rotation.
	// A positive delta indicates a clockwise rotation, while a negative delta indicates a counterclockwise rotation.
	HandleRotation(delta int)
}

type dialWrapper struct {
	handler func(delta int)
}

func (d *dialWrapper) HandleRotation(delta int) {
	d.handler(delta)
}

// NewDial creates a new Dial with the specified rotation handler function.
func NewDial(handler func(delta int)) Dial {
	return &dialWrapper{
		handler: handler,
	}
}

// Button represents a button on the Stream Deck that can be pressed and released to trigger actions.
type Button interface {
	// Called when the button is pressed down.
	HandleButtonPress()
	// Called when the button is released.
	HandleButtonRelease()
}

// SimpleButton is a basic implementation of the Button interface that only handles press events.
type SimpleButton struct {
	onPress func()
}

func (b *SimpleButton) HandleButtonPress() {
	if b.onPress != nil {
		b.onPress()
	}
}

func (b *SimpleButton) HandleButtonRelease() {
	// No action on release for SimpleButton
}

// NewButton creates a new Button with the specified press handler function.
func NewButton(onPress func()) Button {
	return &SimpleButton{
		onPress: onPress,
	}
}

// ButtonScreen represents the screen area of a Stream Deck button where images can be displayed.
type ButtonScreen interface {
	// Called to set the image displayed on the button's screen. The image is provided as a image.Image.
	SetImage(img image.Image) error
	// GetDimensions returns the dimensions of the button screen, which can be used to ensure that images fit properly.
	GetDimensions() ScreenDimensions
}

// SegmentedScreen represents a screen that can be updated in arbitrary segments, such as the touch bar on certain Stream Deck models.
// It allows for setting images on specific segments of the screen rather than the entire area at once.
type SegmentedScreen interface {
	// SetBarImageSegment sets a portion of the touch bar's image, starting at (startX, startY) and covering the area of the provided image.Image.
	SetBarImageSegment(startX, startY int, img image.Image) error
	// GetDimensions returns the dimensions of the touch bar screen.
	GetDimensions() ScreenDimensions
}

// ScreenTouchBar represents the touch bar on certain Stream Deck models, allowing for handling touch events in addition to displaying images.
type ScreenTouchBar interface {
	// Called when a touch contact is detected on the touch bar at coordinates (x, y).
	HandleTouchContact(x, y int)

	// HandleLongTouch is called when a long touch is detected on the touch bar at coordinates (x, y).
	HandleLongTouch(x, y int)

	// HandleTouchSwipe is called when a swipe gesture is detected on the touch
	// bar, with the starting coordinates (xStart, yStart) and ending coordinates (xEnd, yEnd).
	HandleTouchSwipe(xStart, yStart, xEnd, yEnd int)

	// SetUnderlyingSegmentedScreen is called by the StreamDeckManager to provide the TouchBarScreen with a reference to its associated SegmentedScreen.
	// This allows the TouchBarScreen to update specific segments of the touch bar display when needed. The TouchBarScreen should not call this method directly; it is managed by the StreamDeckManager.
	SetUnderlyingSegmentedScreen(screen SegmentedScreen)
}

// ImageButton is a Button that also has an associated screen for displaying images.
type ImageButton interface {
	Button
	// SetUnderlyingButtonScreen is called by the StreamDeckManager to provide the ImageButton with a reference to its associated ButtonScreen.
	// This allows the ImageButton to update its display when needed. The ImageButton should not call this method directly; it is managed by the StreamDeckManager.
	SetUnderlyingButtonScreen(scrn ButtonScreen)
}

// StreamDeckButtonScreen is a concrete implementation of the ButtonScreen interface that interacts directly with the StreamDeck to set images on buttons.
type StreamDeckButtonScreen struct {
	streamDeck  StreamDeck
	buttonIndex int
}

func (s *StreamDeckButtonScreen) SetImage(img image.Image) error {
	return s.streamDeck.SetKeyImage(s.buttonIndex, img)
}

func (s *StreamDeckButtonScreen) GetDimensions() ScreenDimensions {
	return s.streamDeck.ButtonDimensions()
}

// StreamDeckSegmentedScreen is a concrete implementation of the SegmentedScreen interface that interacts directly with the StreamDeck to set images on segments of the touch bar.
type StreamDeckSegmentedScreen struct {
	streamDeck StreamDeck
}

func (s *StreamDeckSegmentedScreen) SetBarImageSegment(startX, startY int, img image.Image) error {
	return s.streamDeck.SetBarImageSegment(startX, startY, img)
}

func (s *StreamDeckSegmentedScreen) GetDimensions() ScreenDimensions {
	return s.streamDeck.BarDimensions()
}

// StreamDeckManager provides a high-level interface for managing buttons, dials,
// and the touch bar on a Stream Deck device. It dispatches input events to
// registered Button, Dial, and ScreenTouchBar handlers.
type StreamDeckManager struct {
	streamDeck     StreamDeck
	imageButtons   []atomic.Pointer[ImageButton]
	dialButtons    []atomic.Pointer[Button]
	dials          []atomic.Pointer[Dial]
	screenTouchBar atomic.Pointer[ScreenTouchBar]
}

// NewStreamDeckManager creates a new StreamDeckManager for the given StreamDeck
// and registers input event callbacks.
func NewStreamDeckManager(sd StreamDeck) *StreamDeckManager {
	numImageButtons := sd.NumButtons()
	imageButtons := make([]atomic.Pointer[ImageButton], numImageButtons)

	numDialButtons := sd.NumDials()
	dialButtons := make([]atomic.Pointer[Button], numDialButtons)
	dials := make([]atomic.Pointer[Dial], numDialButtons)

	result := &StreamDeckManager{
		streamDeck:   sd,
		imageButtons: imageButtons,
		dialButtons:  dialButtons,
		dials:        dials,
	}
	result.registerCallbacks()
	return result
}

// GetButtonScreen returns a ButtonScreen for the button at the given index.
func (m *StreamDeckManager) GetButtonScreen(index int) ButtonScreen {
	return &StreamDeckButtonScreen{
		streamDeck:  m.streamDeck,
		buttonIndex: index,
	}
}

// SetImageButton assigns an ImageButton to the button slot at the given index.
// It detaches any previously assigned button and attaches the new one's screen.
func (m *StreamDeckManager) SetImageButton(index int, btn ImageButton) error {
	if index < 0 || index >= len(m.imageButtons) {
		return ErrIndexOutOfRange
	}

	oldBtnPtr := m.imageButtons[index].Swap(&btn)
	if oldBtnPtr != nil {
		oldBtn := *oldBtnPtr
		if oldBtn != nil {
			(oldBtn).SetUnderlyingButtonScreen(nil)
		}
	}

	btn.SetUnderlyingButtonScreen(m.GetButtonScreen(index))
	return nil
}

// SetDial assigns a Dial handler to the dial slot at the given index.
func (m *StreamDeckManager) SetDial(index int, dial Dial) error {
	if index < 0 || index >= len(m.dials) {
		return ErrIndexOutOfRange
	}
	m.dials[index].Store(&dial)
	return nil
}

// SetDialButton assigns a Button handler to the dial button at the given index.
func (m *StreamDeckManager) SetDialButton(index int, btn Button) error {
	if index < 0 || index >= len(m.dialButtons) {
		return ErrIndexOutOfRange
	}
	m.dialButtons[index].Store(&btn)
	return nil
}

// SetScreenTouchBar assigns a ScreenTouchBar handler for touch bar events.
// It detaches any previously assigned touch bar and provides the new one
// with a reference to the underlying segmented screen.
func (m *StreamDeckManager) SetScreenTouchBar(touchBar ScreenTouchBar) error {
	oldTouchBarPtr := m.screenTouchBar.Swap(&touchBar)
	if oldTouchBarPtr != nil {
		oldTouchBar := *oldTouchBarPtr
		if oldTouchBar != nil {
			oldTouchBar.SetUnderlyingSegmentedScreen(nil)
		}
	}

	if touchBar != nil {
		touchBar.SetUnderlyingSegmentedScreen(&StreamDeckSegmentedScreen{streamDeck: m.streamDeck})
	}
	return nil
}

// NumButtons returns the number of image buttons on the Stream Deck.
func (m *StreamDeckManager) NumButtons() int {
	return m.streamDeck.NumButtons()
}

// NumDials returns the number of rotary dials on the Stream Deck.
func (m *StreamDeckManager) NumDials() int {
	return m.streamDeck.NumDials()
}

func (m *StreamDeckManager) handleImageButtonPress(index int) {
	if index < 0 || index >= len(m.imageButtons) {
		slog.Error("Button index out of range", "Index", index)
		return
	}
	btnPtr := m.imageButtons[index].Load()
	if btnPtr == nil {
		slog.Warn("No button assigned to index", "Index", index)
		return
	}
	btn := *btnPtr
	if btn == nil {
		slog.Warn("No button assigned to index", "Index", index)
		return
	}
	btn.HandleButtonPress()
}

func (m *StreamDeckManager) handleImageButtonRelease(index int) {
	if index < 0 || index >= len(m.imageButtons) {
		slog.Error("Button index out of range", "Index", index)
		return
	}
	btnPtr := m.imageButtons[index].Load()
	if btnPtr == nil {
		slog.Warn("No button assigned to index", "Index", index)
		return
	}
	btn := *btnPtr
	if btn == nil {
		slog.Warn("No button assigned to index", "Index", index)
		return
	}
	btn.HandleButtonRelease()
}

func (m *StreamDeckManager) handleDialButtonPress(index int) {
	if index < 0 || index >= len(m.dialButtons) {
		slog.Error("Dial index out of range", "Index", index)
		return
	}
	btnPtr := m.dialButtons[index].Load()
	if btnPtr == nil {
		slog.Warn("No dial button assigned yet", "Index", index)
		return
	}
	btn := *btnPtr
	if btn == nil {
		slog.Warn("No dial button assigned to index", "Index", index)
		return
	}
	btn.HandleButtonPress()
}

func (m *StreamDeckManager) handleDialButtonRelease(index int) {
	if index < 0 || index >= len(m.dialButtons) {
		slog.Error("Dial index out of range", "Index", index)
		return
	}
	btnPtr := m.dialButtons[index].Load()
	if btnPtr == nil {
		slog.Warn("No dial button assigned to index", "Index", index)
		return
	}
	btn := *btnPtr
	if btn == nil {
		slog.Warn("No dial button assigned to index", "Index", index)
		return
	}
	btn.HandleButtonRelease()
}

func (m *StreamDeckManager) handleButtonStateChange(index int, newState bool) {
	if newState {
		m.handleImageButtonPress(index)
	} else {
		m.handleImageButtonRelease(index)
	}
}

func (m *StreamDeckManager) handleDialButtonStateChange(index int, newState bool) {
	if newState {
		m.handleDialButtonPress(index)
	} else {
		m.handleDialButtonRelease(index)
	}
}

func (m *StreamDeckManager) handleDialRotation(index int, delta int) {
	if index < 0 || index >= len(m.dials) {
		slog.Error("Dial index out of range", "Index", index)
		return
	}
	dialPtr := m.dials[index].Load()
	if dialPtr == nil {
		slog.Warn("No dial assigned to index", "Index", index)
		return
	}
	dial := *dialPtr
	if dial == nil {
		slog.Warn("No dial assigned to index", "Index", index)
		return
	}
	dial.HandleRotation(int(delta))
}

func (m *StreamDeckManager) handleTouchContact(x, y int) {
	touchBarPtr := m.screenTouchBar.Load()
	if touchBarPtr == nil {
		slog.Warn("No touch bar handler assigned yet")
		return
	}
	touchBar := *touchBarPtr
	if touchBar == nil {
		slog.Warn("No touch bar handler assigned yet")
		return
	}
	touchBar.HandleTouchContact(x, y)
}

func (m *StreamDeckManager) handleLongTouch(x, y int) {
	touchBarPtr := m.screenTouchBar.Load()
	if touchBarPtr == nil {
		slog.Warn("No touch bar handler assigned yet")
		return
	}
	touchBar := *touchBarPtr
	if touchBar == nil {
		slog.Warn("No touch bar handler assigned yet")
		return
	}
	touchBar.HandleLongTouch(x, y)
}

func (m *StreamDeckManager) handleTouchSwipe(xStart, yStart, xEnd, yEnd int) {
	touchBarPtr := m.screenTouchBar.Load()
	if touchBarPtr == nil {
		slog.Warn("No touch bar handler assigned yet")
		return
	}
	touchBar := *touchBarPtr
	if touchBar == nil {
		slog.Warn("No touch bar handler assigned yet")
		return
	}
	touchBar.HandleTouchSwipe(xStart, yStart, xEnd, yEnd)
}
func (m *StreamDeckManager) registerCallbacks() {
	callbacks := StreamDeckCallbacks{
		ButtonStateChange:     m.handleButtonStateChange,
		DialButtonStateChange: m.handleDialButtonStateChange,
		DialRotation:          m.handleDialRotation,
		TouchContact:          m.handleTouchContact,
		LongTouch:             m.handleLongTouch,
		TouchSwipe:            m.handleTouchSwipe,
	}

	m.streamDeck.RegisterCallbacks(callbacks)
}

// Done returns a channel that is closed when the underlying Stream Deck disconnects.
func (m *StreamDeckManager) Done() <-chan struct{} {
	return m.streamDeck.Done()
}

// Close resets and closes the underlying Stream Deck device.
func (m *StreamDeckManager) Close() error {
	return m.streamDeck.Close()
}

// StreamDeck returns the underlying StreamDeck instance.
// This can be used for advanced operations not covered by the StreamDeckManager.
func (m *StreamDeckManager) StreamDeck() StreamDeck {
	return m.streamDeck
}
