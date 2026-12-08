package packetio

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// LegacyEditorPacks encodes the pre-2259 ResourcePackStack IncludeEditorPacks
// bool. It represents only the core editor packs; the 2259 annotation pack has
// no historical equivalent and is not requested.
func LegacyEditorPacks(io protocol.IO, editorPackTypes *uint8, reading bool) {
	include := *editorPackTypes&packet.EditorPackTypeCore != 0
	io.Bool(&include)
	if reading {
		*editorPackTypes = packet.EditorPackTypeNone
		if include {
			*editorPackTypes = packet.EditorPackTypeCore
		}
	}
}
