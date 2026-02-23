package main

import (
	"image/color"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/walterschell/streamdeckmanager"
	"github.com/walterschell/streamdeckmanager/touchbar/textsegment"
)

// buttonStateManager tracks a boolean state and notifies registered callbacks on change.
type buttonStateManager struct {
	state          bool
	stateChangeCBs []func(newState bool)
}

func (b *buttonStateManager) ToggleState() {
	slog.Info("Toggling state", "oldState", b.state)
	b.SetState(!b.state)
}

func (b *buttonStateManager) SetState(newState bool) {
	if b.state != newState {
		b.state = newState
		for _, cb := range b.stateChangeCBs {
			cb(newState)
		}
	}
}

func (b *buttonStateManager) AddStateChangeCallback(cb func(newState bool)) {
	b.stateChangeCBs = append(b.stateChangeCBs, cb)
	cb(b.state)
}

func main() {
	for {
		// Reset signal handling each iteration so we can block on device discovery
		signal.Reset(syscall.SIGINT, syscall.SIGTERM)

		sd, err := streamdeckmanager.OpenFirstStreamDeckPlus()
		if err != nil {
			slog.Error("Failed to open Stream Deck Plus", "error", err)
			time.Sleep(5 * time.Second)
			continue
		}
		slog.Info("Stream Deck Plus opened")
		sd.Reset()

		// Set up the manager which handles button/dial dispatch
		manager := streamdeckmanager.NewStreamDeckManager(sd)

		// --- BATT (power) button on key 0 ---
		powerStateManager := &buttonStateManager{}
		powerButton, err := streamdeckmanager.NewTextKorryButton(
			"BATT",
			powerStateManager.ToggleState,
			streamdeckmanager.WithOutlineColor(color.RGBA{R: 0, G: 0, B: 255, A: 255}),
			streamdeckmanager.WithOutlineWidth(10),
			streamdeckmanager.WithMargin(5),
		)
		if err != nil {
			slog.Error("Failed to create BATT button", "error", err)
			return
		}
		powerStateManager.AddStateChangeCallback(func(on bool) {
			powerButton.SetSecondaryLED(on)
		})
		powerButton.SetButtonEnabledLED(true)
		if err := manager.SetImageButton(0, powerButton); err != nil {
			slog.Error("Failed to assign BATT button", "error", err)
			return
		}

		// --- FUEL button on key 1 ---
		fuelStateManager := &buttonStateManager{}
		fuelButton, err := streamdeckmanager.NewTextKorryButton(
			"FUEL",
			fuelStateManager.ToggleState,
			streamdeckmanager.WithOutlineColor(color.RGBA{R: 0, G: 0, B: 255, A: 255}),
			streamdeckmanager.WithOutlineWidth(10),
		)
		if err != nil {
			slog.Error("Failed to create FUEL button", "error", err)
			return
		}
		if err := manager.SetImageButton(1, fuelButton); err != nil {
			slog.Error("Failed to assign FUEL button", "error", err)
			return
		}

		// Wire up cross-button logic: BATT controls whether FUEL is enabled
		powerSourcesCount := 0
		powerStateManager.AddStateChangeCallback(func(on bool) {
			slog.Info("Power state changed", "on", on, "powerSources", powerSourcesCount)
			if on {
				powerSourcesCount++
			} else {
				powerSourcesCount--
			}
			fuelButton.SetButtonEnabledLED(powerSourcesCount > 0)
		})
		powerSourcesCount = 0
		fuelStateManager.AddStateChangeCallback(func(on bool) {
			fuelButton.SetSecondaryLED(on)
		})

		// --- Touchbar: status text segment spanning the full bar ---
		barDims := streamdeckmanager.StreamDeckPlusDescription.TouchBarDimensions
		statusSegment := textsegment.NewTextSegment(
			0, 0, barDims.Width, barDims.Height,
			textsegment.WithBackgroundColor(color.RGBA{R: 0xff, G: 0, B: 0, A: 0xff}),
			textsegment.WithTextColor(color.White),
		)
		statusSegment.SetStreamDeck(sd)
		statusSegment.SetText("SIMPLE EXAMPLE")

		// Wait for disconnect or shutdown signal
		signalch := make(chan os.Signal, 1)
		signal.Notify(signalch, syscall.SIGINT, syscall.SIGTERM)

		select {
		case <-manager.Done():
			slog.Info("Stream Deck disconnected")
		case <-signalch:
			slog.Info("Received shutdown signal")
			manager.Close()
			return
		}
	}
}
