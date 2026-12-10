package server

import (
	"slices"
	"testing"

	"smidja.app/extensions/dead-links/internal/protocol"
)

func TestAddressesOfReadsEverySource(t *testing.T) {
	f := protocol.GivenFile{
		Ref:      1,
		Origin:   &protocol.Origin{Host: "cdn.example", Referrer: "https://example.com/page"},
		Sources:  &protocol.Sources{Origin: "https://example.com/saved", Posts: []protocol.Post{{Site: "s", URL: "https://example.com/post"}}},
		Sidecars: []protocol.Sidecar{{Name: "a.json", PostURL: "https://example.com/sidecar"}},
	}
	got := collect([]protocol.GivenFile{f}).addresses
	for _, want := range []string{"https://example.com/page", "https://example.com/saved", "https://example.com/post", "https://example.com/sidecar"} {
		if !slices.Contains(got, want) {
			t.Errorf("addresses %v lack %s", got, want)
		}
	}
	if slices.Contains(got, "cdn.example") {
		t.Errorf("a bare host is not an address: %v", got)
	}
}
