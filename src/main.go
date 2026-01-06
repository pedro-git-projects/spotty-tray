// spotify-tray is a system tray controller for Spotify on Linux.
//
// It uses the XEmbed protocol for the system tray and MPRIS D-Bus
// interface for controlling Spotify playback.
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/pedro-git-projects/spotty-tray/src/config"
	"github.com/pedro-git-projects/spotty-tray/src/ipc"
	"github.com/pedro-git-projects/spotty-tray/src/spotify"
	"github.com/pedro-git-projects/spotty-tray/src/tray"
)

func main() {
	cfg := config.Parse()

	// Handle --cmd flag (send to running tray via IPC)
	if cfg.Command != "" {
		runCommandViaIPC(cfg.Command)
		return
	}

	// Handle --menu flag (send to running tray via IPC)
	if cfg.MenuOnly {
		runCommandViaIPC("menu")
		return
	}

	// Normal tray mode
	runTrayMode(cfg)
}

func runCommandViaIPC(command string) {
	client := ipc.NewClient()

	// Check if tray is running
	if !client.IsServerRunning() {
		// Fallback: run command directly via D-Bus (limited functionality)
		log.Println("Tray not running, executing directly via D-Bus...")
		runCommandDirect(command)
		return
	}

	// Send command to running tray
	response, err := client.Send(command)
	if err != nil {
		log.Fatalf("Failed to send command: %v", err)
	}

	// Print response if it's not just "ok"
	if response != "ok" {
		fmt.Println(response)
	}
}

func runCommandDirect(command string) {
	// Direct D-Bus connection for when tray isn't running
	dbusConn, err := dbus.SessionBus()
	if err != nil {
		log.Fatalf("Failed to connect to D-Bus: %v", err)
	}
	defer dbusConn.Close()

	ctrl := spotify.NewController(dbusConn)

	switch strings.ToLower(command) {
	case "play":
		if _, status, _ := ctrl.Status(); status != "Playing" {
			ctrl.PlayPause()
		}
	case "pause":
		if _, status, _ := ctrl.Status(); status == "Playing" {
			ctrl.PlayPause()
		}
	case "toggle", "playpause":
		ctrl.PlayPause()
	case "next":
		ctrl.Next()
	case "prev", "previous":
		ctrl.Previous()
	case "show":
		ctrl.Raise()
	case "quit", "stop":
		ctrl.Quit()
	case "status":
		running, status, track := ctrl.Status()
		if !running {
			fmt.Println("stopped")
		} else {
			fmt.Printf("%s: %s\n", status, track)
		}
	case "launch":
		ctrl.Launch()
	case "menu":
		log.Println("Menu requires tray to be running. Start with: spotty-tray")
	default:
		log.Fatalf("Unknown command: %s", command)
	}
}

func runTrayMode(cfg *config.Config) {
	// Check if another instance is already running
	client := ipc.NewClient()
	if client.IsServerRunning() {
		log.Fatal("Another instance of spotty-tray is already running")
	}

	// Connect to D-Bus
	dbusConn, err := dbus.SessionBus()
	if err != nil {
		log.Fatalf("Failed to connect to D-Bus: %v", err)
	}
	defer dbusConn.Close()

	// Create Spotify controller
	ctrl := spotify.NewController(dbusConn)

	// Auto-launch Spotify if configured and not running
	if cfg.AutoLaunch && !ctrl.IsRunning() {
		log.Println("Spotify not running, launching...")
		ctrl.Launch()
	}

	// Create tray icon
	icon, err := tray.New(ctrl, cfg)
	if err != nil {
		log.Fatalf("Failed to create tray icon: %v", err)
	}
	defer icon.Close()

	// Dock with system tray
	if err := icon.Dock(); err != nil {
		log.Fatalf("Failed to dock with system tray: %v", err)
	}

	// Start IPC server
	ipcServer, err := ipc.NewServer(icon.HandleCommand)
	if err != nil {
		log.Printf("Warning: Could not start IPC server: %v", err)
		log.Println("CLI commands (--cmd, --menu) will use D-Bus fallback")
	} else {
		defer ipcServer.Close()
		go ipcServer.Run()
		log.Printf("IPC server listening on %s", ipc.SocketPath())
	}

	// Set up D-Bus signal monitoring
	setupDBusSignals(dbusConn, ctrl)

	// Start periodic update
	go periodicUpdate(ctrl)

	// Handle shutdown signals
	go handleShutdown(icon, ipcServer)

	printStartupMessage()

	// Run the X11 event loop
	icon.Run()
}

func setupDBusSignals(conn *dbus.Conn, ctrl *spotify.Controller) {
	conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.DBus"),
		dbus.WithMatchMember("NameOwnerChanged"),
		dbus.WithMatchArg(0, spotify.BusName()),
	)
	conn.AddMatchSignal(
		dbus.WithMatchInterface(spotify.PropsInterface()),
		dbus.WithMatchMember("PropertiesChanged"),
		dbus.WithMatchObjectPath(spotify.ObjectPath()),
	)

	signals := make(chan *dbus.Signal, 10)
	conn.Signal(signals)

	go func() {
		for range signals {
			ctrl.Update()
		}
	}()
}

func periodicUpdate(ctrl *spotify.Controller) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		ctrl.Update()
	}
}

func handleShutdown(icon *tray.Icon, ipcServer *ipc.Server) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	if ipcServer != nil {
		ipcServer.Close()
	}
	icon.Close()
	os.Exit(0)
}

func printStartupMessage() {
	log.Println("spotty-tray started (XEmbed)")
	log.Println("  Left click:    Toggle window / Launch Spotify")
	log.Println("  Middle click:  Play/Pause")
	log.Println("  Right click:   Menu (dmenu/rofi)")
	log.Println("  Scroll up:     Next track")
	log.Println("  Scroll down:   Previous track")
	log.Println("")
	log.Println("CLI commands (talk to this instance):")
	log.Println("  spotty-tray --menu           Show menu")
	log.Println("  spotty-tray --cmd toggle     Play/Pause")
	log.Println("  spotty-tray --cmd next       Next track")
	log.Println("  spotty-tray --cmd prev       Previous track")
	log.Println("  spotty-tray --cmd status     Show current track")
}

