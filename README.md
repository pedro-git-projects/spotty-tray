# spotty-tray

A lightweight system tray controller for Spotify on Linux, written in pure Go.

Uses the **XEmbed** protocol directly, works natively with dwm's systray patch, trayer, stalonetray, and other classic X11 system trays.

## Features

- **Auto-launch**: Starts Spotify automatically if not running
- **Left click**: Toggle window visibility (show/hide), or launch Spotify if not running
- **Middle click**: Play/Pause
- **Scroll up**: Next track
- **Scroll down**: Previous track
- **Right click**: Menu via dmenu/rofi with:
  - Play/Pause toggle
  - Previous/Next track
  - Hide/Show Window
  - Quit Spotify
  - Quit Tray Only

## Requirements

### Build

- Go 1.21+

### Runtime

- X11 (Xorg)
- A system tray using XEmbed protocol:
  - dwm with [systray patch](https://dwm.suckless.org/patches/systray/) ✅
  - trayer ✅
  - stalonetray ✅
- `wmctrl` — for window detection and activation
- `xdotool` — for window hide/show
- Spotify (via `spotify-launcher` or other method)

### Optional

- `dmenu` or `rofi` — for right-click menu

## Installation

### Arch Linux

```bash
# Required
sudo pacman -S go wmctrl xdotool

# Optional (recommended)
sudo pacman -S dmenu

# Build and install
git clone https://github.com/pedro-git-projects/spotify-tray
cd spotify-tray
./install.sh
```

### Manual Build

```bash
# Build
go build -ldflags="-s -w" -o spotify-tray ./cmd/spotify-tray

# Install
sudo install -Dm755 spotify-tray /usr/local/bin/spotify-tray
```

### Using Make

```bash
make build       # Build the binary
make release     # Build smaller release binary
make install     # Build and install to /usr/local/bin
make test        # Run tests
make lint        # Run linters
make clean       # Clean build artifacts
```

## Usage

```bash
# Normal usage (auto-launches Spotify)
spotty-tray

# Without auto-launch
spotty-tray --no-auto-launch
spotty-tray -n

# Custom icon
spotty-tray --icon /path/to/icon.png
spotty-tray -i ~/.local/share/icons/my-theme/22x22/apps/music.png

# Custom dmenu colors (e.g. gruvbox-ish)
spotty-tray -nf "#ebdbb2" -nb "#282828" -sf "#1d2021" -sb "#BB7548"

# Custom font (dmenu only)
spotty-tray -fn "Noto Sans Mono:size=12"

# All options combined
spotty-tray -n \
  -i /path/to/icon.png \
  -nf "#ebdbb2" -nb "#282828" -sf "#1d2021" -sb "#BB7548" \
  -fn "Noto Sans Mono:size=12"

# Help
spotty-tray --help
```

### Dmenu Colors

The default colors match a typical suckless/dwm scheme:

| Option | Description | Default |
|--------|-------------|---------|
| `-nf, --normal-fg` | Normal foreground | `#20201d` |
| `-nb, --normal-bg` | Normal background | `#fefbec` |
| `-sf, --selected-fg` | Selected foreground | `#20201d` |
| `-sb, --selected-bg` | Selected background | `#6684e1` |
| `-fn, --font` | Font | (system default) |

### Icon Loading

The program searches for icons in this order:

1. Custom path (if `--icon` specified)
2. Your icon theme (gruvbox-dark, Adwaita, breeze-dark, Papirus-Dark, etc.)
3. hicolor fallback theme
4. Spotify's own icons
5. Built-in fallback (music note icon)

Icon names searched: `spotify`, `audio-x-generic`, `applications-multimedia`, `multimedia-audio-player`, `audio-headphones`, `music`

### With dwm

Add to your `~/.xinitrc` before `exec dwm`:

```bash
spotty-tray &
exec dwm
```

**Important:** Do NOT run `snixembed` alongside `spotty-tray` — this will cause duplicate tray icons.

## How It Works

### Packages

- **config**: Parses CLI flags and provides configuration
- **spotify**: Controls Spotify via MPRIS2 D-Bus interface
  - `controller.go`: Playback control (play/pause, next, previous, quit)
  - `window.go`: Window management (show/hide/toggle)
- **tray**: Implements the system tray icon
  - `tray.go`: X11 window creation and event handling
  - `icon.go`: Icon loading with theme support and fallback
  - `menu.go`: Right-click menu via dmenu/rofi
- **xembed**: Low-level XEmbed protocol implementation

### Protocols Used

1. **XEmbed**: The classic X11 system tray protocol
2. **MPRIS2**: D-Bus interface for media player control
3. **DBusMenu**: Would be used for native menus (we use dmenu/rofi instead)

## Troubleshooting

### "No system tray found"

Make sure your system tray is running before spotify-tray. For dwm, ensure you have the systray patch applied.

### Icon not appearing

The program searches common icon theme paths. Use `--icon` to specify a custom PNG.

### Right-click menu not working

Install dmenu or rofi:
```bash
sudo pacman -S dmenu
```

### Window toggle not working

Make sure `wmctrl` and `xdotool` are installed:
```bash
sudo pacman -S wmctrl xdotool
```

### Duplicate tray icons

Stop running `snixembed`. This program provides its own tray icon.

## License

MIT

## See Also

- [spotify-launcher](https://github.com/kpcyrd/spotify-launcher)
- [playerctl](https://github.com/altdesktop/playerctl)
- [MPRIS2 Specification](https://specifications.freedesktop.org/mpris-spec/latest/)
- [XEmbed Specification](https://specifications.freedesktop.org/xembed-spec/)
