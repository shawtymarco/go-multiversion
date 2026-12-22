// Frozen protocol-2225 wire from gophertunnel 9a1b0b460a14a052c8900ba929db14c700f352e0 (MIT),
// the last native 1.26.60 commit before Sandertv/gophertunnel#563.
package v1_26_60

import (
	"strings"

	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"github.com/shawtymarco/go-multiversion/internal/packetio"
)

func marshalStartGame(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.StartGame)
	io.ActorUniqueID(&pk.EntityUniqueID)
	io.ActorRuntimeID(&pk.EntityRuntimeID)
	io.Varint32(&pk.PlayerGameMode)
	io.Vec3(&pk.PlayerPosition)
	io.Float32(&pk.Pitch)
	io.Float32(&pk.Yaw)
	io.Int64(&pk.WorldSeed)
	io.Int16(&pk.SpawnBiomeType)
	io.String(&pk.UserDefinedBiomeName)
	io.Varint32(&pk.Dimension)
	io.Varint32(&pk.Generator)
	io.Varint32(&pk.WorldGameMode)
	io.Bool(&pk.Hardcore)
	io.Varint32(&pk.Difficulty)
	io.BlockPos(&pk.WorldSpawn)
	io.Bool(&pk.AchievementsDisabled)
	io.Varint32(&pk.EditorWorldType)
	io.Bool(&pk.CreatedInEditor)
	io.Bool(&pk.ExportedFromEditor)
	io.Int8(&pk.EditorLevelMigrationVersion)
	io.Varint32(&pk.DayCycleLockTime)
	io.Varuint32(&pk.EducationEditionOffer)
	io.Bool(&pk.EducationFeaturesEnabled)
	io.String(&pk.EducationProductID)
	io.Float32(&pk.RainLevel)
	io.Float32(&pk.LightningLevel)
	io.Bool(&pk.ConfirmedPlatformLockedContent)
	io.Bool(&pk.MultiPlayerGame)
	io.Bool(&pk.LANBroadcastEnabled)
	io.Varint32(&pk.XBLBroadcastMode)
	io.Varint32(&pk.PlatformBroadcastMode)
	io.Bool(&pk.CommandsEnabled)
	io.Bool(&pk.TexturePackRequired)
	protocol.FuncSlice(io, &pk.GameRules, io.GameRule)
	protocol.SliceUint32Length(io, &pk.Experiments)
	io.Bool(&pk.ExperimentsPreviouslyToggled)
	io.Bool(&pk.BonusChestEnabled)
	io.Bool(&pk.StartWithMapEnabled)
	io.Uint8(&pk.PlayerPermissions)
	io.Int32(&pk.ServerChunkTickRadius)
	io.Bool(&pk.HasLockedBehaviourPack)
	io.Bool(&pk.HasLockedTexturePack)
	io.Bool(&pk.FromLockedWorldTemplate)
	io.Bool(&pk.MSAGamerTagsOnly)
	io.Bool(&pk.FromWorldTemplate)
	io.Bool(&pk.WorldTemplateSettingsLocked)
	io.Bool(&pk.OnlySpawnV1Villagers)
	io.Bool(&pk.PersonaDisabled)
	io.Bool(&pk.CustomSkinsDisabled)
	io.Bool(&pk.EmoteChatMuted)
	io.String(&pk.BaseGameVersion)
	io.Int32(&pk.LimitedWorldWidth)
	io.Int32(&pk.LimitedWorldDepth)
	io.Bool(&pk.NewNether)
	protocol.Single(io, &pk.EducationSharedResourceURI)
	protocol.OptionalFunc(io, &pk.ForceExperimentalGameplay, io.Bool)
	io.Uint8(&pk.ChatRestrictionLevel)
	io.Bool(&pk.DisablePlayerInteractions)
	io.Varint32(&pk.ServerEditorConnectionPolicy)
	io.Bool(&pk.AllowAnonymousBlockDropsInEditorWorlds)
	io.String(&pk.LevelID)
	io.String(&pk.WorldName)
	io.String(&pk.TemplateContentIdentity)
	io.Bool(&pk.Trial)
	protocol.PlayerMoveSettings(io, &pk.PlayerMovementSettings)
	io.Int64(&pk.Time)
	io.Varint32(&pk.EnchantmentSeed)
	protocol.Slice(io, &pk.Blocks)
	io.String(&pk.MultiPlayerCorrelationID)
	io.Bool(&pk.ServerAuthoritativeInventory)
	io.String(&pk.GameVersion)
	io.NBT(&pk.PropertyData, nbt.NetworkLittleEndian)
	io.Uint64(&pk.ServerBlockStateChecksum)
	io.UUID(&pk.WorldTemplateID)
	io.Bool(&pk.ClientSideGeneration)
	io.Bool(&pk.UseBlockNetworkIDHashes)
	io.Bool(&pk.ServerAuthoritativeSound)
	packetio.ServerJoinInformation2225(io, &pk.ServerJoinInformation, reading)
	io.String(&pk.ServerID)
	io.String(&pk.ScenarioID)
	io.String(&pk.WorldID)
	io.String(&pk.OwnerID)
}

// marshalText omits the 2259 Queue flag of translation and popup messages.
func marshalText(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.Text)
	io.Bool(&pk.NeedsTranslation)

	var categoryType uint8
	switch pk.TextType {
	case packet.TextTypeRaw, packet.TextTypeTip, packet.TextTypeSystem, packet.TextTypeObjectWhisper, packet.TextTypeObjectAnnouncement, packet.TextTypeObject:
		categoryType = packet.TextCategoryMessageOnly
	case packet.TextTypeChat, packet.TextTypeWhisper, packet.TextTypeAnnouncement:
		categoryType = packet.TextCategoryAuthoredMessage
	default:
		categoryType = packet.TextCategoryMessageWithParameters
	}
	io.Uint8(&categoryType)
	io.Uint8(&pk.TextType)
	switch pk.TextType {
	case packet.TextTypeChat, packet.TextTypeWhisper, packet.TextTypeAnnouncement:
		io.String(&pk.SourceName)
		if len(pk.SourceName) > 256 {
			io.InvalidValue(pk.SourceName, "source name", "string too long")
		}
		io.String(&pk.Message)
	case packet.TextTypeRaw, packet.TextTypeTip, packet.TextTypeSystem, packet.TextTypeObject, packet.TextTypeObjectWhisper, packet.TextTypeObjectAnnouncement:
		io.String(&pk.Message)
	case packet.TextTypeTranslation, packet.TextTypePopup, packet.TextTypeJukeboxPopup:
		io.String(&pk.Message)
		protocol.FuncSlice(io, &pk.Parameters, io.String)
		if len(pk.Parameters) > 4 {
			io.InvalidValue(pk.Parameters, "parameters", "too many parameters")
		}
		if reading {
			pk.Queue = false
		}
	}

	if len(pk.Message) == 0 {
		io.InvalidValue(pk.Message, "message", "string cannot be empty")
	}
	if len(pk.Message) > 65536 {
		io.InvalidValue(pk.Message, "message", "string too long")
	}
	io.String(&pk.XUID)
	if len(pk.XUID) > 64 {
		io.InvalidValue(pk.XUID, "XUID", "string too long")
	}
	io.String(&pk.PlatformChatID)
	if len(pk.PlatformChatID) > 256 {
		io.InvalidValue(pk.PlatformChatID, "platform chat ID", "string too long")
	}
	protocol.OptionalFunc(io, &pk.FilteredMessage, io.String)
	if filteredMessage, ok := pk.FilteredMessage.Value(); ok && len(filteredMessage) > 65536 {
		io.InvalidValue(filteredMessage, "filtered message", "string too long")
	}
}

// marshalResourcePackStack writes the 2225 IncludeEditorPacks bool. It covers the
// core editor packs only; the 2259 annotation pack has no historical equivalent.
func marshalResourcePackStack(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.ResourcePackStack)
	io.Bool(&pk.TexturePackRequired)
	protocol.Slice(io, &pk.TexturePacks)
	io.String(&pk.BaseGameVersion)
	protocol.SliceUint32Length(io, &pk.Experiments)
	io.Bool(&pk.ExperimentsPreviouslyToggled)
	includeEditorPacks := pk.EditorPackTypes&packet.EditorPackTypeCore != 0
	io.Bool(&includeEditorPacks)
	if reading {
		pk.EditorPackTypes = packet.EditorPackTypeNone
		if includeEditorPacks {
			pk.EditorPackTypes = packet.EditorPackTypeCore
		}
	}
}

func marshalNetworkSettings(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.NetworkSettings)
	io.Uint16(&pk.CompressionThreshold)
	io.Uint16(&pk.CompressionAlgorithm)
	io.Bool(&pk.ClientThrottle)
	io.Uint8(&pk.ClientThrottleThreshold)
	io.Float32(&pk.ClientThrottleScalar)
	if reading {
		pk.SCTPRecoveryProfile = packet.SCTPRecoveryProfileDefault
	}
}

func marshalCommandBlockUpdate(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.CommandBlockUpdate)
	io.Bool(&pk.Block)
	if pk.Block {
		io.BlockPos(&pk.Position)
		io.Varuint32(&pk.Mode)
		io.Bool(&pk.NeedsRedstone)
		io.Bool(&pk.Conditional)
	} else {
		io.ActorRuntimeID(&pk.MinecartEntityRuntimeID)
	}
	io.String(&pk.Command)
	io.String(&pk.LastOutput)
	io.String(&pk.Name)
	io.String(&pk.FilteredName)
	io.Bool(&pk.ShouldTrackOutput)
	io.Uint32(&pk.TickDelay)
	io.Bool(&pk.ExecuteOnFirstTick)
	if reading {
		pk.LastOutputIsRawMessage = false
	}
}

// marshalCommandOutput omits the 2259 RawMessage of each output message.
func marshalCommandOutput(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.CommandOutput)
	protocol.CommandOriginData(io, &pk.CommandOrigin)
	commandOutputTypes.Marshal(io, &pk.OutputType)
	io.Uint32(&pk.SuccessCount)
	protocol.FuncIOSlice(io, &pk.OutputMessages, func(r protocol.IO, message *protocol.CommandOutputMessage) {
		r.String(&message.Message)
		r.Bool(&message.Success)
		protocol.FuncSlice(r, &message.Parameters, r.String)
		if reading {
			message.RawMessage = protocol.Optional[string]{}
		}
	})
	protocol.OptionalFunc(io, &pk.DataSet, io.String)
}

var commandOutputTypes = protocol.NewStringEnum[byte]("command output type", 0, packet.CommandOutputTypeDataSet+1, []string{
	packet.CommandOutputTypeNone:       "none",
	packet.CommandOutputTypeLastOutput: "lastoutput",
	packet.CommandOutputTypeSilent:     "silent",
	packet.CommandOutputTypeAllOutput:  "alloutput",
	packet.CommandOutputTypeDataSet:    "dataset",
})

func marshalTransfer(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.Transfer)
	io.String(&pk.Address)
	io.Uint16(&pk.Port)
	io.Bool(&pk.ReloadWorld)
	protocol.OptionalMarshaler(io, &pk.GatheringJoinInfo)
	if reading {
		pk.UIOptions = protocol.Optional[protocol.TransferUIOptions]{}
	}
}

func marshalPlaySound(io protocol.IO, raw packet.Packet, reading bool) {
	playSound(io, raw.(*packet.PlaySound), reading)
}

// playSound omits the 2259 start delay and entity attachment.
func playSound(io protocol.IO, pk *packet.PlaySound, reading bool) {
	io.String(&pk.SoundName)
	io.SoundPos(&pk.Position)
	io.Float32(&pk.Volume)
	io.Float32(&pk.Pitch)
	io.Varint32(&pk.LoopCount)
	io.Bool(&pk.BypassListenerRangeCheck)
	protocol.OptionalFunc(io, &pk.Handle, io.Uint64)
	protocol.OptionalFunc(io, &pk.PlaybackPositionSeconds, io.Float32)
	if reading {
		pk.StartDelaySeconds = protocol.Optional[float32]{}
		pk.AttachOptions = protocol.Optional[protocol.SoundAttachOptions]{}
	}
}

func marshalStructureBlockUpdate(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.StructureBlockUpdate)
	io.BlockPos(&pk.Position)
	io.String(&pk.StructureName)
	protocol.OptionalFunc(io, &pk.FilteredStructureName, io.String)
	io.String(&pk.DataField)
	io.Bool(&pk.IncludePlayers)
	io.Bool(&pk.ShowBoundingBox)
	io.Varint32(&pk.StructureBlockType)
	protocol.Single(io, &pk.Settings)
	io.Uint8(&pk.RedstoneSaveMode)
	io.Bool(&pk.ShouldTrigger)
	io.Bool(&pk.Waterlogged)
	if reading {
		pk.KeepStructureVoid = false
	}
}

// marshalClientBoundDataStore writes an empty 2225 update list. Native data-store
// content is dropped by packetconv.Pre12670 before it reaches this codec; the
// historical schema is consumed without being reinterpreted when read.
func marshalClientBoundDataStore(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.ClientBoundDataStore)
	if reading {
		consumeLegacyPayload(io)
		pk.Updates = nil
		return
	}
	var count uint32
	io.Varuint32(&count)
}

// marshalServerBoundDataStore consumes the 2225 data-store/property/path update.
// packetconv.Pre12670ToNative drops the decoded packet, since the 2259 variable
// schema cannot represent it. Writing is never valid for this target.
func marshalServerBoundDataStore(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.ServerBoundDataStore)
	if reading {
		consumeLegacyPayload(io)
		pk.Update = protocol.DataStoreUpdate{}
		return
	}
	io.InvalidValue(pk.Update.VariableName, "data store update", "not representable for protocol 2225")
}

func consumeLegacyPayload(io protocol.IO) {
	var payload []byte
	io.Bytes(&payload)
}

// marshalClientboundPlayAudioContent writes the 2225 "Music"/"Sound" names.
// ConcurrentMusic is new in 2259 and is presented as Music.
func marshalClientboundPlayAudioContent(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.ClientboundPlayAudioContent)
	io.String(&pk.SharedMetadata)
	io.String(&pk.PlaybackContent)
	playbackType := "Music"
	if pk.PlaybackType == protocol.AudioContentPlaybackTypeSound {
		playbackType = "Sound"
	}
	io.String(&playbackType)
	if reading {
		switch strings.ToLower(playbackType) {
		case "music":
			pk.PlaybackType = protocol.AudioContentPlaybackTypeMusic
		case "sound":
			pk.PlaybackType = protocol.AudioContentPlaybackTypeSound
		default:
			io.UnknownEnumOption(playbackType, "audio content playback type")
		}
	}
	playSound(io, &pk.Sound, reading)
}

func marshalAddActor(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.AddActor)
	io.ActorUniqueID(&pk.EntityUniqueID)
	io.ActorRuntimeID(&pk.EntityRuntimeID)
	io.String(&pk.EntityType)
	io.Vec3(&pk.Position)
	io.Vec3(&pk.Velocity)
	io.Float32(&pk.Pitch)
	io.Float32(&pk.Yaw)
	io.Float32(&pk.HeadYaw)
	io.Float32(&pk.BodyYaw)
	protocol.Slice(io, &pk.Attributes)
	io.EntityMetadata(&pk.EntityMetadata)
	protocol.Single(io, &pk.EntityProperties)
	protocol.Slice(io, &pk.EntityLinks)
	passengerOfBlock(io, &pk.PassengerOfBlock, reading)
}

func marshalAddPlayer(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.AddPlayer)
	io.UUID(&pk.UUID)
	io.String(&pk.Username)
	io.ActorRuntimeID(&pk.EntityRuntimeID)
	io.String(&pk.PlatformChatID)
	io.Vec3(&pk.Position)
	io.Vec3(&pk.Velocity)
	io.Float32(&pk.Pitch)
	io.Float32(&pk.Yaw)
	io.Float32(&pk.HeadYaw)
	io.ItemInstance(&pk.HeldItem)
	io.Varint32(&pk.GameType)
	io.EntityMetadata(&pk.EntityMetadata)
	protocol.Single(io, &pk.EntityProperties)
	protocol.Single(io, &pk.AbilityData)
	protocol.Slice(io, &pk.EntityLinks)
	passengerOfBlock(io, &pk.PassengerOfBlock, reading)
	io.String(&pk.DeviceID)
	io.Int32(&pk.BuildPlatform)
}

// passengerOfBlock omits the 2259 block type hash and pack UUID.
func passengerOfBlock(io protocol.IO, value *protocol.Optional[protocol.PassengerOfBlockData], reading bool) {
	protocol.OptionalFunc(io, value, func(data *protocol.PassengerOfBlockData) {
		io.BlockPos(&data.BlockPosition)
		io.Vec3(&data.Offset)
		io.Float32(&data.Rotation)
		io.Float32(&data.RotationLimit)
		io.Uint8(&data.EmoteType)
		if reading {
			data.BlockType = 0
			data.PackUUID = [16]byte{}
		}
	})
}

func marshalSetPassengerOfBlock(io protocol.IO, raw packet.Packet, reading bool) {
	pk := raw.(*packet.SetPassengerOfBlock)
	io.ActorUniqueID(&pk.PassengerUniqueID)
	passengerOfBlock(io, &pk.Data, reading)
}
