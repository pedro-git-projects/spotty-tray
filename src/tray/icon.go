package tray

import (
	"fmt"
	"image/png"
	"log"
	"os"
)

// IconLoader handles loading and processing tray icons.
type IconLoader struct {
	customPath string
	targetSize int
}

func NewIconLoader(customPath string, targetSize int) *IconLoader {
	return &IconLoader{
		customPath: customPath,
		targetSize: targetSize,
	}
}

// Load attempts to load an icon from various sources.
// Returns the BGRA pixel data and dimensions.
func (l *IconLoader) Load() ([]byte, int, int, error) {
	// Try custom path first
	if l.customPath != "" {
		if data, w, h, err := l.loadAndResize(l.customPath); err == nil {
			log.Printf("Loaded custom icon: %s", l.customPath)
			return data, w, h, nil
		}
		log.Printf("Warning: Could not load custom icon %s", l.customPath)
	}

	// Search for icons
	if data, w, h, path, err := l.searchIcons(); err == nil {
		log.Printf("Loaded icon: %s", path)
		return data, w, h, nil
	}

	return nil, 0, 0, fmt.Errorf("no icon found")
}

func (l *IconLoader) loadAndResize(path string) ([]byte, int, int, error) {
	data, w, h, err := loadPNG(path)
	if err != nil {
		return nil, 0, 0, err
	}

	if w != l.targetSize || h != l.targetSize {
		data = resizeIcon(data, w, h, l.targetSize, l.targetSize)
	}

	return data, l.targetSize, l.targetSize, nil
}

func (l *IconLoader) searchIcons() ([]byte, int, int, string, error) {
	homeDir, _ := os.UserHomeDir()

	iconNames := []string{
		"spotify",
		"audio-x-generic",
		"applications-multimedia",
		"multimedia-audio-player",
		"audio-headphones",
		"music",
		"rhythmbox",
		"media-playback-start",
	}

	themeDirs := []string{
		homeDir + "/.local/share/icons/oomox-gruvbox-dark",
		homeDir + "/.local/share/icons/Gruvbox-Material-Dark",
		homeDir + "/.local/share/icons/gruvbox-dark-icons-gtk",
		homeDir + "/.icons/oomox-gruvbox-dark",
		homeDir + "/.icons/Gruvbox-Material-Dark",
		"/usr/share/icons/oomox-gruvbox-dark",
		"/usr/share/icons/Gruvbox-Material-Dark",
		"/usr/share/icons/gruvbox-dark-icons-gtk",
		"/usr/share/icons/Adwaita",
		"/usr/share/icons/breeze-dark",
		"/usr/share/icons/Papirus-Dark",
		"/usr/share/icons/hicolor",
		"/usr/share/spotify-launcher/icons",
		"/usr/share/spotify/icons",
		"/opt/spotify/icons",
		"/usr/share/pixmaps",
	}

	sizes := []string{"22x22", "24x24", "16x16", "32x32", "48x48"}
	categories := []string{"apps", "devices", "places", "status", "actions", "mimetypes", ""}

	for _, iconName := range iconNames {
		for _, themeDir := range themeDirs {
			for _, size := range sizes {
				for _, category := range categories {
					var path string
					if category != "" {
						path = fmt.Sprintf("%s/%s/%s/%s.png", themeDir, size, category, iconName)
					} else {
						path = fmt.Sprintf("%s/%s/%s.png", themeDir, size, iconName)
					}

					if data, w, h, err := l.loadAndResize(path); err == nil {
						return data, w, h, path, nil
					}
				}
			}
		}

		// Try direct Spotify icon paths
		directPaths := []string{
			fmt.Sprintf("/usr/share/spotify-launcher/icons/%s-linux-128.png", iconName),
			fmt.Sprintf("/usr/share/spotify-launcher/icons/%s-linux-22.png", iconName),
			fmt.Sprintf("/usr/share/pixmaps/%s.png", iconName),
		}
		for _, path := range directPaths {
			if data, w, h, err := l.loadAndResize(path); err == nil {
				return data, w, h, path, nil
			}
		}
	}

	return nil, 0, 0, "", fmt.Errorf("no icon found in search paths")
}

// CreateFallback creates a fallback music note icon.
func (l *IconLoader) CreateFallback() ([]byte, int, int) {
	size := l.targetSize
	data := make([]byte, size*size*4)

	// Gruvbox foreground color
	fgColor := [4]byte{0xD5, 0xC4, 0xA1, 0xFF} // BGRA
	bgColor := [4]byte{0x00, 0x00, 0x00, 0x00} // Transparent

	s := float64(size) / 22.0

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			idx := (y*size + x) * 4
			nx := float64(x) / s
			ny := float64(y) / s

			pixel := bgColor

			// Left note head
			dx1, dy1 := (nx-6)/3.5, (ny-16)/2.5
			if dx1*dx1+dy1*dy1 <= 1 {
				pixel = fgColor
			}

			// Right note head
			dx2, dy2 := (nx-14)/3.5, (ny-14)/2.5
			if dx2*dx2+dy2*dy2 <= 1 {
				pixel = fgColor
			}

			// Left stem
			if nx >= 8 && nx <= 10 && ny >= 4 && ny <= 16 {
				pixel = fgColor
			}

			// Right stem
			if nx >= 16 && nx <= 18 && ny >= 2 && ny <= 14 {
				pixel = fgColor
			}

			// Connecting beam
			beamY := 4.0 - (nx-8)*0.2
			if nx >= 8 && nx <= 18 && ny >= beamY-1.5 && ny <= beamY+1.5 {
				pixel = fgColor
			}

			copy(data[idx:idx+4], pixel[:])
		}
	}

	log.Println("Using fallback music note icon")
	return data, size, size
}

func loadPNG(path string) ([]byte, int, int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, 0, 0, err
	}
	defer file.Close()

	img, err := png.Decode(file)
	if err != nil {
		return nil, 0, 0, err
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Convert to BGRA (X11 format)
	data := make([]byte, width*height*4)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			idx := (y*width + x) * 4
			data[idx+0] = byte(b >> 8)
			data[idx+1] = byte(g >> 8)
			data[idx+2] = byte(r >> 8)
			data[idx+3] = byte(a >> 8)
		}
	}

	return data, width, height, nil
}

func resizeIcon(data []byte, srcW, srcH, dstW, dstH int) []byte {
	result := make([]byte, dstW*dstH*4)
	for y := 0; y < dstH; y++ {
		for x := 0; x < dstW; x++ {
			srcX := x * srcW / dstW
			srcY := y * srcH / dstH
			srcIdx := (srcY*srcW + srcX) * 4
			dstIdx := (y*dstW + x) * 4
			copy(result[dstIdx:dstIdx+4], data[srcIdx:srcIdx+4])
		}
	}
	return result
}
