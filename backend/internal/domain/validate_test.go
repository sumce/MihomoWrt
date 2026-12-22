package domain_test

import (
	"errors"
	"net/netip"
	"os"
	"testing"

	"github.com/sumce/MihomoWrt/backend/internal/adapters/samples"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
)

func TestHostResourceOwnership(t *testing.T) {
	for _, tc := range []struct {
		resource string
		change   func(*domain.Instance, *domain.Instance)
	}{
		{"device", func(a, b *domain.Instance) { b.Tunnels[1].Device = a.Tunnels[0].Device }},
		{"logical", func(a, b *domain.Instance) { b.Tunnels[1].Logical = a.Tunnels[0].Logical }},
		{"address", func(a, b *domain.Instance) {
			b.Tunnels[1].Addresses = []netip.Prefix{netip.MustParsePrefix("172.19.1.129/24")}
		}},
		{"controller", func(a, b *domain.Instance) {
			b.Controller = netip.AddrPortFrom(netip.IPv4Unspecified(), a.Controller.Port())
		}},
		{"directory", func(a, b *domain.Instance) { b.WorkDir = a.WorkDir + "/data" }},
	} {
		t.Run(tc.resource, func(t *testing.T) {
			s, err := (samples.Catalog{FS: os.DirFS("../../../tests/fixtures")}).Initial()
			if err != nil {
				t.Fatal(err)
			}
			tc.change(&s.Instances[0], &s.Instances[1])
			var conflict *domain.Conflict
			if !errors.As(domain.ValidateHost(s.Instances, s.Pool), &conflict) || conflict.Resource != tc.resource || conflict.Owner == conflict.Other {
				t.Fatalf("missing owner diagnostics: %+v", conflict)
			}
		})
	}
}
