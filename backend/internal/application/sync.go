package application

import (
	"maps"
	"slices"
	"time"

	"github.com/sumce/MihomoWrt/backend/internal/compiler"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
	"github.com/sumce/MihomoWrt/backend/internal/subscription"
)

// Refresh starts the ticket before loading. A late response never supersedes a
// newer attempt, even if the newer attempt retained the last known good list.
func (m *Manager) Refresh(id domain.SourceID, load func() ([]byte, error)) error {
	m.mu.Lock()
	if _, ok := m.state.Pool[id]; !ok {
		m.mu.Unlock()
		return ErrMissing
	}
	m.tickets[id]++
	ticket := m.tickets[id]
	m.mu.Unlock()

	raw, err := load()
	var nodes []domain.Node
	if err == nil {
		nodes, err = subscription.Parse(id, raw)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if ticket != m.tickets[id] {
		return ErrStale
	}
	if err != nil {
		status := m.status[id]
		status.Failed = true
		m.status[id] = status
		return subscription.ErrInvalid
	}
	m.status[id] = SourceStatus{LastSuccess: time.Now().UTC()}
	next := m.state
	prev := next.Pool[id]
	changed := !slices.Equal(prev.Nodes, nodes)
	if changed {
		next.Pool = maps.Clone(next.Pool)
		next.Pool[id] = domain.Snapshot{Source: id, Version: prev.Version + 1, Nodes: nodes}
		next.Locked = maps.Clone(next.Locked)
		domain.LatchMissing(next.Instances, next.Pool, next.Locked)
		next.Revision++
	}

	if !changed && !m.unsaved && !m.hasPending() {
		m.changes = nil
		return nil
	}
	plans := make([]compiler.Plan, len(next.Instances))
	for i, in := range next.Instances {
		p, err := compiler.Build(in, next.Pool, next.Locked)
		if err != nil {
			return err
		}
		plans[i] = p
	}
	// Keep the new restrictions even on disk failure. Repeating a refresh
	// retries the checkpoint and only lagging instances, never a manual unlock.
	for t := range next.Locked {
		m.guard.Restrict(t)
	}
	if changed || m.unsaved {
		m.unsaved = m.store.Save(next) != nil
	}
	m.state = next
	m.changes = nil
	var result error
	for _, plan := range plans {
		if err := m.reconcile(plan, "snapshot", false); err != nil {
			result = err
		}
	}
	if m.unsaved {
		return ErrSave
	}
	return result
}

func (m *Manager) hasPending() bool {
	for _, r := range m.running {
		if r.Applied != r.Desired {
			return true
		}
	}
	return false
}

func (m *Manager) reconcile(p compiler.Plan, reason string, forceVerify bool) error {
	r := m.running[p.Instance]
	if !forceVerify && r.Applied != 0 && p.Equal(r.Plan) {
		r.Desired = r.Applied
		m.running[p.Instance] = r
		return nil
	}
	r.Desired = m.state.Revision
	failed := m.core.ApplyAndVerify(p) != nil
	for i, exit := range p.Exits {
		if i < len(r.Plan.Exits) && exit.Equal(r.Plan.Exits[i]) && !(forceVerify && m.guard.Restricted(exit.ID) && !exit.Reject) {
			continue
		}
		action, why := "reload", reason
		switch {
		case exit.Reject && m.state.Locked[exit.ID]:
			action, why = "reject", "missing"
		case exit.Reject:
			action, why = "reject", "empty"
		case m.guard.Restricted(exit.ID):
			action, why = "restore", "manual"
		}
		if failed {
			action = "failed"
		}
		m.changes = append(m.changes, Change{p.Instance, exit.ID, action, why})
	}
	if !failed {
		if r.Applied == 0 && reason == "snapshot" {
			for _, exit := range p.Exits {
				if !m.state.Locked[exit.ID] {
					m.guard.Release(exit.ID)
				}
			}
		}
		r.Plan = p
		r.Applied = r.Desired
		r.Reloads++
	}
	m.running[p.Instance] = r
	if failed {
		return ErrApply
	}
	return nil
}
