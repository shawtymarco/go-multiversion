//go:build upstreamtransport

package multiversion_test

import "testing"

func TestUpstreamCatalogueDoesNotAdvertiseLegacyTransport(t *testing.T) {
	all := effectsProtocols(t)
	if len(all) != 13 {
		t.Fatalf("got %d adapters, want the 13 modern families", len(all))
	}
	for _, p := range all {
		if p.ID() < 748 {
			t.Fatalf("unsupported transport protocol %d advertised", p.ID())
		}
	}
}
