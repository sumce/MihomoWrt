// Package mihomo holds the core-side adapter. It never starts a process in phase 0.
package mihomo

import (
	"errors"
	"github.com/sumce/MihomoWrt/backend/internal/compiler"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
)

// Simulator is called serially by the application. A failed check cannot replace
// the previous in-memory plan. This says nothing about actual traffic.
type Simulator struct {
	applied map[domain.InstanceID]compiler.Plan
}

func (s *Simulator) ApplyAndVerify(p compiler.Plan) error {
	for _, e := range p.Exits {
		if e.Reject != (len(e.Targets) == 0) || e.Device == "" || len(e.Addresses) == 0 {
			return errors.New("invalid simulated listener")
		}
	}
	if s.applied == nil {
		s.applied = make(map[domain.InstanceID]compiler.Plan)
	}
	s.applied[p.Instance] = p
	return nil
}

func (s *Simulator) Rejecting(id domain.InstanceID, tunnel domain.TunnelID) bool {
	for _, e := range s.applied[id].Exits {
		if e.ID == tunnel {
			return e.Reject
		}
	}
	return false
}
