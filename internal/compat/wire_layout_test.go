package compat

import (
	"bytes"
	"encoding/hex"
	"slices"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// cachedCatalogue avoids rebuilding every mapping table for each test here.
var cachedCatalogue []minecraft.Protocol

// adapters returns the catalogue entries with the passed protocol IDs.
func adapters(t *testing.T, ids ...int32) []minecraft.Protocol {
	t.Helper()
	var out []minecraft.Protocol
	if cachedCatalogue == nil {
		cachedCatalogue = catalogue(t)
	}
	for _, p := range cachedCatalogue {
		if slices.Contains(ids, p.ID()) {
			out = append(out, p)
		}
	}
	if len(out) != len(ids) {
		t.Fatalf("found %d of the adapters %v", len(out), ids)
	}
	return out
}

func encodeClientbound(t *testing.T, p minecraft.Protocol, pk packet.Packet) []byte {
	t.Helper()
	converted := p.ConvertFromLatest(pk, nil)
	if len(converted) != 1 {
		t.Fatalf("protocol %d converted %T into %d packets", p.ID(), pk, len(converted))
	}
	var buf bytes.Buffer
	converted[0].Marshal(p.NewWriter(&buf, 0))
	return buf.Bytes()
}

func decodeServerbound(t *testing.T, p minecraft.Protocol, id uint32, payload []byte) packet.Packet {
	t.Helper()
	pk := p.Packets(true)[id]()
	buf := bytes.NewBuffer(payload)
	pk.Marshal(p.NewReader(buf, 0, true))
	if buf.Len() != 0 {
		t.Fatalf("protocol %d left %d bytes of packet %d unread", p.ID(), buf.Len(), id)
	}
	converted := p.ConvertToLatest(pk, nil)
	if len(converted) != 1 {
		t.Fatalf("protocol %d converted packet %d into %d packets", p.ID(), id, len(converted))
	}
	return converted[0]
}

// TestHistoricalWireLayouts pins fields that the historical gophertunnel commits
// encoded differently from the game. The expected bytes follow Mojang's
// bedrock-protocol-docs for r/21_u4 (748) and r/21_u5 (766), which agree with
// NetherGamesMC/BedrockProtocol.
func TestHistoricalWireLayouts(t *testing.T) {
	all := []int32{748, 766, 827, 844, 898, 924, 944, 975, 1001}
	early := []int32{748, 766}
	compound, err := nbt.MarshalEncoding(map[string]any{}, nbt.NetworkLittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name      string
		protocols []int32
		pk        packet.Packet
		want      string
	}{
		{"hurt armour slots are an unsigned varint64", all, &packet.HurtArmour{Cause: 1, Damage: 2, ArmourSlots: 5}, "020405"},
		{"inventory options are varints", early, &packet.SetPlayerInventoryOptions{LeftInventoryTab: 1, RightInventoryTab: 2, Filtering: true, InventoryLayout: 1, CraftingLayout: 2}, "0204010204"},
		{"agent action is a fixed int32", early, &packet.AgentAction{Identifier: "a", Action: 3, Response: []byte("{}")}, "016103000000027b7d"},
		{"mob property actor is a varint64", early, &packet.ChangeMobProperty{EntityUniqueID: 3, Property: "p", BoolValue: true, IntValue: 1}, "060170010002" + "00000000"},
		{"jigsaw data is a bare compound", early, &packet.JigsawStructureData{StructureData: map[string]any{}}, hex.EncodeToString(compound)},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, p := range adapters(t, test.protocols...) {
				if got := hex.EncodeToString(encodeClientbound(t, p, test.pk)); got != test.want {
					t.Errorf("protocol %d: got %s, want %s", p.ID(), got, test.want)
				}
			}
		})
	}
}

// TestInputFlagsProtocol748 covers the flags after DownRight. Protocol 748
// already has StartUsingItem at 53, so no later flag is shifted.
func TestInputFlagsProtocol748(t *testing.T) {
	p := adapters(t, 748)[0]
	for flag := 0; flag <= packet.InputFlagStopSpinAttack; flag++ {
		switch flag {
		case packet.InputFlagPerformItemInteraction, packet.InputFlagPerformBlockActions,
			packet.InputFlagPerformItemStackRequest, packet.InputFlagClientPredictedVehicle:
			// These add conditional fields to the payload.
			continue
		}
		var buf bytes.Buffer
		w := protocol.NewWriter(&buf, 0)
		floats := func(n int) {
			for range n {
				value := float32(0)
				w.Float32(&value)
			}
		}
		floats(8)
		bits, zero, tick := uint64(1)<<flag, uint32(0), uint64(0)
		w.Varuint64(&bits)
		w.Varuint32(&zero)
		w.Varuint32(&zero)
		w.Varuint32(&zero)
		floats(2)
		w.Varuint64(&tick)
		floats(3 + 2 + 3)
		got := decodeServerbound(t, p, packet.IDPlayerAuthInput, buf.Bytes()).(*packet.PlayerAuthInput)
		for index := range got.InputData.Len() {
			if got.InputData.Load(index) != (index == flag) {
				t.Errorf("wire flag %d: native flag %d is %v", flag, index, got.InputData.Load(index))
			}
		}
	}
}

func TestStartGameExperimentalGameplayOverride(t *testing.T) {
	for _, p := range adapters(t, 748, 766, 827, 844, 898, 924, 944, 975, 1001) {
		for _, want := range []protocol.Optional[bool]{{}, protocol.Option(false), protocol.Option(true)} {
			payload := encodeClientbound(t, p, &packet.StartGame{ForceExperimentalGameplay: want, WorldName: "world", Time: 7})
			pk := p.Packets(false)[packet.IDStartGame]()
			buf := bytes.NewBuffer(payload)
			pk.Marshal(p.NewReader(buf, 0, false))
			got := p.ConvertToLatest(pk, nil)[0].(*packet.StartGame)
			if buf.Len() != 0 || got.ForceExperimentalGameplay != want || got.WorldName != "world" || got.Time != 7 {
				t.Errorf("protocol %d: override %v became %v, world %q, time %d, %d bytes unread", p.ID(), want, got.ForceExperimentalGameplay, got.WorldName, got.Time, buf.Len())
			}
		}
	}
}

// TestStartGameMovementMode checks the authority mode that 1.21.90 removed. A
// client only applies CorrectPlayerMovePrediction in mode 2, which is the only
// behaviour of every newer client.
func TestStartGameMovementMode(t *testing.T) {
	for _, p := range adapters(t, 748, 766) {
		payload := encodeClientbound(t, p, &packet.StartGame{
			WorldName: "movement-world", TemplateContentIdentity: "template",
			PlayerMovementSettings: protocol.PlayerMovementSettings{RewindHistorySize: 100, ServerAuthoritativeBlockBreaking: true},
		})
		// Template, trial, mode, rewind history, block breaking.
		want := append([]byte("\x0emovement-world\x08template"), 0, 4, 0xc8, 1, 1)
		if !bytes.Contains(payload, want) {
			t.Errorf("protocol %d does not advertise server authoritative movement with rewind", p.ID())
		}
	}
}

func TestCommandFloatArgument(t *testing.T) {
	const float = protocol.CommandArgValid | 3
	for _, p := range adapters(t, 748, 766, 827, 844, 898, 924, 944, 975, 1001) {
		payload := encodeClientbound(t, p, &packet.AvailableCommands{Commands: []protocol.Command{{
			Name: "speed", Overloads: []protocol.CommandOverload{{Parameters: []protocol.CommandParameter{{
				Name: "value", Type: protocol.CommandArgValid | protocol.CommandArgTypeFloat,
			}}}},
		}}})
		if want := []byte("\x05value\x03\x00\x10\x00"); !bytes.Contains(payload, want) {
			t.Errorf("protocol %d does not encode a float argument as %#x", p.ID(), float)
		}
	}
}

// TestNoteInstrumentNumbering covers the instruments 1.21.50 renumbered: bell
// and flute swapped places, as did chimes and guitar.
func TestNoteInstrumentNumbering(t *testing.T) {
	old := map[int32]int32{4: 4, 5: 6, 6: 5, 7: 8, 8: 7, 9: 9}
	for _, p := range adapters(t, 419, 475, 486, 748, 766) {
		for instrument, want := range old {
			if p.ID() >= 766 {
				want = instrument
			}
			source := &packet.LevelSoundEvent{SoundType: packet.SoundEventNote, ExtraData: instrument<<8 | 12}
			target := p.ConvertFromLatest(source, nil)
			if len(target) != 1 || source.ExtraData != instrument<<8|12 {
				t.Fatalf("protocol %d: note became %d packets, source data %d", p.ID(), len(target), source.ExtraData)
			}
			var buf bytes.Buffer
			target[0].Marshal(p.NewWriter(&buf, 0))
			decoded := p.Packets(false)[target[0].ID()]()
			decoded.Marshal(p.NewReader(bytes.NewReader(buf.Bytes()), 0, false))
			// Sound ID (one byte: 81), then the position, then the note data.
			var data int32
			if err := protocol.Varint32(bytes.NewReader(buf.Bytes()[13:]), &data); err != nil {
				t.Fatal(err)
			}
			if data != want<<8|12 {
				t.Errorf("protocol %d: instrument %d sent as %d, want %d", p.ID(), instrument, data>>8, want)
			}
			if back := p.ConvertToLatest(decoded, nil)[0].(*packet.LevelSoundEvent); back.ExtraData != source.ExtraData {
				t.Errorf("protocol %d: instrument %d came back as %d", p.ID(), instrument, back.ExtraData>>8)
			}
		}
	}
}

func TestSoundEventsProtocol748And766(t *testing.T) {
	sound := func(id uint32) []byte {
		var buf bytes.Buffer
		_ = protocol.WriteVaruint32(&buf, id)
		return append(buf.Bytes(), make([]byte, 12+1+1+1+1)...)
	}
	for _, p := range adapters(t, 748, 766) {
		want := map[uint32]string{533: packet.SoundEventBundleInsertFailed}
		if p.ID() == 766 {
			want[532], want[534], want[545] = packet.SoundEventImitateCreaking, packet.SoundEventSpongeAbsorb, packet.SoundEventCloseLong
		}
		for id, name := range want {
			got := decodeServerbound(t, p, packet.IDLevelSoundEvent, sound(id)).(*packet.LevelSoundEvent)
			if got.SoundType != name {
				t.Errorf("protocol %d: sound %d decoded as %q, want %q", p.ID(), id, got.SoundType, name)
			}
		}
	}
}

// TestPassengerOfBlockProtocol2225 checks that actors riding a block omit the
// block type hash and pack UUID added in 1.26.70, as SetPassengerOfBlock does.
func TestPassengerOfBlockProtocol2225(t *testing.T) {
	p := adapters(t, 2225)[0]
	data := protocol.Option(protocol.PassengerOfBlockData{BlockPosition: protocol.BlockPos{1, 2, 3}, Offset: mgl32.Vec3{4, 5, 6}, Rotation: 7, RotationLimit: 8, EmoteType: 1, BlockType: 0x1122334455667788})
	size := func(pk packet.Packet) int { return len(encodeClientbound(t, p, pk)) }
	// Block position, offset, rotation, rotation limit and emote type.
	const want = 3 + 12 + 4 + 4 + 1
	if got := size(&packet.AddActor{PassengerOfBlock: data}) - size(&packet.AddActor{}); got != want {
		t.Errorf("AddActor passenger data is %d bytes, want %d", got, want)
	}
	if got := size(&packet.AddPlayer{PassengerOfBlock: data, DeviceID: "d"}) - size(&packet.AddPlayer{DeviceID: "d"}); got != want {
		t.Errorf("AddPlayer passenger data is %d bytes, want %d", got, want)
	}
	for _, source := range []packet.Packet{&packet.AddActor{PassengerOfBlock: data}, &packet.AddPlayer{PassengerOfBlock: data, DeviceID: "d"}} {
		pk := p.Packets(false)[source.ID()]()
		buf := bytes.NewBuffer(encodeClientbound(t, p, source))
		pk.Marshal(p.NewReader(buf, 0, false))
		if buf.Len() != 0 {
			t.Errorf("%T left %d bytes unread", source, buf.Len())
		}
	}
}

// TestBlockStatesWithoutHistoricalVariant checks that a state newer than the
// target keeps its block instead of becoming air.
func TestBlockStatesWithoutHistoricalVariant(t *testing.T) {
	blocks, _ := fixture(t)
	for _, p := range adapters(t, 748, 766, 827) {
		send := func(id uint32) string {
			return string(encodeClientbound(t, p, &packet.UpdateBlock{NewBlockRuntimeID: id}))
		}
		air := send(blocks.AirRuntimeID())
		for id, state := range blocks {
			covered := state.Name == "minecraft:lightning_rod" || (p.ID() >= 766 && state.Name == "minecraft:creaking_heart")
			if covered && send(uint32(id)) == air {
				t.Errorf("protocol %d: %s%v became air", p.ID(), state.Name, state.Properties)
			}
		}
	}
}
