package application

import (
	"errors"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/sumce/MihomoWrt/backend/internal/compiler"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
)

var (
	ErrStale   = errors.New("stale version")
	ErrMissing = errors.New("resource not found")
	ErrNode    = errors.New("unavailable reference")
	ErrApply   = errors.New("simulation failed")
	ErrSave    = errors.New("checkpoint failed")
)

// These synchronous ports are deliberately limited to the local simulator.
// A device adapter needs a journal and fallible, acknowledged guard operations.
type Core interface {
	ApplyAndVerify(compiler.Plan) error
	Rejecting(domain.InstanceID, domain.TunnelID) bool
}
type Guard interface {
	Restrict(domain.TunnelID)
	Release(domain.TunnelID)
	Restricted(domain.TunnelID) bool
}
type Store interface{ Save(Checkpoint) error }

type Checkpoint struct {
	Format    int
	Revision  uint64
	Instances []domain.Instance
	Pool      domain.Pool
	Locked    map[domain.TunnelID]bool
}

type SourceStatus struct {
	Failed      bool
	LastSuccess time.Time
}
type Runtime struct {
	Desired, Applied, Reloads uint64
	Plan                      compiler.Plan
}

type Change struct {
	Instance       domain.InstanceID
	Tunnel         domain.TunnelID
	Action, Reason string
}

// One local writer serializes edits and the final stage of every refresh.
// Input I/O and parsing are outside mu. Runtime fields never enter a checkpoint.
type Manager struct {
	mu      sync.Mutex
	state   Checkpoint
	core    Core
	guard   Guard
	store   Store
	tickets map[domain.SourceID]uint64
	status  map[domain.SourceID]SourceStatus
	running map[domain.InstanceID]Runtime
	changes []Change
	unsaved bool
}

func New(initial Checkpoint, core Core, guard Guard, store Store) (*Manager, error) {
	if initial.Format != 1 || initial.Revision == 0 || initial.Locked == nil || len(initial.Instances) == 0 {
		return nil, domain.ErrInvalid
	}
	for id, s := range initial.Pool {
		if id != s.Source || s.Version == 0 {
			return nil, domain.ErrInvalid
		}
		for i, n := range s.Nodes {
			if n.Source != id || n.ID == "" || (i > 0 && s.Nodes[i-1].ID >= n.ID) {
				return nil, domain.ErrInvalid
			}
		}
	}
	if err := domain.ValidateHost(initial.Instances, initial.Pool); err != nil {
		return nil, err
	}
	initial = initial.clone()
	m := &Manager{
		state: initial, core: core, guard: guard, store: store,
		tickets: map[domain.SourceID]uint64{}, status: map[domain.SourceID]SourceStatus{},
		running: map[domain.InstanceID]Runtime{},
	}
	domain.LatchMissing(initial.Instances, initial.Pool, initial.Locked)
	for id, active := range initial.Locked {
		if !active {
			return nil, domain.ErrInvalid
		}
		guard.Restrict(id)
	}
	for _, in := range initial.Instances {
		plan, err := compiler.Build(in, initial.Pool, initial.Locked)
		if err != nil {
			return nil, err
		}
		if core.ApplyAndVerify(plan) != nil {
			return nil, ErrApply
		}
		m.running[in.ID] = Runtime{Desired: initial.Revision, Applied: initial.Revision, Plan: plan}
	}
	return m, nil
}

type Observation struct {
	Guarded, CoreReject, PlannedReject bool
	Reference                          domain.Reference
	Candidates                         []domain.NodeID
}

// View is a read model. None of its mutable data aliases manager-owned state.
type View struct {
	Checkpoint
	Status   map[domain.SourceID]SourceStatus
	Runtime  map[domain.InstanceID]Runtime
	Observed map[domain.TunnelID]Observation
	Changes  []Change
	Unsaved  bool
}

func (v Checkpoint) clone() Checkpoint {
	v.Locked = maps.Clone(v.Locked)
	v.Pool = maps.Clone(v.Pool)
	for id, s := range v.Pool {
		s.Nodes = slices.Clone(s.Nodes)
		v.Pool[id] = s
	}
	v.Instances = slices.Clone(v.Instances)
	for i, in := range v.Instances {
		in.Rules = slices.Clone(in.Rules)
		in.Tunnels = slices.Clone(in.Tunnels)
		for j, t := range in.Tunnels {
			in.Tunnels[j].Sources = slices.Clone(t.Sources)
			in.Tunnels[j].Addresses = slices.Clone(t.Addresses)
		}
		v.Instances[i] = in
	}
	return v
}

func (m *Manager) View() View {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := View{
		Checkpoint: m.state.clone(), Status: maps.Clone(m.status), Runtime: maps.Clone(m.running),
		Observed: map[domain.TunnelID]Observation{}, Changes: slices.Clone(m.changes), Unsaved: m.unsaved,
	}
	for _, in := range v.Instances {
		for _, t := range in.Tunnels {
			o := Observation{
				Guarded: m.guard.Restricted(t.ID), CoreReject: m.core.Rejecting(in.ID, t.ID),
				Reference: t.Policy.Fixed, Candidates: []domain.NodeID{},
			}
			for _, n := range t.Candidates(v.Pool) {
				o.Candidates = append(o.Candidates, n.ID)
				if n.ID == t.Policy.Fixed.ID && !v.Locked[t.ID] {
					o.Reference = domain.Ref(n)
				}
			}
			o.PlannedReject = v.Locked[t.ID] || len(o.Candidates) == 0
			v.Observed[t.ID] = o
		}
		r := v.Runtime[in.ID]
		r.Plan = compiler.Plan{} // target endpoints are private to the compiler and core
		v.Runtime[in.ID] = r
	}
	return v
}
