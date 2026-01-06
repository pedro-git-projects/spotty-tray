package config

import (
	"fmt"
	"os"
)

// DmenuColors holds the color scheme for dmenu.
type DmenuColors struct {
	NormalFG   string // -nf: normal foreground
	NormalBG   string // -nb: normal background
	SelectedFG string // -sf: selected foreground
	SelectedBG string // -sb: selected background
}

type Config struct {
	AutoLaunch bool
	IconPath   string
	Dmenu      DmenuColors
	Font       string
	MenuOnly   bool   // Just show menu and exit
	Command    string // Direct command: play, pause, next, prev, toggle
}

func DefaultColors() DmenuColors {
	return DmenuColors{
		NormalFG:   "#ebdbb2",
		NormalBG:   "#282828",
		SelectedFG: "#1d2021",
		SelectedBG: "#BB7548",
	}
}

func Parse() *Config {
	cfg := &Config{
		AutoLaunch: true,
		Dmenu:      DefaultColors(),
	}

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-n", "--no-auto-launch":
			cfg.AutoLaunch = false

		case "-i", "--icon":
			if i+1 < len(args) {
				i++
				cfg.IconPath = args[i]
			}

		case "-fn", "--font":
			if i+1 < len(args) {
				i++
				cfg.Font = args[i]
			}

		case "-nf", "--normal-fg":
			if i+1 < len(args) {
				i++
				cfg.Dmenu.NormalFG = args[i]
			}

		case "-nb", "--normal-bg":
			if i+1 < len(args) {
				i++
				cfg.Dmenu.NormalBG = args[i]
			}

		case "-sf", "--selected-fg":
			if i+1 < len(args) {
				i++
				cfg.Dmenu.SelectedFG = args[i]
			}

		case "-sb", "--selected-bg":
			if i+1 < len(args) {
				i++
				cfg.Dmenu.SelectedBG = args[i]
			}

		case "-m", "--menu":
			cfg.MenuOnly = true

		case "-c", "--cmd":
			if i+1 < len(args) {
				i++
				cfg.Command = args[i]
			}

		case "-h", "--help":
			printUsage()
			os.Exit(0)
		}
	}

	return cfg
}

func printUsage() {
	fmt.Println("spotify-tray - System tray controller for Spotify")
	fmt.Println()
	fmt.Println("Usage: spotify-tray [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -n, --no-auto-launch  Don't launch Spotify automatically")
	fmt.Println("  -i, --icon PATH       Use custom icon (PNG file)")
	fmt.Println("  -m, --menu            Show menu and exit (for keybindings)")
	fmt.Println("  -c, --cmd COMMAND     Run command and exit (play|pause|toggle|next|prev|show|hide)")
	fmt.Println("  -h, --help            Show this help")
	fmt.Println()
	fmt.Println("Dmenu colors:")
	fmt.Println("  -fn, --font FONT      Font (e.g., 'monospace:size=10')")
	fmt.Println("  -nf, --normal-fg HEX  Normal foreground color")
	fmt.Println("  -nb, --normal-bg HEX  Normal background color")
	fmt.Println("  -sf, --selected-fg HEX Selected foreground color")
	fmt.Println("  -sb, --selected-bg HEX Selected background color")
	fmt.Println()
	fmt.Println("Default colors (matching your dwm scheme):")
	fmt.Println("  -nf #20201d -nb #fefbec -sf #20201d -sb #6684e1")
	fmt.Println()
	fmt.Println("Controls (tray mode):")
	fmt.Println("  Left click:    Toggle Spotify window (show/hide)")
	fmt.Println("  Middle click:  Play/Pause")
	fmt.Println("  Right click:   Menu (dmenu/rofi)")
	fmt.Println("  Scroll up:     Next track")
	fmt.Println("  Scroll down:   Previous track")
}
