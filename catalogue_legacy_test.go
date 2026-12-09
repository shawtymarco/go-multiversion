//go:build !upstreamtransport

package multiversion_test

import (
	"slices"
	"testing"
)

// The root module replaces gophertunnel with the transport fork, so the default
// build advertises the Login-first families as well.
func TestDefaultCatalogueAdvertisesLegacyTransport(t *testing.T) {
	all := effectsProtocols(t)
	if len(all) != 16 {
		t.Fatalf("got %d adapters, want 13 modern and 3 legacy families", len(all))
	}
	ids := make([]int32, 0, len(all))
	for _, p := range all {
		ids = append(ids, p.ID())
	}
	for _, id := range []int32{419, 475, 486} {
		if !slices.Contains(ids, id) {
			t.Fatalf("legacy protocol %d not advertised: %v", id, ids)
		}
	}
}
