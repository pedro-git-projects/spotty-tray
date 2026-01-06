package tray

import (
	"fmt"
	"log"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/pedro-git-projects/spotty-tray/src/config"
	"github.com/pedro-git-projects/spotty-tray/src/spotify"
	"github.com/pedro-git-projects/spotty-tray/src/xembed"
)

type Icon struct {
	conn   *xgb.Conn
	screen *xproto.ScreenInfo
	window xproto.Window
	gc     xproto.Gcontext
	atoms  *xembed.Atoms

	spotify *spotify.Controller
	menu    *Menu

	width  uint16
	height uint16

	iconData   []byte
	iconWidth  int
	iconHeight int
}

func New(ctrl *spotify.Controller, cfg *config.Config) (*Icon, error) {
	conn, err := xgb.NewConn()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to X server: %w", err)
	}

	setup := xproto.Setup(conn)
	screen := setup.DefaultScreen(conn)

	atoms, err := xembed.InternAtoms(conn)
	if err != nil {
		conn.Close()
		return nil, err
	}

	icon := &Icon{
		conn:    conn,
		screen:  screen,
		atoms:   atoms,
		spotify: ctrl,
		menu:    NewMenu(ctrl, cfg.Dmenu, cfg.Font),
		width:   22,
		height:  22,
	}

	if err := icon.createWindow(); err != nil {
		conn.Close()
		return nil, err
	}

	icon.loadIcon(cfg.IconPath)

	return icon, nil
}

func (i *Icon) createWindow() error {
	wid, err := xproto.NewWindowId(i.conn)
	if err != nil {
		return err
	}
	i.window = wid

	mask := uint32(xproto.CwBackPixel | xproto.CwEventMask)
	values := []uint32{
		i.screen.BlackPixel,
		xproto.EventMaskExposure |
			xproto.EventMaskButtonPress |
			xproto.EventMaskButtonRelease |
			xproto.EventMaskStructureNotify,
	}

	err = xproto.CreateWindowChecked(
		i.conn,
		i.screen.RootDepth,
		i.window,
		i.screen.Root,
		0, 0,
		i.width, i.height,
		0,
		xproto.WindowClassInputOutput,
		i.screen.RootVisual,
		mask,
		values,
	).Check()
	if err != nil {
		return fmt.Errorf("failed to create window: %w", err)
	}

	xembed.SetXEmbedInfo(i.conn, i.window, i.atoms.XembedInfo)

	gcid, err := xproto.NewGcontextId(i.conn)
	if err != nil {
		return err
	}
	i.gc = gcid

	xproto.CreateGC(i.conn, i.gc, xproto.Drawable(i.window), 0, nil)

	return nil
}

func (i *Icon) loadIcon(customPath string) {
	loader := NewIconLoader(customPath, int(i.width))

	data, w, h, err := loader.Load()
	if err != nil {
		log.Printf("Warning: %v", err)
		data, w, h = loader.CreateFallback()
	}

	i.iconData = data
	i.iconWidth = w
	i.iconHeight = h
}

// Dock docks the icon with the system tray.
func (i *Icon) Dock() error {
	owner, err := xembed.GetTrayOwner(i.conn, i.atoms.TraySelection)
	if err != nil {
		return err
	}

	return xembed.RequestDock(i.conn, owner, i.window, i.atoms.TrayOpcode)
}

func (i *Icon) Draw() {
	xproto.ClearArea(i.conn, false, i.window, 0, 0, i.width, i.height)

	if len(i.iconData) == 0 {
		return
	}

	pid, _ := xproto.NewPixmapId(i.conn)
	xproto.CreatePixmap(i.conn, i.screen.RootDepth, pid, xproto.Drawable(i.screen.Root), uint16(i.iconWidth), uint16(i.iconHeight))

	xproto.PutImage(
		i.conn,
		xproto.ImageFormatZPixmap,
		xproto.Drawable(pid),
		i.gc,
		uint16(i.iconWidth),
		uint16(i.iconHeight),
		0, 0,
		0,
		i.screen.RootDepth,
		i.iconData,
	)

	x := int16((int(i.width) - i.iconWidth) / 2)
	y := int16((int(i.height) - i.iconHeight) / 2)
	xproto.CopyArea(i.conn, xproto.Drawable(pid), xproto.Drawable(i.window), i.gc, 0, 0, x, y, uint16(i.iconWidth), uint16(i.iconHeight))

	xproto.FreePixmap(i.conn, pid)
}

// HandleEvent processes an X11 event.
func (i *Icon) HandleEvent(ev xgb.Event) {
	switch e := ev.(type) {
	case xproto.ExposeEvent:
		if e.Count == 0 {
			i.Draw()
		}

	case xproto.ButtonPressEvent:
		i.handleButtonPress(byte(e.Detail))

	case xproto.ConfigureNotifyEvent:
		i.width = e.Width
		i.height = e.Height
		i.Draw()
	}
}

func (i *Icon) handleButtonPress(button byte) {
	switch button {
	case 1: // Left click
		i.spotify.ToggleWindow()
	case 2: // Middle click
		i.spotify.PlayPause()
		time.Sleep(100 * time.Millisecond)
		i.spotify.Update()
	case 3: // Right click
		i.menu.Show()
	case 4: // Scroll up
		i.spotify.Next()
		time.Sleep(100 * time.Millisecond)
		i.spotify.Update()
	case 5: // Scroll down
		i.spotify.Previous()
		time.Sleep(100 * time.Millisecond)
		i.spotify.Update()
	}
}

// Run starts the X11 event loop.
func (i *Icon) Run() {
	for {
		ev, err := i.conn.WaitForEvent()
		if err != nil {
			log.Printf("X11 error: %v", err)
			continue
		}
		if ev == nil {
			break
		}
		i.HandleEvent(ev)
	}
}

func (i *Icon) Close() {
	i.conn.Close()
}

// HandleCommand processes a command string from IPC and returns a response.
func (i *Icon) HandleCommand(cmd string) string {
	switch cmd {
	case "toggle", "playpause":
		i.spotify.PlayPause()
		i.spotify.Update()
		return "ok"
	case "play":
		if _, status, _ := i.spotify.Status(); status != "Playing" {
			i.spotify.PlayPause()
		}
		i.spotify.Update()
		return "ok"
	case "pause":
		if _, status, _ := i.spotify.Status(); status == "Playing" {
			i.spotify.PlayPause()
		}
		i.spotify.Update()
		return "ok"
	case "next":
		i.spotify.Next()
		i.spotify.Update()
		return "ok"
	case "prev", "previous":
		i.spotify.Previous()
		i.spotify.Update()
		return "ok"
	case "show":
		i.spotify.Raise()
		return "ok"
	case "hide":
		i.spotify.ToggleWindow()
		return "ok"
	case "togglewindow":
		i.spotify.ToggleWindow()
		return "ok"
	case "quit", "stop":
		i.spotify.Quit()
		return "ok"
	case "menu":
		i.menu.Show()
		return "ok"
	case "status":
		running, status, track := i.spotify.Status()
		if !running {
			return "stopped"
		}
		return fmt.Sprintf("%s: %s", status, track)
	case "launch":
		i.spotify.Launch()
		return "ok"
	default:
		return "unknown command"
	}
}

