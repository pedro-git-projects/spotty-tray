# spotty-tray

A lightweight system tray controller for Spotify on Linux, written in pure Go.

Uses the **XEmbed** protocol directly — works natively with dwm's systray patch, trayer, stalonetray, and other classic X11 system trays.

## Features

- **Single instance**: All commands talk to one running tray via Unix socket IPC
- **Auto-launch**: Starts Spotify automatically if not running
- **Keyboard control**: Full control via CLI commands (perfect for dwm keybindings)
- **Mouse control**:
  - Left click: Toggle window (show/hide)
  - Middle click: Play/Pause
  - Right click: dmenu/rofi menu
  - Scroll: Next/Previous track

## Quick Start

```bash
# Install (Arch Linux)
sudo pacman -S go wmctrl xdotool dmenu
git clone https://github.com/pedro-git-projects/spotty-tray
cd spotty-tray
make install

# Run
spotty-tray &
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│  spotty-tray (tray mode — single instance)                  │
│  ├── Tray Icon (XEmbed)                                     │
│  ├── Spotify Controller (D-Bus MPRIS)                       │
│  ├── Window State (tracks hidden windows)                   │
│  └── IPC Server: $XDG_RUNTIME_DIR/spotty-tray.sock          │
└─────────────────────────────────────────────────────────────┘
        ▲
        │ Unix Socket
        │
┌───────┴───────┐    ┌───────────────┐    ┌───────────────┐
│ --cmd next    │    │ --cmd toggle  │    │ --menu        │
│ (dwm hotkey)  │    │ (dwm hotkey)  │    │ (dwm hotkey)  │
└───────────────┘    └───────────────┘    └───────────────┘
```

All `--cmd` and `--menu` invocations connect to the running tray instance. This ensures window state (show/hide) is preserved correctly.

## Project Structure

```
spotty-tray/
├── go.mod
├── go.sum
├── Makefile
├── README.md
└── src/
    ├── main.go              # Entry point, CLI handling
    ├── config/
    │   └── config.go        # CLI flags and configuration
    ├── ipc/
    │   └── ipc.go           # Unix socket IPC (server + client)
    ├── spotify/
    │   ├── controller.go    # MPRIS D-Bus playback control
    │   └── window.go        # X11 window management
    ├── tray/
    │   ├── tray.go          # XEmbed tray icon + event handling
    │   ├── icon.go          # Icon loading and fallback
    │   └── menu.go          # dmenu/rofi menu
    └── xembed/
        └── xembed.go        # XEmbed protocol helpers
```

## Usage

### Tray Mode (default)

```bash
spotty-tray                    # Start tray, auto-launch Spotify
spotty-tray -n                 # Start tray, don't auto-launch Spotify
```

### CLI Commands (for keybindings)

These connect to the running tray via IPC:

```bash
spotty-tray --menu             # Show dmenu with all options
spotty-tray --cmd toggle       # Play/Pause
spotty-tray --cmd next         # Next track
spotty-tray --cmd prev         # Previous track
spotty-tray --cmd togglewindow # Show/Hide Spotify window
spotty-tray --cmd status       # Print "Playing: Artist - Track"
spotty-tray --cmd quit         # Quit Spotify
```

### Customization

```bash
# Custom icon
spotty-tray -i /path/to/icon.png

# Custom dmenu colors (gruvbox example)
spotty-tray -nf "#ebdbb2" -nb "#282828" -sf "#1d2021" -sb "#BB7548"

# Custom font
spotty-tray -fn "Noto Sans Mono:size=12"
```

| Option | Description | Default |
|--------|-------------|---------|
| `-n, --no-auto-launch` | Don't start Spotify automatically | false |
| `-i, --icon` | Custom icon path (PNG) | (auto-detect) |
| `-m, --menu` | Show menu and exit | — |
| `-c, --cmd` | Run command and exit | — |
| `-nf` | dmenu normal foreground | `#20201d` |
| `-nb` | dmenu normal background | `#fefbec` |
| `-sf` | dmenu selected foreground | `#20201d` |
| `-sb` | dmenu selected background | `#6684e1` |
| `-fn` | dmenu font | (system default) |

---

## DWM Integration

### 1. Add to ~/.xinitrc

```bash
# Before exec dwm
spotty-tray &
exec dwm
```

### 2. Configure keybindings in config.h

```c
/* Spotty-tray commands */
static const char *spotifymenu[]   = { "spotty-tray", "--menu", NULL };
static const char *spotifytoggle[] = { "spotty-tray", "--cmd", "toggle", NULL };
static const char *spotifynext[]   = { "spotty-tray", "--cmd", "next", NULL };
static const char *spotifyprev[]   = { "spotty-tray", "--cmd", "prev", NULL };
static const char *spotifywindow[] = { "spotty-tray", "--cmd", "togglewindow", NULL };

/* In keys[] array */
{ MODKEY,           XK_m,      spawn, {.v = spotifymenu } },
{ MODKEY,           XK_Right,  spawn, {.v = spotifynext } },
{ MODKEY,           XK_Left,   spawn, {.v = spotifyprev } },
{ MODKEY|ShiftMask, XK_p,      spawn, {.v = spotifytoggle } },
{ MODKEY|ShiftMask, XK_s,      spawn, {.v = spotifywindow } },
```

### 3. Optional: Media keys

```c
#include <X11/XF86keysym.h>

{ 0, XF86XK_AudioPlay, spawn, {.v = spotifytoggle } },
{ 0, XF86XK_AudioNext, spawn, {.v = spotifynext } },
{ 0, XF86XK_AudioPrev, spawn, {.v = spotifyprev } },
```

### 4. Match your dmenu colors

If your dwm uses:
```c
static const char col_gray1[] = "#282828";
static const char col_gray3[] = "#ebdbb2";
static const char col_gray4[] = "#1d2021";
static const char col_cyan[]  = "#BB7548";
```

Start with:
```bash
spotty-tray -nf "#ebdbb2" -nb "#282828" -sf "#1d2021" -sb "#BB7548" &
```

**Important:** Do NOT run `snixembed` alongside `spotty-tray` — this will cause duplicate tray icons.

---

## Requirements

### Build
- Go 1.21+

### Runtime
- X11 (Xorg)
- System tray with XEmbed: dwm+systray, trayer, stalonetray
- `wmctrl` — window detection
- `xdotool` — window show/hide
- `dmenu` or `rofi` — menu (optional but recommended)
- Spotify (`spotify-launcher`, AUR, or flatpak)

## Installation

### Arch Linux

```bash
sudo pacman -S go wmctrl xdotool dmenu
git clone https://github.com/pedro-git-projects/spotty-tray
cd spotty-tray
make install
```

### Manual Build

```bash
go build -ldflags="-s -w" -o spotty-tray ./src
sudo install -Dm755 spotty-tray /usr/local/bin/spotty-tray
```

### Using Make

```bash
make build       # Build the binary
make release     # Build smaller release binary
make install     # Build and install to /usr/local/bin
make clean       # Clean build artifacts
```

---

## Troubleshooting

### "Another instance is already running"
Only one tray instance can run. Kill the old one:
```bash
pkill spotty-tray
spotty-tray &
```

### "Tray not running, executing directly via D-Bus"
Start the tray first, then use `--cmd`/`--menu`.

### Duplicate tray icons
Don't run `snixembed` — spotty-tray provides its own XEmbed icon.

### Window toggle not working
```bash
sudo pacman -S wmctrl xdotool
```

### Menu not appearing
```bash
sudo pacman -S dmenu
```

---

## License

MIT

## See Also

- [dwm systray patch](https://dwm.suckless.org/patches/systray/)
- [spotify-launcher](https://github.com/kpcyrd/spotify-launcher)
- [MPRIS2 Specification](https://specifications.freedesktop.org/mpris-spec/latest/)
- [XEmbed Specification](https://specifications.freedesktop.org/xembed-spec/)
