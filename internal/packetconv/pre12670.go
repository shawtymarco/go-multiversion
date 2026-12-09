package packetconv

import (
	"strings"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"github.com/shawtymarco/go-multiversion/internal/legacypk"
)

// Pre12670 removes native 1.26.70 (protocol 2259) content that no historical
// client can represent. It returns nil when the packet must be dropped and never
// mutates its input.
//
//   - Packets appended in 2259 after ServerboundRegisterAudioContent (Chat, music
//     playback, virtual containers) are dropped.
//   - Data-store packets are dropped: 2259 replaced the data-store/property/path
//     schema with flat variables, and no lossless mapping to the old schema exists.
//   - String attributes, new in 2259, are removed from attribute layer syncs.
//   - The new ice_caves biome definition is removed, keeping string indices intact.
//   - Voxel shapes are emptied: their 2259 handles are unverified on older clients,
//     which received an empty VoxelShapes packet before 2259.
func Pre12670(pk packet.Packet) packet.Packet {
	if pk.ID() > packet.IDServerboundRegisterAudioContent {
		return nil
	}
	switch current := pk.(type) {
	case *packet.ClientBoundDataStore, *packet.ServerBoundDataStore:
		return nil
	case *packet.ClientBoundAttributeLayerSync:
		return withoutStringAttributes(current)
	case *packet.BiomeDefinitionList:
		return withoutBiomes(current, "ice_caves")
	case *packet.VoxelShapes:
		if len(current.Shapes) != 0 || len(current.NameMap) != 0 || current.CustomShapeCount != 0 {
			return &packet.VoxelShapes{}
		}
	}
	return pk
}

// Pre12670ToNative adapts packets received from a historical peer to native 1.26.70
// semantics. It returns nil when the packet must be dropped and never mutates its input.
//
// Protocols 2168 to 2225 used input flag and player action index 38/64 for
// InternalUpdate; 2259 reassigned both to SwapOffhand, so the old meaning is
// removed instead of being reported as an offhand swap. Historical data-store
// updates cannot be expressed in the 2259 variable schema and are dropped, as
// are historical-only packets such as volume entities.
func Pre12670ToNative(pk packet.Packet) packet.Packet {
	if legacypk.Unsupported(pk) {
		return nil
	}
	switch current := pk.(type) {
	case *packet.ServerBoundDataStore, *packet.ClientBoundDataStore:
		return nil
	case *packet.PlayerAction:
		if current.ActionType == protocol.PlayerActionSwapOffhand {
			return nil
		}
	case *packet.PlayerAuthInput:
		return withoutInternalUpdate(current)
	}
	return pk
}

func withoutInternalUpdate(pk *packet.PlayerAuthInput) packet.Packet {
	flagged := pk.InputData.Len() > packet.InputFlagSwapOffhand && pk.InputData.Load(packet.InputFlagSwapOffhand)
	actions, hasActions := pk.BlockActions.Value()
	internalAction := false
	for _, action := range actions {
		if action.Action == protocol.PlayerActionSwapOffhand {
			internalAction = true
			break
		}
	}
	if !flagged && !internalAction {
		return pk
	}
	cloned := *pk
	if flagged {
		flags := protocol.NewInputFlags(pk.InputData.Len())
		for index := range pk.InputData.Len() {
			if index != packet.InputFlagSwapOffhand && pk.InputData.Load(index) {
				flags.Set(index)
			}
		}
		cloned.InputData = flags
	}
	if hasActions && internalAction {
		filtered := make([]protocol.PlayerBlockAction, 0, len(actions))
		for _, action := range actions {
			if action.Action != protocol.PlayerActionSwapOffhand {
				filtered = append(filtered, action)
			}
		}
		cloned.BlockActions = protocol.Option(filtered)
	}
	return &cloned
}

func withoutStringAttributes(pk *packet.ClientBoundAttributeLayerSync) packet.Packet {
	if !hasStringAttribute(pk) {
		return pk
	}
	cloned := *pk
	cloned.EnvironmentAttributes = filterEnvironment(pk.EnvironmentAttributes)
	if pk.Layers != nil {
		cloned.Layers = make([]protocol.AttributeLayerData, len(pk.Layers))
		for index, layer := range pk.Layers {
			cloned.Layers[index] = layer
			cloned.Layers[index].EnvironmentAttributes = filterEnvironment(layer.EnvironmentAttributes)
		}
	}
	return &cloned
}

func hasStringAttribute(pk *packet.ClientBoundAttributeLayerSync) bool {
	for _, value := range pk.EnvironmentAttributes {
		if stringEnvironment(value) {
			return true
		}
	}
	for _, layer := range pk.Layers {
		for _, value := range layer.EnvironmentAttributes {
			if stringEnvironment(value) {
				return true
			}
		}
	}
	return false
}

func filterEnvironment(values []protocol.EnvironmentAttributeData) []protocol.EnvironmentAttributeData {
	if values == nil {
		return nil
	}
	filtered := make([]protocol.EnvironmentAttributeData, 0, len(values))
	for _, value := range values {
		if !stringEnvironment(value) {
			filtered = append(filtered, value)
		}
	}
	return filtered
}

func stringEnvironment(value protocol.EnvironmentAttributeData) bool {
	switch value.PayloadType {
	case protocol.EnvironmentAttributePayloadTypeConstant:
		return value.Attribute.Type == protocol.AttributeDataTypeString
	case protocol.EnvironmentAttributePayloadTypeTransition, protocol.EnvironmentAttributePayloadTypeNoiseTransition:
		return value.FromAttribute.Type == protocol.AttributeDataTypeString || value.ToAttribute.Type == protocol.AttributeDataTypeString
	}
	return false
}

func withoutBiomes(pk *packet.BiomeDefinitionList, names ...string) packet.Packet {
	drop := func(entry protocol.BiomeDefinition) bool {
		if int(entry.NameIndex) >= len(pk.StringList) {
			return false
		}
		name := strings.TrimPrefix(pk.StringList[entry.NameIndex], "minecraft:")
		for _, candidate := range names {
			if name == candidate {
				return true
			}
		}
		return false
	}
	found := false
	for _, entry := range pk.BiomeDefinitions {
		if drop(entry) {
			found = true
			break
		}
	}
	if !found {
		return pk
	}
	cloned := *pk
	cloned.BiomeDefinitions = make([]protocol.BiomeDefinition, 0, len(pk.BiomeDefinitions))
	for _, entry := range pk.BiomeDefinitions {
		if !drop(entry) {
			cloned.BiomeDefinitions = append(cloned.BiomeDefinitions, entry)
		}
	}
	return &cloned
}

// Pre12670ToNativeAll applies Pre12670ToNative to every converted packet.
// The slice is owned by the caller's conversion; dropped packets are removed in place.
func Pre12670ToNativeAll(packets []packet.Packet) []packet.Packet {
	kept := packets[:0]
	for _, pk := range packets {
		if native := Pre12670ToNative(pk); native != nil {
			kept = append(kept, native)
		}
	}
	return kept
}
