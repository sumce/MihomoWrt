package application

import (
	"maps"
	"net/netip"
	"slices"

	"github.com/sumce/MihomoWrt/backend/internal/compiler"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
)

type Edit struct {
	Revision  uint64
	Instance  domain.InstanceID
	Tunnel    domain.TunnelID
	Addresses []netip.Prefix
	// Empty means preserve the binding, including a possible manual lock.
	Select domain.NodeID
}

func (m *Manager) Edit(cmd Edit) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if cmd.Revision != m.state.Revision {
		return ErrStale
	}
	if m.unsaved {
		return ErrSave
	}
	next := m.state
	i := slices.IndexFunc(next.Instances, func(in domain.Instance) bool { return in.ID == cmd.Instance })
	if i < 0 {
		return ErrMissing
	}
	next.Instances = slices.Clone(next.Instances)
	in := &next.Instances[i]
	j := slices.IndexFunc(in.Tunnels, func(t domain.Tunnel) bool { return t.ID == cmd.Tunnel })
	if j < 0 {
		return ErrMissing
	}
	in.Tunnels = slices.Clone(in.Tunnels)
	t := &in.Tunnels[j]
	t.Addresses = slices.Clone(cmd.Addresses)
	if cmd.Select != "" {
		n, ok := t.Lookup(next.Pool, cmd.Select)
		if !ok || t.Policy.Selection != domain.Fixed {
			return ErrNode
		}
		t.Policy.Fixed = domain.Ref(n)
		next.Locked = maps.Clone(next.Locked)
		delete(next.Locked, t.ID)
	}
	if err := domain.ValidateHost(next.Instances, next.Pool); err != nil {
		return err
	}
	p, err := compiler.Build(*in, next.Pool, next.Locked)
	if err != nil {
		return err
	}
	prev := m.state
	before := m.running[in.ID]
	if before.Applied == 0 {
		return ErrApply
	}
	previous := prev.Instances[i].Tunnels[j]
	recovering := prev.Locked[t.ID] && cmd.Select != ""
	if !recovering && slices.Equal(previous.Addresses, t.Addresses) && previous.Policy == t.Policy && before.Applied == before.Desired {
		m.changes = nil
		return nil
	}
	next.Revision++
	// The guard stays in place until both verification and storage succeed.
	m.state = next
	m.changes = nil
	if err = m.reconcile(p, "manual", recovering); err != nil {
		m.state = prev
		m.running[in.ID] = before
		return err
	}
	if m.store.Save(next) != nil {
		m.state = prev
		m.changes = nil
		m.running[in.ID] = before
		if m.core.ApplyAndVerify(before.Plan) != nil {
			m.guard.Restrict(t.ID)
			before.Applied = 0
			m.running[in.ID] = before
			return ErrApply
		}
		return ErrSave
	}
	if cmd.Select != "" {
		m.guard.Release(t.ID)
	}
	return nil
}
