package multiversion_test

import (
	"bytes"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	multiversion "github.com/shawtymarco/go-multiversion"
	"testing"
)

func wireAdaptersPreview() []minecraft.Protocol {
	return []minecraft.Protocol{multiversion.V1_26_50(), multiversion.V1_26_45(), multiversion.V1_26_30(), multiversion.V1_26_20(), multiversion.V1_26_10(), multiversion.V1_26_0(), multiversion.V1_21_130(), multiversion.V1_21_110(), multiversion.V1_21_100(), multiversion.V1_21_50(), multiversion.V1_21_40(), multiversion.V1_18_10(), multiversion.V1_18_0(), multiversion.V1_16_100()}
}

func TestPreviewOnlyPacketExclusionAcrossHistoricalAdapters(t *testing.T) {
	// The 1.26.60 preview packets stay excluded from every pre-2225 adapter.
	if protocol.CurrentProtocol != 2259 {
		t.Fatal("wrong native protocol")
	}
	for _, adapter := range wireAdaptersPreview() {
		t.Run(adapter.Ver(), func(t *testing.T) {
			for _, listener := range []bool{true, false} {
				for id := range adapter.Packets(listener) {
					if id >= packet.IDClientboundMatchmakingState {
						t.Fatalf("preview ID %d in historical pool", id)
					}
				}
			}
			if packets := adapter.ConvertFromLatest(&packet.ClientboundMatchmakingState{}, nil); len(packets) != 0 {
				t.Fatal("preview matchmaking leaked into historical client")
			}
		})
	}
}

func TestDeprecatedStackActionsAcrossHistoricalAdapters(t *testing.T) {
	for _, adapter := range wireAdaptersPreview() {
		if adapter.ID() <= 486 {
			continue
		}
		t.Run(adapter.Ver(), func(t *testing.T) {
			request := &packet.ItemStackRequest{Requests: []protocol.ItemStackRequest{{RequestID: -1, Actions: []protocol.StackRequestAction{&protocol.CraftNonImplementedStackRequestAction{}, &protocol.CraftResultsDeprecatedStackRequestAction{TimesCrafted: 2}}}}}
			packets := adapter.ConvertFromLatest(request, nil)
			if len(packets) != 1 {
				t.Fatal("wire request unexpectedly dropped")
			}
			var payload bytes.Buffer
			packets[0].Marshal(adapter.NewWriter(&payload, 0))
			decoded := adapter.Packets(true)[packet.IDItemStackRequest]()
			decoded.Marshal(adapter.NewReader(&payload, 0, true))
			if payload.Len() != 0 {
				t.Fatalf("%d unread action bytes", payload.Len())
			}
			latest := adapter.ConvertToLatest(decoded, nil)
			if len(latest) != 1 {
				t.Fatal("decoded request unexpectedly dropped")
			}
			actions := latest[0].(*packet.ItemStackRequest).Requests[0].Actions
			if _, ok := actions[0].(*protocol.CraftNonImplementedStackRequestAction); !ok {
				t.Fatal("nonimplemented action changed into preview reserved action")
			}
			if _, ok := actions[1].(*protocol.CraftResultsDeprecatedStackRequestAction); !ok {
				t.Fatal("deprecated result action changed")
			}
		})
	}
}

func TestNative12670ContentExclusionAcrossHistoricalAdapters(t *testing.T) {
	for _, adapter := range append(wireAdaptersPreview(), multiversion.V1_26_60()) {
		t.Run(adapter.Ver(), func(t *testing.T) {
			for id, constructor := range packet.NewServerPool() {
				if id > packet.IDServerboundRegisterAudioContent && len(adapter.ConvertFromLatest(constructor(), nil)) != 0 {
					t.Fatalf("2259-only packet %d leaked", id)
				}
			}
			for _, pk := range []packet.Packet{&packet.ClientBoundDataStore{}, &packet.ServerBoundDataStore{}} {
				if len(adapter.ConvertFromLatest(pk, nil)) != 0 {
					t.Fatalf("%T leaked into a historical data-store schema", pk)
				}
			}
		})
	}
}

// Native 1.26.70 sends the vanilla 1.26.70 voxel shapes before StartGame. Their
// handles are not verified against older clients, so those keep the empty
// packet they received before 1.26.70.
func TestNative12670VoxelShapesStayEmptyForHistoricalClients(t *testing.T) {
	shapes := &packet.VoxelShapes{
		Shapes:           []protocol.VoxelShape{{XCoordinates: []float32{0, 1}, YCoordinates: []float32{0, 1}, ZCoordinates: []float32{0, 1}}},
		NameMap:          []protocol.VoxelShapeNameEntry{{Name: "minecraft:unit_cube", ID: 0}},
		CustomShapeCount: 1,
	}
	for _, adapter := range append(wireAdaptersPreview(), multiversion.V1_26_60()) {
		t.Run(adapter.Ver(), func(t *testing.T) {
			encode := func(pk packet.Packet) [][]byte {
				var out [][]byte
				for _, converted := range adapter.ConvertFromLatest(pk, nil) {
					if converted.ID() != packet.IDVoxelShapes {
						t.Fatalf("voxel shapes converted to packet %d", converted.ID())
					}
					var body bytes.Buffer
					converted.Marshal(adapter.NewWriter(&body, 0))
					out = append(out, body.Bytes())
				}
				return out
			}
			got, want := encode(shapes), encode(&packet.VoxelShapes{})
			if len(got) != len(want) || (len(got) == 1 && !bytes.Equal(got[0], want[0])) {
				t.Fatalf("native voxel shapes leaked: got %x, want %x", got, want)
			}
			if len(shapes.Shapes) != 1 || len(shapes.NameMap) != 1 || shapes.CustomShapeCount != 1 {
				t.Fatal("input voxel shapes mutated")
			}
		})
	}
}
