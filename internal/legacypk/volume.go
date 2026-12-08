// Package legacypk holds packets that historical protocols still carry after
// the native gophertunnel model removed them. Layouts are frozen from gophertunnel
// 9a1b0b460a14a052c8900ba929db14c700f352e0 (MIT), the last 1.26.60 native commit.
package legacypk

import (
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

const (
	IDAddVolumeEntity    = 166
	IDRemoveVolumeEntity = 167
)

// AddVolumeEntity was removed from the native model in 1.26.70 (protocol 2259).
// Historical clients still decode it, but the native server can no longer send it.
type AddVolumeEntity struct {
	EntityRuntimeID    uint32
	EntityMetadata     map[string]any
	EncodingIdentifier string
	InstanceIdentifier string
	Bounds             [2]protocol.BlockPos
	Dimension          int32
	EngineVersion      string
}

func (*AddVolumeEntity) ID() uint32 { return IDAddVolumeEntity }

func (pk *AddVolumeEntity) Marshal(io protocol.IO) {
	io.ActorRuntimeIDVaruint32(&pk.EntityRuntimeID)
	io.NBT(&pk.EntityMetadata, nbt.NetworkLittleEndian)
	io.String(&pk.EncodingIdentifier)
	io.String(&pk.InstanceIdentifier)
	io.BlockPos(&pk.Bounds[0])
	io.BlockPos(&pk.Bounds[1])
	io.Varint32(&pk.Dimension)
	io.String(&pk.EngineVersion)
}

// RemoveVolumeEntity was removed from the native model in 1.26.70 (protocol 2259).
type RemoveVolumeEntity struct {
	EntityRuntimeID uint32
	Dimension       int32
}

func (*RemoveVolumeEntity) ID() uint32 { return IDRemoveVolumeEntity }

func (pk *RemoveVolumeEntity) Marshal(io protocol.IO) {
	io.ActorRuntimeIDVaruint32(&pk.EntityRuntimeID)
	io.Varint32(&pk.Dimension)
}

// NewServerPool returns the native server pool with the server-originating
// packets that historical protocols still define. Conversions to native drop
// them, since the native model has no equivalent.
func NewServerPool() packet.Pool {
	pool := packet.NewServerPool()
	pool[IDAddVolumeEntity] = func() packet.Packet { return &AddVolumeEntity{} }
	pool[IDRemoveVolumeEntity] = func() packet.Packet { return &RemoveVolumeEntity{} }
	return pool
}

// Unsupported reports whether pk is a historical-only packet without a native equivalent.
func Unsupported(pk packet.Packet) bool {
	switch pk.(type) {
	case *AddVolumeEntity, *RemoveVolumeEntity, *EditorNetwork:
		return true
	}
	return false
}
