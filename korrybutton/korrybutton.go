package korrybutton

// This file defines the KorryTypeButton, which is a specialized button type for Stream Deck devices that supports two LED states (main and secondary).
// The KorryTypeButton can be used to create buttons that have a primary enabled/disabled state (main LED) and an additional secondary state (secondary LED)
// that can be used for features like indicating an active status or alert condition.

import (
	"github.com/walterschell/streamdeckmanager"
)

// KorryTypeButton is an interface that extends ImageButton with additional methods for controlling the main and secondary LED states.
type KorryTypeButton interface {
	streamdeckmanager.ImageButton
	// SetButtonEnabledLED controls the main LED state of the button. When enabled is true, the main LED is on; when false, it is off.
	SetButtonEnabledLED(enabled bool) error
	// SetSecondaryLED controls the secondary LED state of the button. This can only be set when the main LED is enabled.
	// When on is true, the secondary LED is on; when false, it is off. If the main LED is off, this method should not have any effect.
	SetSecondaryLED(on bool) error
}
