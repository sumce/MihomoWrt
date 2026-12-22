// Package openwrt owns only manager-controlled resources. This simulator
// represents an independent guard, without claiming any WAN fallback protection.
package openwrt

import "github.com/sumce/MihomoWrt/backend/internal/domain"

type Simulator struct{ guards map[domain.TunnelID]bool }

func (s *Simulator) Restrict(id domain.TunnelID) {
	if s.guards == nil {
		s.guards = make(map[domain.TunnelID]bool)
	}
	s.guards[id] = true
}
func (s *Simulator) Release(id domain.TunnelID)         { delete(s.guards, id) }
func (s *Simulator) Restricted(id domain.TunnelID) bool { return s.guards[id] }
