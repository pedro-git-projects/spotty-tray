package spotify

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	busName         = "org.mpris.MediaPlayer2.spotify"
	objectPath      = "/org/mpris/MediaPlayer2"
	playerInterface = "org.mpris.MediaPlayer2.Player"
	mprisInterface  = "org.mpris.MediaPlayer2"
	propsInterface  = "org.freedesktop.DBus.Properties"
)

// Controller manages Spotify playback and window state via D-Bus.
type Controller struct {
	conn *dbus.Conn

	mu             sync.RWMutex
	running        bool
	playbackStatus string
	trackInfo      string
	windowVisible  bool
	windowID       string
}

func NewController(conn *dbus.Conn) *Controller {
	c := &Controller{
		conn:           conn,
		playbackStatus: "Stopped",
		trackInfo:      "Spotify",
		windowVisible:  true,
	}
	c.Update()
	return c
}

func BusName() string {
	return busName
}

func ObjectPath() dbus.ObjectPath {
	return objectPath
}

// PropsInterface returns the D-Bus properties interface name.
func PropsInterface() string {
	return propsInterface
}

func (c *Controller) Update() {
	c.mu.Lock()
	defer c.mu.Unlock()

	obj := c.conn.Object(busName, objectPath)
	call := obj.Call(propsInterface+".Get", 0, playerInterface, "PlaybackStatus")

	if call.Err != nil {
		c.running = false
		c.playbackStatus = "Stopped"
		c.trackInfo = "Spotify (not running)"
		c.windowVisible = true
		c.windowID = ""
		return
	}

	var variant dbus.Variant
	if err := call.Store(&variant); err != nil {
		c.running = false
		return
	}

	c.running = true
	if status, ok := variant.Value().(string); ok {
		c.playbackStatus = status
	}

	c.trackInfo = c.fetchTrackInfo()
}

func (c *Controller) fetchTrackInfo() string {
	obj := c.conn.Object(busName, objectPath)
	call := obj.Call(propsInterface+".Get", 0, playerInterface, "Metadata")

	if call.Err != nil {
		return "Spotify"
	}

	var variant dbus.Variant
	if err := call.Store(&variant); err != nil {
		return "Spotify"
	}

	metadata, ok := variant.Value().(map[string]dbus.Variant)
	if !ok {
		return "Spotify"
	}

	title := "Unknown"
	artist := "Unknown"

	if t, exists := metadata["xesam:title"]; exists {
		if s, ok := t.Value().(string); ok {
			title = s
		}
	}

	if a, exists := metadata["xesam:artist"]; exists {
		if artists, ok := a.Value().([]string); ok && len(artists) > 0 {
			artist = artists[0]
		}
	}

	return fmt.Sprintf("%s - %s", artist, title)
}

// Status returns the current state: running, playback status, and track info.
func (c *Controller) Status() (running bool, status, track string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.running, c.playbackStatus, c.trackInfo
}

func (c *Controller) IsRunning() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.running
}

func (c *Controller) WindowVisible() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.windowVisible
}

func (c *Controller) callMethod(method string) {
	c.mu.RLock()
	running := c.running
	c.mu.RUnlock()

	if !running {
		return
	}

	obj := c.conn.Object(busName, objectPath)
	obj.Call(playerInterface+"."+method, 0)
}

func (c *Controller) PlayPause() {
	c.callMethod("PlayPause")
}

func (c *Controller) Next() {
	c.callMethod("Next")
}

func (c *Controller) Previous() {
	c.callMethod("Previous")
}

// Raise brings the Spotify window to the foreground.
func (c *Controller) Raise() {
	c.mu.RLock()
	running := c.running
	c.mu.RUnlock()

	if !running {
		return
	}

	obj := c.conn.Object(busName, objectPath)
	call := obj.Call(mprisInterface+".Raise", 0)
	if call.Err != nil {
		exec.Command("wmctrl", "-a", "Spotify").Run()
	}
}

func (c *Controller) Quit() {
	c.mu.RLock()
	running := c.running
	c.mu.RUnlock()

	if !running {
		return
	}

	obj := c.conn.Object(busName, objectPath)
	call := obj.Call(mprisInterface+".Quit", 0)
	if call.Err == nil {
		log.Println("Quit Spotify via MPRIS")
		return
	}

	log.Println("MPRIS Quit failed, killing process...")
	exec.Command("pkill", "-x", "spotify").Run()
}

// Launch starts the Spotify client.
func (c *Controller) Launch() {
	launchers := []string{"spotify-launcher", "spotify", "flatpak run com.spotify.Client"}

	for _, launcher := range launchers {
		parts := strings.Fields(launcher)
		if _, err := exec.LookPath(parts[0]); err == nil {
			cmd := exec.Command(parts[0], parts[1:]...)
			cmd.Start()
			log.Printf("Launched Spotify via %s", parts[0])

			c.mu.Lock()
			c.windowVisible = true
			c.windowID = ""
			c.mu.Unlock()

			go c.waitForStartup()
			return
		}
	}
	log.Println("Could not find spotify-launcher or spotify")
}

func (c *Controller) waitForStartup() {
	for i := 0; i < 30; i++ {
		time.Sleep(500 * time.Millisecond)
		c.Update()
		if c.IsRunning() {
			log.Println("Spotify is now running")
			return
		}
	}
}
