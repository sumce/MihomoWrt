// Package compiler builds a deterministic, restricted plan. It never touches a device.
package compiler

import (
	"net/netip"
	"slices"

	"github.com/sumce/MihomoWrt/backend/internal/domain"
)

type Plan struct {
	Instance domain.InstanceID
	Exits    []Exit
	Rules    []domain.Rule
}

type Exit struct {
	ID        domain.TunnelID
	Device    string
	Addresses []netip.Prefix
	Reject    bool
	Targets   []Target
}

// Display names are excluded from the effective configuration. IDs are unique
// even when A and B have the same name. This is not a complete Mihomo config.
type Target struct {
	Alias  string
	Server string
	Port   uint16
	UDP    bool
}

// Equal compares effective values without reflecting over internal netip state.
func (e Exit) Equal(other Exit) bool {
	return e.ID == other.ID && e.Device == other.Device && e.Reject == other.Reject &&
		slices.Equal(e.Addresses, other.Addresses) && slices.Equal(e.Targets, other.Targets)
}

func (p Plan) Equal(other Plan) bool {
	return p.Instance == other.Instance && slices.Equal(p.Rules, other.Rules) &&
		slices.EqualFunc(p.Exits, other.Exits, Exit.Equal)
}

func target(n domain.Node) Target { return Target{string(n.ID), n.Server, n.Port, n.UDP} }

func Build(in domain.Instance, pool domain.Pool, locked map[domain.TunnelID]bool) (Plan, error) {
	plan := Plan{Instance: in.ID, Rules: slices.Clone(in.Rules)}
	for _, t := range in.Tunnels {
		e := Exit{ID: t.ID, Device: t.Device, Addresses: slices.Clone(t.Addresses)}
		p := t.Policy
		// Unimplemented bindings must never silently fall through to instance rules.
		if p.Binding != domain.Outbound || p.RuleSet != "" {
			return Plan{}, domain.ErrInvalid
		}
		switch p.Selection {
		case domain.Fixed:
			if p.Fixed.ID == "" || p.Contains != "" {
				return Plan{}, domain.ErrInvalid
			}
			if !locked[t.ID] {
				n, ok := t.Lookup(pool, p.Fixed.ID)
				if !ok || n.Source != p.Fixed.Source {
					return Plan{}, domain.ErrInvalid
				}
				e.Targets = []Target{target(n)}
			}
		case domain.Dynamic:
			if p.Fixed.ID != "" || locked[t.ID] || p.Contains == "" {
				return Plan{}, domain.ErrInvalid
			}
			for _, n := range t.Candidates(pool) {
				e.Targets = append(e.Targets, target(n))
			}
		default:
			return Plan{}, domain.ErrInvalid
		}
		e.Reject = len(e.Targets) == 0
		plan.Exits = append(plan.Exits, e)
	}
	return plan, nil
}
