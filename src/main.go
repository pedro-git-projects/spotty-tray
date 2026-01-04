// spotify-tray is a system tray controller for Spotify on Linux.
//
// It uses the XEmbed protocol for the system tray and MPRIS D-Bus
// interface for controlling Spotify playback.
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/pedro-git-projects/spotty-tray/src/config"
	"github.com/pedro-git-projects/spotty-tray/src/spotify"
	"github.com/pedro-git-projects/spotty-tray/src/tray"
)

func main() {
	cfg := config.Parse()

	dbusConn, err := dbus.SessionBus()
	if err != nil {
		log.Fatalf("Failed to connect to D-Bus: %v", err)
	}
	defer dbusConn.Close()

	ctrl := spotify.NewController(dbusConn)

	if cfg.AutoLaunch && !ctrl.IsRunning() {
		log.Println("Spotify not running, launching...")
		ctrl.Launch()
	}

	icon, err := tray.New(ctrl, cfg.IconPath)
	if err != nil {
		log.Fatalf("Failed to create tray icon: %v", err)
	}
	defer icon.Close()

	if err := icon.Dock(); err != nil {
		log.Fatalf("Failed to dock with system tray: %v", err)
	}

	setupDBusSignals(dbusConn, ctrl)

	go periodicUpdate(ctrl)

	go handleShutdown(icon)

	printStartupMessage()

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

func handleShutdown(icon *tray.Icon) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	icon.Close()
	os.Exit(0)
}

func printStartupMessage() {
	log.Println("spotify-tray started (XEmbed)")
	log.Println("  Left click:    Toggle window / Launch Spotify")
	log.Println("  Middle click:  Play/Pause")
	log.Println("  Right click:   Menu (requires dmenu/rofi)")
	log.Println("  Scroll up:     Next track")
	log.Println("  Scroll down:   Previous track")
	log.Println("")
	log.Println("NOTE: Do NOT run snixembed with this - it will cause duplicate icons.")
	log.Println("      This program replaces Spotify's native tray icon.")
}
