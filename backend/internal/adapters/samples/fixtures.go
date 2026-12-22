// Package samples selects local, synthetic files through a closed catalog.
package samples

import (
	"io"
	"io/fs"
	"net/netip"

	"github.com/sumce/MihomoWrt/backend/internal/application"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
	"github.com/sumce/MihomoWrt/backend/internal/subscription"
)

type Catalog struct{ FS fs.FS }

var files = map[string]string{"A/base": "A.yaml", "B/base": "B.yaml", "A/removed": "A-removed.yaml", "A/added": "A-added.yaml", "A/broken": "A-broken.yaml"}

func (Catalog) Supports(id domain.SourceID, variant string) bool {
	_, ok := files[string(id)+"/"+variant]
	return ok
}

func (c Catalog) Load(id domain.SourceID, variant string) ([]byte, error) {
	name, ok := files[string(id)+"/"+variant]
	if !ok {
		return nil, application.ErrMissing
	}
	file, err := c.FS.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, subscription.MaxBytes+1))
}

func (c Catalog) Initial() (application.Checkpoint, error) {
	s := application.Checkpoint{Format: 1, Revision: 1, Pool: domain.Pool{}, Locked: map[domain.TunnelID]bool{}}
	for _, id := range []domain.SourceID{"A", "B"} {
		raw, err := c.Load(id, "base")
		if err != nil {
			return s, err
		}
		nodes, err := subscription.Parse(id, raw)
		if err != nil {
			return s, err
		}
		s.Pool[id] = domain.Snapshot{Source: id, Version: 1, Nodes: nodes}
	}
	var first domain.Reference
	for _, n := range s.Pool["A"].Nodes {
		if n.Server == "hk-a.example.invalid" {
			first = domain.Ref(n)
		}
	}
	if first.ID == "" {
		return s, domain.ErrInvalid
	}
	makeTunnel := func(id domain.TunnelID, logical, device, address, filter string, sources ...domain.SourceID) domain.Tunnel {
		policy := domain.Policy{Binding: domain.Outbound, Selection: domain.Dynamic, Contains: filter}
		if filter == "" {
			policy = domain.Policy{Binding: domain.Outbound, Selection: domain.Fixed, Fixed: first}
		}
		return domain.Tunnel{ID: id, Logical: logical, Device: device, Addresses: []netip.Prefix{netip.MustParsePrefix(address)}, Sources: sources, Policy: policy}
	}
	s.Instances = []domain.Instance{
		{ID: "prod", Name: "生产实例", Controller: netip.MustParseAddrPort("127.0.0.1:19091"), WorkDir: "/var/run/mihomowrt/prod",
			Tunnels: []domain.Tunnel{
				makeTunnel("tun-hk", "WAN2", "mh-hk", "172.19.1.1/30", "", "A", "B"),
				makeTunnel("tun-jp", "WAN3", "mh-jp", "172.19.2.1/30", "东京", "A", "B"),
			},
			Rules: []domain.Rule{{Kind: "DOMAIN", Match: "api.example.com", Target: "REJECT"}, {Kind: "DOMAIN-SUFFIX", Match: "example.com", Target: "REJECT"}, {Kind: "MATCH", Target: "REJECT"}}},
		{ID: "lab", Name: "测试实例", Controller: netip.MustParseAddrPort("127.0.0.1:19092"), WorkDir: "/var/run/mihomowrt/lab",
			Tunnels: []domain.Tunnel{
				makeTunnel("tun-sg", "WAN4", "mh-sg", "172.19.3.1/30", "新加坡", "A"),
				makeTunnel("tun-kr", "WAN5", "mh-kr", "172.19.4.1/30", "首尔", "B"),
			}},
	}
	return s, nil
}
