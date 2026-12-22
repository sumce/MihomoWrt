package httpapi

import (
	"cmp"
	"slices"
	"time"

	"github.com/sumce/MihomoWrt/backend/internal/application"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
)

type node struct {
	ID     domain.NodeID   `json:"id"`
	Name   string          `json:"name"`
	Source domain.SourceID `json:"source"`
}
type source struct {
	ID          domain.SourceID `json:"id"`
	Version     uint64          `json:"version"`
	Nodes       []node          `json:"nodes"`
	Failed      bool            `json:"failed"`
	LastSuccess string          `json:"lastSuccess"`
}
type tunnel struct {
	ID              domain.TunnelID   `json:"id"`
	Logical         string            `json:"logical"`
	Device          string            `json:"device"`
	Addresses       []string          `json:"addresses"`
	Sources         []domain.SourceID `json:"sources"`
	Mode            domain.Selection  `json:"mode"`
	NodeID          domain.NodeID     `json:"nodeId"`
	NodeLabel       string            `json:"nodeLabel"`
	NodeSource      domain.SourceID   `json:"nodeSource"`
	Filter          string            `json:"filter"`
	Candidates      []domain.NodeID   `json:"candidates"`
	Locked          bool              `json:"locked"`
	PlannedReject   bool              `json:"plannedReject"`
	SimulatedReject bool              `json:"simulatedReject"`
	Guarded         bool              `json:"guarded"`
}
type instance struct {
	ID      domain.InstanceID `json:"id"`
	Name    string            `json:"name"`
	Desired uint64            `json:"desired"`
	Applied uint64            `json:"applied"`
	Reloads uint64            `json:"reloads"`
	Tunnels []tunnel          `json:"tunnels"`
}
type change struct {
	Instance domain.InstanceID `json:"instance"`
	Tunnel   domain.TunnelID   `json:"tunnel"`
	Action   string            `json:"action"`
	Reason   string            `json:"reason"`
}
type state struct {
	Revision   uint64     `json:"revision"`
	Demo       bool       `json:"demo"`
	Forwarding string     `json:"forwarding"`
	Fallback   string     `json:"fallback"`
	Unsaved    bool       `json:"unsaved"`
	Sources    []source   `json:"sources"`
	Instances  []instance `json:"instances"`
	Changes    []change   `json:"changes"`
}

func present(v application.View) state {
	out := state{Revision: v.Revision, Demo: true, Forwarding: "unverified", Fallback: "unverified", Unsaved: v.Unsaved, Changes: []change{}}
	for id, s := range v.Pool {
		status := v.Status[id]
		src := source{ID: id, Version: s.Version, Nodes: []node{}, Failed: status.Failed}
		if !status.LastSuccess.IsZero() {
			src.LastSuccess = status.LastSuccess.Format(time.RFC3339)
		}
		for _, n := range s.Nodes {
			src.Nodes = append(src.Nodes, node{n.ID, n.Name, n.Source})
		}
		out.Sources = append(out.Sources, src)
	}
	slices.SortFunc(out.Sources, func(a, b source) int {
		return cmp.Compare(a.ID, b.ID)
	})
	for _, in := range v.Instances {
		r := v.Runtime[in.ID]
		item := instance{ID: in.ID, Name: in.Name, Desired: r.Desired, Applied: r.Applied, Reloads: r.Reloads, Tunnels: []tunnel{}}
		for _, t := range in.Tunnels {
			obs := v.Observed[t.ID]
			fixed := obs.Reference
			row := tunnel{ID: t.ID, Logical: t.Logical, Device: t.Device, Sources: t.Sources, Mode: t.Policy.Selection,
				NodeID: fixed.ID, NodeLabel: fixed.Label, NodeSource: fixed.Source, Filter: t.Policy.Contains,
				Candidates: obs.Candidates, Locked: v.Locked[t.ID],
				PlannedReject: obs.PlannedReject, SimulatedReject: obs.CoreReject, Guarded: obs.Guarded,
			}
			for _, a := range t.Addresses {
				row.Addresses = append(row.Addresses, a.String())
			}
			item.Tunnels = append(item.Tunnels, row)
		}
		out.Instances = append(out.Instances, item)
	}
	for _, c := range v.Changes {
		out.Changes = append(out.Changes, change{c.Instance, c.Tunnel, c.Action, c.Reason})
	}
	return out
}
