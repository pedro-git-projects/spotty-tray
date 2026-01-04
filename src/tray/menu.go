package tray

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/pedro-git-projects/spotty-tray/src/spotify"
)

// Menu handles the right-click menu via dmenu/rofi.
type Menu struct {
	spotify *spotify.Controller
}

func NewMenu(ctrl *spotify.Controller) *Menu {
	return &Menu{spotify: ctrl}
}

// Show displays the menu and handles the user's selection.
func (m *Menu) Show() {
	running, status, track := m.spotify.Status()
	visible := m.spotify.WindowVisible()

	items := m.buildMenuItems(running, status, visible)
	prompt := m.buildPrompt(running, track)

	choice, err := m.showMenu(items, prompt)
	if err != nil {
		return // User cancelled
	}

	m.handleChoice(choice)
}

func (m *Menu) buildMenuItems(running bool, status string, visible bool) []string {
	if !running {
		return []string{"Launch Spotify", "---", "Quit Tray Only"}
	}

	playPause := "Play"
	if status == "Playing" {
		playPause = "Pause"
	}

	toggleWindow := "Hide Window"
	if !visible {
		toggleWindow = "Show Window"
	}

	return []string{
		playPause,
		"Next",
		"Previous",
		"---",
		toggleWindow,
		"---",
		"Quit Spotify",
		"Quit Tray Only",
	}
}

func (m *Menu) buildPrompt(running bool, track string) string {
	if !running {
		return "Spotify (not running)"
	}
	return truncate(track, 30)
}

func (m *Menu) showMenu(items []string, prompt string) (string, error) {
	var cmd *exec.Cmd

	if _, err := exec.LookPath("dmenu"); err == nil {
		cmd = exec.Command("dmenu", "-i", "-l", fmt.Sprintf("%d", len(items)), "-p", prompt)
	} else if _, err := exec.LookPath("rofi"); err == nil {
		cmd = exec.Command("rofi", "-dmenu", "-i", "-p", prompt)
	} else {
		log.Println("No menu program found (dmenu/rofi)")
		return "", fmt.Errorf("no menu program")
	}

	input := strings.Join(items, "\n") + "\n"
	cmd.Stdin = strings.NewReader(input)

	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	choice := strings.TrimSpace(string(output))
	log.Printf("Menu choice: %q", choice)

	return choice, nil
}

func (m *Menu) handleChoice(choice string) {
	switch choice {
	case "Play", "Pause":
		m.spotify.PlayPause()
	case "Next":
		m.spotify.Next()
	case "Previous":
		m.spotify.Previous()
	case "Hide Window", "Show Window":
		m.spotify.ToggleWindow()
	case "Launch Spotify":
		m.spotify.Launch()
	case "Quit Spotify":
		m.spotify.Quit()
		os.Exit(0)
	case "Quit Tray Only":
		os.Exit(0)
	}

	time.Sleep(100 * time.Millisecond)
	m.spotify.Update()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
