package config

import (
	"fmt"
	"os"
)

type Config struct {
	AutoLaunch bool
	IconPath   string
}

func Parse() *Config {
	cfg := &Config{
		AutoLaunch: true,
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
	fmt.Println("  -h, --help            Show this help")
	fmt.Println()
	fmt.Println("Controls:")
	fmt.Println("  Left click:    Toggle Spotify window (show/hide), launch if not running")
	fmt.Println("  Middle click:  Play/Pause")
	fmt.Println("  Right click:   Menu (dmenu/rofi)")
	fmt.Println("  Scroll up:     Next track")
	fmt.Println("  Scroll down:   Previous track")
}
