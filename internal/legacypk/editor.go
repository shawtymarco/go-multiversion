package legacypk

import (
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// EditorNetwork is the editor-mode packet layout used before protocol 944
// (1.26.10): an NBT compound payload instead of the native named variant.
// Frozen from gophertunnel ba4f754^ (MIT). Neither payload converts losslessly
// to the other, so historical peers exchange it with nobody: the adapters drop
// it in both directions.
type EditorNetwork struct {
	RouteToManager bool
	Payload        map[string]any
}

func (*EditorNetwork) ID() uint32 { return packet.IDEditorNetwork }

func (pk *EditorNetwork) Marshal(io protocol.IO) {
	io.Bool(&pk.RouteToManager)
	io.NBT(&pk.Payload, nbt.NetworkLittleEndian)
}

// WithNBTEditorNetwork replaces the native EditorNetwork codec in a pool for a
// protocol older than 944. The pool is modified in place and returned.
func WithNBTEditorNetwork(pool packet.Pool) packet.Pool {
	if _, ok := pool[packet.IDEditorNetwork]; ok {
		pool[packet.IDEditorNetwork] = func() packet.Packet { return &EditorNetwork{} }
	}
	return pool
}
