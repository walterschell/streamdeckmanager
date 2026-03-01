# streamdeckmanager

A Go library for controlling [Elgato Stream Deck](https://www.elgato.com/stream-deck) devices. Provides an interface-based, modular architecture with button abstractions, dial support, and touch bar integration, without CGo

## Features

- **Dial support** — rotary encoder handling with rotation callbacks
- **Touch bar support** — segmented screen with touch, long-touch, and swipe gesture callbacks
- **CGo-free** — uses [usbhid](https://github.com/rafaelmartins/usbhid) with purego for USB communication

## Supported Devices

| Device | Buttons | Dials | Touch Bar |
|---|:---:|:---:|:---:|
| Stream Deck+ | 8 (120×120) | 4 | 800×100 |

Additional devices can be added by registering a `StreamDeckDescription` via `devices.RegisterDevice()`.

## Installation

```sh
go get github.com/walterschell/streamdeckmanager
```

### Linux udev Rules

Stream Deck devices require udev rules for non-root access. Copy the included rules file:

```sh
sudo cp 99-streamdeck.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules
sudo udevadm trigger
```

Your user must be in the `plugdev` group:

```sh
sudo usermod -aG plugdev $USER
```

## Quick Start

```go
package main

import (
	"image/color"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/walterschell/streamdeckmanager"
	"github.com/walterschell/streamdeckmanager/devices"
	"github.com/walterschell/streamdeckmanager/korrybutton"
)

func main() {
	sd, err := devices.OpenFirstStreamDeckPlus()
	if err != nil {
		slog.Error("Failed to open Stream Deck", "error", err)
		os.Exit(1)
	}
	defer sd.Close()
	sd.Reset()

	manager := streamdeckmanager.NewStreamDeckManager(sd)

	button, err := korrybutton.NewTextKorryButton(
		"HELLO",
		func() { slog.Info("Button pressed!") },
		korrybutton.WithOutlineColor(color.RGBA{R: 0, G: 0, B: 255, A: 255}),
		korrybutton.WithOutlineWidth(10),
	)
	if err != nil {
		slog.Error("Failed to create button", "error", err)
		os.Exit(1)
	}
	button.SetButtonEnabledLED(true)

	if err := manager.SetImageButton(0, button); err != nil {
		slog.Error("Failed to assign button", "error", err)
		os.Exit(1)
	}

	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-manager.Done():
		slog.Info("Stream Deck disconnected")
	case <-sigch:
		slog.Info("Shutting down")
		manager.Close()
	}
}
```

## Package Overview

| Package | Description |
|---|---|
| `streamdeckmanager` | Core interfaces (`StreamDeck`, `Button`, `ImageButton`, `ScreenTouchBar`) and `StreamDeckManager` |
| `devices` | Hardware device implementations and discovery (`OpenFirstStreamDeckPlus`, `OpenFirstOfType`) |
| `korrybutton` | Dual-LED button types: `OutlinedKorryButton` (image-based) and `TextKorryButton` (text-based) |
| `svgbutton` | SVG-rendered button via `go-rasterize` |
| `touchbar` | Touch bar management with segmented screen areas |
| `touchbar/textsegment` | Text-rendering segment for the touch bar |
| `textutils` | Font loading and text rendering utilities |

## Architecture

The `StreamDeckManager` acts as the central dispatcher: it receives hardware events from a `StreamDeck` device and routes them to the appropriate `Button`, `Dial`, or `ScreenTouchBar` handlers. Buttons implement the `ImageButton` interface and receive a `ButtonScreen` reference for rendering. The touch bar implements the `ScreenTouchBar` interface and receives a `SegmentedScreen` for partial screen updates.

```
StreamDeck (hardware)
    └── StreamDeckManager (dispatcher)
            ├── ImageButton[0..N] ←→ ButtonScreen
            ├── Dial[0..N]
            └── ScreenTouchBar ←→ SegmentedScreen
```

## License

See repository for license details.
