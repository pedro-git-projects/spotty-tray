package spotify

import (
	"log"
	"os/exec"
	"strings"
	"time"
)

// GetWindowID finds Spotify's X11 window ID.
func (c *Controller) GetWindowID() string {
	// Try xdotool with class first (most reliable)
	if id := c.findWindowByClass(); id != "" {
		return id
	}

	// Fallback to name search
	if id := c.findWindowByName(); id != "" {
		return id
	}

	// Fallback to wmctrl
	return c.findWindowByWmctrl()
}

func (c *Controller) findWindowByClass() string {
	cmd := exec.Command("xdotool", "search", "--class", "spotify")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	s := strings.TrimSpace(string(output))
	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			log.Printf("Found Spotify window via xdotool class: %s", line)
			return line
		}
	}
	return ""
}

func (c *Controller) findWindowByName() string {
	cmd := exec.Command("xdotool", "search", "--name", "Spotify")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	s := strings.TrimSpace(string(output))
	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			log.Printf("Found Spotify window via xdotool name: %s", line)
			return line
		}
	}

	return ""
}

func (c *Controller) findWindowByWmctrl() string {
	cmd := exec.Command("wmctrl", "-l")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	for line := range strings.SplitSeq(string(output), "\n") {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "spotify") && !strings.Contains(lower, "spotify-tray") {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				log.Printf("Found Spotify window via wmctrl: %s", fields[0])
				return fields[0]
			}
		}
	}

	return ""
}

func (c *Controller) ToggleWindow() {
	c.mu.Lock()
	running := c.running
	visible := c.windowVisible
	savedID := c.windowID
	c.mu.Unlock()

	log.Printf("ToggleWindow: running=%v, visible=%v, savedID=%s", running, visible, savedID)

	if !running {
		c.Launch()
		return
	}

	// Window is hidden; show it
	if !visible && savedID != "" {
		c.showWindow(savedID)
		return
	}

	// Find current window
	winID := c.GetWindowID()
	if winID == "" {
		log.Println("Could not find Spotify window - it may already be hidden")
		if savedID != "" {
			c.mu.Lock()
			c.windowVisible = false
			c.mu.Unlock()
		}
		return
	}

	// Window is visible; hide it
	c.hideWindow(winID)
}

func (c *Controller) showWindow(winID string) {
	log.Printf("Showing hidden Spotify window %s", winID)

	cmd := exec.Command("xdotool", "windowmap", winID)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("windowmap error: %v, output: %s", err, out)
	}

	time.Sleep(100 * time.Millisecond)

	cmd = exec.Command("xdotool", "windowactivate", winID)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("windowactivate error: %v, output: %s", err, out)
	}

	c.mu.Lock()
	c.windowVisible = true
	c.mu.Unlock()
}

func (c *Controller) hideWindow(winID string) {
	log.Printf("Hiding Spotify window %s", winID)

	cmd := exec.Command("xdotool", "windowunmap", winID)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("windowunmap error: %v, output: %s", err, out)
		return
	}

	c.mu.Lock()
	c.windowVisible = false
	c.windowID = winID
	c.mu.Unlock()

	log.Printf("Window hidden, saved ID: %s", winID)
}
