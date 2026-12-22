// Package v1_26_60 freezes the outgoing native protocol 2225 wire against the
// stable 1.26.70 native wire model (2259), with direct registry mapping.
package v1_26_60

import (
	"github.com/shawtymarco/go-multiversion/internal/legacypk"
	"strings"

	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	v2225 "github.com/shawtymarco/go-multiversion/data/v2225"
	"github.com/shawtymarco/go-multiversion/internal/packetconv"
	"github.com/shawtymarco/go-multiversion/mapping"
)

const (
	ID      int32 = 2225
	Version       = "1.26.60"
)

type Protocol struct{ runtime *runtimeData }

type MappingReport struct {
	NativeBlocks, TargetBlocks int
	NativeItems, TargetItems   int
	BlockFallbacks             []mapping.BlockFallback
	ItemFallbacks              []mapping.ItemFallback
}

func New() minecraft.Protocol { return &Protocol{} }

func NewWithBlockRegistry(native mapping.BlockRegistry) (minecraft.Protocol, error) {
	return NewWithRegistries(native, nil)
}

func NewWithRegistries(native mapping.BlockRegistry, items []protocol.ItemEntry) (minecraft.Protocol, error) {
	runtime, err := newRuntimeData(native, items)
	if err != nil {
		return nil, err
	}
	return &Protocol{runtime: runtime}, nil
}

func (p Protocol) MapBlockRuntimeID(id uint32) (uint32, bool) {
	if p.runtime == nil {
		return 0, false
	}
	mapped, valid, _ := p.runtime.blocks.MapNative(id)
	return mapped, valid
}

func (p Protocol) MappingReport() MappingReport {
	if p.runtime == nil {
		return MappingReport{}
	}
	r := MappingReport{NativeBlocks: p.runtime.blocks.NativeCount(), TargetBlocks: p.runtime.blocks.TargetCount(), BlockFallbacks: p.runtime.blocks.Fallbacks()}
	if items := p.runtime.currentItemMapper(); items != nil {
		r.NativeItems, r.TargetItems, r.ItemFallbacks = items.NativeCount(), items.TargetCount(), items.Fallbacks()
	}
	return r
}

// MapBiomeRuntimeID downgrades biomes added by native 1.26.70 before chunk cache hashing.
func (Protocol) MapBiomeRuntimeID(id uint32) (uint32, bool) { return mapping.Pre12670Biome(id) }
func (Protocol) ID() int32                                  { return ID }
func (Protocol) Ver() string                                { return Version }

func (Protocol) NewReader(r minecraft.ByteReader, shieldID int32, limits bool) protocol.IO {
	return protocol.NewReader(r, shieldID, limits)
}
func (Protocol) NewWriter(w minecraft.ByteWriter, shieldID int32) protocol.IO {
	return protocol.NewWriter(w, shieldID)
}

func (Protocol) Packets(listener bool) packet.Pool {
	pool := legacypk.NewServerPool()
	if listener {
		pool = packet.NewClientPool()
	}
	for id, constructor := range pool {
		if id > packet.IDServerboundRegisterAudioContent {
			delete(pool, id)
			continue
		}
		pool[id] = func() packet.Packet { return WrapWirePacket(constructor()) }
	}
	return pool
}

func (p Protocol) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	native := packetconv.Pre12670ToNative(UnwrapWirePacket(pk))
	if native == nil {
		return nil
	}
	return p.convertGameplayToLatest(native, conn)
}

func (p Protocol) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if pk = packetconv.Pre12670(pk); pk == nil {
		return nil
	}
	if start, ok := pk.(*packet.StartGame); ok {
		copy := *start
		copy.GameVersion, copy.BaseGameVersion = Version, Version
		copy.UseBlockNetworkIDHashes = false
		if p.runtime != nil {
			definitions, err := v2225.BlockDefinitions()
			if err != nil {
				return nil
			}
			copy.Blocks = definitions
			for _, block := range start.Blocks {
				if !strings.HasPrefix(block.Name, "minecraft:") {
					copy.Blocks = append(copy.Blocks, block)
				}
			}
		}
		pk = &copy
	}
	mapped := p.convertGameplayFromLatest(pk, conn)
	for i := range mapped {
		mapped[i] = WrapWirePacket(mapped[i])
	}
	return mapped
}

type wireMarshal func(protocol.IO, packet.Packet, bool)
type wirePacket struct {
	inner   packet.Packet
	marshal wireMarshal
}

func (p *wirePacket) ID() uint32 { return p.inner.ID() }
func (p *wirePacket) Marshal(io protocol.IO) {
	_, reading := io.(interface{ SliceLength(uint32, uint32) })
	p.marshal(io, p.inner, reading)
}

// WrapWirePacket applies only the frozen 2225 wire differences. Older adapters
// chain their own wire deltas in front of it; their registry conversion stays direct.
func WrapWirePacket(pk packet.Packet) packet.Packet {
	var marshal wireMarshal
	switch pk.(type) {
	case *packet.StartGame:
		marshal = marshalStartGame
	case *packet.AddActor:
		marshal = marshalAddActor
	case *packet.AddPlayer:
		marshal = marshalAddPlayer
	case *packet.Text:
		marshal = marshalText
	case *packet.ResourcePackStack:
		marshal = marshalResourcePackStack
	case *packet.NetworkSettings:
		marshal = marshalNetworkSettings
	case *packet.CommandBlockUpdate:
		marshal = marshalCommandBlockUpdate
	case *packet.CommandOutput:
		marshal = marshalCommandOutput
	case *packet.Transfer:
		marshal = marshalTransfer
	case *packet.PlaySound:
		marshal = marshalPlaySound
	case *packet.StructureBlockUpdate:
		marshal = marshalStructureBlockUpdate
	case *packet.ClientBoundDataStore:
		marshal = marshalClientBoundDataStore
	case *packet.ServerBoundDataStore:
		marshal = marshalServerBoundDataStore
	case *packet.ClientboundPlayAudioContent:
		marshal = marshalClientboundPlayAudioContent
	case *packet.SetPassengerOfBlock:
		marshal = marshalSetPassengerOfBlock
	}
	if marshal == nil {
		return pk
	}
	return &wirePacket{pk, marshal}
}

func UnwrapWirePacket(pk packet.Packet) packet.Packet {
	if p, ok := pk.(*wirePacket); ok {
		return p.inner
	}
	return pk
}
