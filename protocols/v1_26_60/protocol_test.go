package v1_26_60

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"github.com/shawtymarco/go-multiversion/internal/legacypk"
)

// stableFixtures are the native 1.26.70 values of testdata/wire2225.json. That
// file was encoded by the 2225-native gophertunnel (shawtymarco/gophertunnel
// a75e5d2), independently of this adapter.
func stableFixtures() map[string]packet.Packet {
	return map[string]packet.Packet{
		"text":                 &packet.Text{TextType: packet.TextTypeChat, SourceName: "steve", Message: "hello", XUID: "123", PlatformChatID: "chat", FilteredMessage: protocol.Option("h****")},
		"resource_pack_stack":  &packet.ResourcePackStack{TexturePackRequired: true, TexturePacks: []protocol.StackResourcePack{}, BaseGameVersion: "*", Experiments: []protocol.ExperimentData{{Name: "exp", Enabled: true}}, ExperimentsPreviouslyToggled: true, EditorPackTypes: packet.EditorPackTypeCore},
		"network_settings":     &packet.NetworkSettings{CompressionThreshold: 256, CompressionAlgorithm: 1, ClientThrottle: true, ClientThrottleThreshold: 5, ClientThrottleScalar: 0.5},
		"command_block_update": &packet.CommandBlockUpdate{Block: true, Position: protocol.BlockPos{1, 2, 3}, Mode: 1, NeedsRedstone: true, Conditional: true, Command: "say hi", LastOutput: "out", Name: "name", FilteredName: "filtered", ShouldTrackOutput: true, TickDelay: 4, ExecuteOnFirstTick: true},
		"command_output": &packet.CommandOutput{
			CommandOrigin: protocol.CommandOrigin{Origin: protocol.CommandOriginPlayer, UUID: uuid.MustParse("11111111-2222-3333-4444-555555555555"), RequestID: "request"},
			OutputType:    packet.CommandOutputTypeAllOutput, SuccessCount: 1,
			OutputMessages: []protocol.CommandOutputMessage{{Success: true, Message: "commands.tp.success", Parameters: []string{"steve"}}},
			DataSet:        protocol.Option("data"),
		},
		"transfer":               &packet.Transfer{Address: "play.example", Port: 19132, ReloadWorld: true},
		"play_sound":             &packet.PlaySound{SoundName: "note.harp", Position: mgl32.Vec3{1, 2, 3}, Volume: 1, Pitch: 0.5, LoopCount: 2, BypassListenerRangeCheck: true, Handle: protocol.Option(uint64(9)), PlaybackPositionSeconds: protocol.Option(float32(1.5))},
		"structure_block_update": &packet.StructureBlockUpdate{Position: protocol.BlockPos{1, 2, 3}, StructureName: "structure", DataField: "data", IncludePlayers: true, ShowBoundingBox: true, StructureBlockType: 1, Settings: protocol.StructureSettings{PaletteName: "default", Size: protocol.BlockPos{4, 5, 6}, Integrity: 1, Seed: 7, Pivot: mgl32.Vec3{2, 2.5, 3}}, RedstoneSaveMode: 1, ShouldTrigger: true, Waterlogged: true},
		"play_audio_content":     &packet.ClientboundPlayAudioContent{SharedMetadata: "meta", PlaybackContent: "content", PlaybackType: protocol.AudioContentPlaybackTypeSound, Sound: packet.PlaySound{SoundName: "record.cat", Position: mgl32.Vec3{4, 5, 6}, Volume: 1, Pitch: 1, Handle: protocol.Option(uint64(3))}},
		"set_passenger_of_block": &packet.SetPassengerOfBlock{PassengerUniqueID: 5, Data: protocol.Option(protocol.PassengerOfBlockData{BlockPosition: protocol.BlockPos{1, 2, 3}, Offset: mgl32.Vec3{0.5, 1, 0.5}, Rotation: 90, RotationLimit: 180, EmoteType: 2})},
	}
}

// withNativeOnlyFields sets every 2259-only field, which the 2225 wire must not carry.
func withNativeOnlyFields(name string, pk packet.Packet) {
	switch pk := pk.(type) {
	case *packet.Text:
		pk.Queue = true
	case *packet.ResourcePackStack:
		pk.EditorPackTypes |= packet.EditorPackTypeAnnotation
	case *packet.NetworkSettings:
		pk.SCTPRecoveryProfile = 2
	case *packet.CommandBlockUpdate:
		pk.LastOutputIsRawMessage = true
	case *packet.CommandOutput:
		pk.OutputMessages[0].RawMessage = protocol.Option("raw")
	case *packet.Transfer:
		pk.UIOptions = protocol.Option(protocol.TransferUIOptions{})
	case *packet.PlaySound:
		pk.StartDelaySeconds = protocol.Option(float32(2))
		pk.AttachOptions = protocol.Option(protocol.SoundAttachOptions{EntityRuntimeID: 7})
	case *packet.StructureBlockUpdate:
		pk.KeepStructureVoid = true
	case *packet.ClientboundPlayAudioContent:
		pk.Sound.StartDelaySeconds = protocol.Option(float32(2))
	case *packet.SetPassengerOfBlock:
		data, _ := pk.Data.Value()
		data.BlockType, data.PackUUID = 77, uuid.MustParse("99999999-8888-7777-6666-555555555555")
		pk.Data = protocol.Option(data)
	default:
		panic("no native-only fields for " + name)
	}
}

func clientOriginated(id uint32) bool {
	return id == packet.IDCommandBlockUpdate || id == packet.IDStructureBlockUpdate
}

func TestFrozenWireOracles(t *testing.T) {
	data, err := os.ReadFile("testdata/wire2225.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		Name string
		ID   uint32
		Hex  string
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	if len(fixtures) != len(stableFixtures()) {
		t.Fatalf("fixture count %d, want %d", len(fixtures), len(stableFixtures()))
	}
	p := Protocol{}
	for _, fixture := range fixtures {
		t.Run(fixture.Name, func(t *testing.T) {
			want, err := hex.DecodeString(fixture.Hex)
			if err != nil {
				t.Fatal(err)
			}
			constructor, ok := p.Packets(clientOriginated(fixture.ID))[fixture.ID]
			if !ok {
				t.Fatalf("packet %d missing from pool", fixture.ID)
			}
			decoded := constructor()
			input := bytes.NewBuffer(want)
			decoded.Marshal(p.NewReader(input, 0, true))
			if input.Len() != 0 {
				t.Fatalf("%d unread bytes", input.Len())
			}
			if native := UnwrapWirePacket(decoded); !reflect.DeepEqual(native, stableFixtures()[fixture.Name]) {
				t.Fatalf("decoded %#v\nwant %#v", native, stableFixtures()[fixture.Name])
			}

			source := stableFixtures()[fixture.Name]
			withNativeOnlyFields(fixture.Name, source)
			before := stableFixtures()[fixture.Name]
			withNativeOnlyFields(fixture.Name, before)
			converted := p.ConvertFromLatest(source, nil)
			if len(converted) != 1 {
				t.Fatalf("conversion count = %d", len(converted))
			}
			var output bytes.Buffer
			converted[0].Marshal(p.NewWriter(&output, 0))
			if !bytes.Equal(output.Bytes(), want) {
				t.Fatalf("frozen bytes differ\ngot  %x\nwant %x", output.Bytes(), want)
			}
			if !reflect.DeepEqual(source, before) {
				t.Fatal("conversion or writing mutated native input")
			}
		})
	}
}

func TestProtocolIdentityAndPools(t *testing.T) {
	p := Protocol{}
	if p.ID() != 2225 || p.Ver() != "1.26.60" || protocol.CurrentProtocol != 2259 {
		t.Fatal("wrong native/target identity")
	}
	data, err := os.ReadFile("testdata/pools2225.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][]uint32
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	for name, listener := range map[string]bool{"server": false, "client": true} {
		var got []uint32
		for id := range p.Packets(listener) {
			got = append(got, id)
		}
		slices.Sort(got)
		if !slices.Equal(got, want[name]) {
			t.Fatalf("%s pool differs from the 2225 pool\ngot  %v\nwant %v", name, got, want[name])
		}
	}
}

func TestNativeOnlyContentIsDropped(t *testing.T) {
	p := Protocol{}
	for id, constructor := range packet.NewServerPool() {
		if id > packet.IDServerboundRegisterAudioContent && len(p.ConvertFromLatest(constructor(), nil)) != 0 {
			t.Fatalf("2259-only packet %d leaked", id)
		}
	}
	for _, pk := range []packet.Packet{&packet.ClientBoundDataStore{}, &packet.ServerBoundDataStore{}} {
		if len(p.ConvertFromLatest(pk, nil)) != 0 {
			t.Fatalf("%T leaked into the 2225 data-store schema", pk)
		}
	}

	str := protocol.AttributeData{Type: protocol.AttributeDataTypeString, StringValue: "minecraft:ice"}
	boolean := protocol.AttributeData{Type: protocol.AttributeDataTypeBool, BoolValue: true}
	layers := &packet.ClientBoundAttributeLayerSync{PayloadType: protocol.AttributeLayerPayloadTypeUpdateEnvironment, LayerName: "layer", EnvironmentAttributes: []protocol.EnvironmentAttributeData{
		{AttributeName: "sky", Attribute: str},
		{AttributeName: "fog", Attribute: boolean},
		{AttributeName: "fade", PayloadType: protocol.EnvironmentAttributePayloadTypeTransition, Attribute: boolean, FromAttribute: str, ToAttribute: boolean},
	}}
	converted := p.ConvertFromLatest(layers, nil)
	if len(converted) != 1 {
		t.Fatal("attribute layer sync dropped")
	}
	got := UnwrapWirePacket(converted[0]).(*packet.ClientBoundAttributeLayerSync).EnvironmentAttributes
	if len(got) != 1 || got[0].AttributeName != "fog" || len(layers.EnvironmentAttributes) != 3 {
		t.Fatalf("string attributes not removed without mutation: %+v", got)
	}

	biomes := &packet.BiomeDefinitionList{StringList: []string{"minecraft:plains", "ice_caves"}, BiomeDefinitions: []protocol.BiomeDefinition{{NameIndex: 0, BiomeID: 1}, {NameIndex: 1, BiomeID: 196}}}
	converted = p.ConvertFromLatest(biomes, nil)
	list := UnwrapWirePacket(converted[0]).(*packet.BiomeDefinitionList)
	if len(list.BiomeDefinitions) != 1 || list.BiomeDefinitions[0].BiomeID != 1 || len(list.StringList) != 2 || len(biomes.BiomeDefinitions) != 2 {
		t.Fatal("ice_caves definition not removed without mutation")
	}
	if id, ok := p.MapBiomeRuntimeID(196); !ok || id != 188 {
		t.Fatalf("ice_caves maps to %d, want dripstone_caves 188", id)
	}
	if id, ok := p.MapBiomeRuntimeID(195); !ok || id != 195 {
		t.Fatalf("dappled forest maps to %d, want 195 kept", id)
	}
}

func TestStartGameDropsManagedChatJoinInfo(t *testing.T) {
	p := Protocol{}
	info := protocol.ServerJoinInformation{PresenceInfo: protocol.Option(protocol.PresenceInfo{RichPresenceID: protocol.Option("lobby")}), ManagedChatJoinInfo: protocol.Option(protocol.ManagedChatJoinInfo{Enabled: true})}
	input := &packet.StartGame{GameVersion: "1.26.70", BaseGameVersion: "1.26.70", PropertyData: map[string]any{}, ServerJoinInformation: protocol.Option(info)}
	before := *input
	converted := p.ConvertFromLatest(input, nil)
	if len(converted) != 1 {
		t.Fatal("start game dropped")
	}
	var payload bytes.Buffer
	converted[0].Marshal(p.NewWriter(&payload, 0))
	decoded := p.Packets(false)[packet.IDStartGame]()
	decoded.Marshal(p.NewReader(&payload, 0, true))
	if payload.Len() != 0 {
		t.Fatalf("%d unread bytes", payload.Len())
	}
	start := UnwrapWirePacket(decoded).(*packet.StartGame)
	got, ok := start.ServerJoinInformation.Value()
	if !ok || start.GameVersion != Version || start.UseBlockNetworkIDHashes {
		t.Fatal("start game identity not frozen")
	}
	if _, ok := got.ManagedChatJoinInfo.Value(); ok {
		t.Fatal("managed chat join info leaked into 2225")
	}
	if presence, ok := got.PresenceInfo.Value(); !ok || presence.RichPresenceID != protocol.Option("lobby") {
		t.Fatal("presence info lost")
	}
	if !reflect.DeepEqual(*input, before) {
		t.Fatal("conversion or writing mutated native input")
	}
}

func TestHistoricalInputDropsInternalUpdate(t *testing.T) {
	p := Protocol{}
	flags := protocol.NewInputFlags(packet.InputFlagCount)
	flags.Set(packet.InputFlagSneaking)
	flags.Set(packet.InputFlagSwapOffhand)
	input := &packet.PlayerAuthInput{InputData: flags, BlockActions: protocol.Option([]protocol.PlayerBlockAction{
		{Action: protocol.PlayerActionSwapOffhand},
		{Action: protocol.PlayerActionStartBreak, BlockPos: protocol.BlockPos{1, 2, 3}},
	})}
	converted := p.ConvertToLatest(input, nil)
	if len(converted) != 1 {
		t.Fatal("auth input dropped")
	}
	got := converted[0].(*packet.PlayerAuthInput)
	actions, _ := got.BlockActions.Value()
	if got.InputData.Load(packet.InputFlagSwapOffhand) || !got.InputData.Load(packet.InputFlagSneaking) || len(actions) != 1 || actions[0].Action != protocol.PlayerActionStartBreak {
		t.Fatal("2225 InternalUpdate not removed")
	}
	if !input.InputData.Load(packet.InputFlagSwapOffhand) {
		t.Fatal("conversion mutated historical input")
	}
	if len(p.ConvertToLatest(&packet.PlayerAction{ActionType: protocol.PlayerActionSwapOffhand}, nil)) != 0 {
		t.Fatal("2225 InternalUpdate reported as offhand swap")
	}
	if len(p.ConvertToLatest(&legacypk.AddVolumeEntity{}, nil)) != 0 {
		t.Fatal("historical-only packet reached the native server")
	}
}
