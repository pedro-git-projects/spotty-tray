package xembed

import (
	"fmt"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// Opcodes for the system tray protocol.
const (
	OpcodeRequestDock   = 0
	OpcodeBeginMessage  = 1
	OpcodeCancelMessage = 2
)

// Atoms holds the X11 atoms needed for XEmbed.
type Atoms struct {
	TraySelection xproto.Atom
	TrayOpcode    xproto.Atom
	TrayData      xproto.Atom
	XembedInfo    xproto.Atom
	Manager       xproto.Atom
}

// InternAtoms creates all the atoms needed for XEmbed.
func InternAtoms(conn *xgb.Conn) (*Atoms, error) {
	atoms := &Atoms{}

	atomDefs := []struct {
		name string
		dest *xproto.Atom
	}{
		{"_NET_SYSTEM_TRAY_S0", &atoms.TraySelection},
		{"_NET_SYSTEM_TRAY_OPCODE", &atoms.TrayOpcode},
		{"_NET_SYSTEM_TRAY_MESSAGE_DATA", &atoms.TrayData},
		{"_XEMBED_INFO", &atoms.XembedInfo},
		{"MANAGER", &atoms.Manager},
	}

	for _, def := range atomDefs {
		reply, err := xproto.InternAtom(conn, false, uint16(len(def.name)), def.name).Reply()
		if err != nil {
			return nil, fmt.Errorf("failed to intern atom %s: %w", def.name, err)
		}
		*def.dest = reply.Atom
	}

	return atoms, nil
}

// SetXEmbedInfo sets the _XEMBED_INFO property on a window.
func SetXEmbedInfo(conn *xgb.Conn, window xproto.Window, atom xproto.Atom) {
	info := []uint32{0, 1} // version 0, mapped
	xproto.ChangeProperty(
		conn,
		xproto.PropModeReplace,
		window,
		atom,
		atom,
		32,
		uint32(len(info)),
		Uint32SliceToBytes(info),
	)
}

// RequestDock sends a dock request to the system tray.
func RequestDock(conn *xgb.Conn, trayOwner, window xproto.Window, opcodeAtom xproto.Atom) error {
	event := xproto.ClientMessageEvent{
		Format: 32,
		Window: trayOwner,
		Type:   opcodeAtom,
		Data: xproto.ClientMessageDataUnionData32New([]uint32{
			uint32(xproto.TimeCurrentTime),
			OpcodeRequestDock,
			uint32(window),
			0,
			0,
		}),
	}

	return xproto.SendEventChecked(
		conn,
		false,
		trayOwner,
		xproto.EventMaskNoEvent,
		string(event.Bytes()),
	).Check()
}

// GetTrayOwner returns the owner window of the system tray.
func GetTrayOwner(conn *xgb.Conn, selectionAtom xproto.Atom) (xproto.Window, error) {
	reply, err := xproto.GetSelectionOwner(conn, selectionAtom).Reply()
	if err != nil {
		return 0, fmt.Errorf("failed to get tray selection owner: %w", err)
	}

	if reply.Owner == xproto.WindowNone {
		return 0, fmt.Errorf("no system tray found")
	}

	return reply.Owner, nil
}

// Uint32SliceToBytes converts a uint32 slice to bytes (little-endian).
func Uint32SliceToBytes(slice []uint32) []byte {
	b := make([]byte, len(slice)*4)
	for i, v := range slice {
		b[i*4+0] = byte(v)
		b[i*4+1] = byte(v >> 8)
		b[i*4+2] = byte(v >> 16)
		b[i*4+3] = byte(v >> 24)
	}
	return b
}
