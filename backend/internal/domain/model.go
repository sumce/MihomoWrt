// Package domain defines user intent and resource identity, independently of wire formats.
package domain

import (
	"net/netip"
	"slices"
	"strings"
)

type SourceID string
type NodeID string
type InstanceID string
type TunnelID string

type Node struct {
	ID     NodeID
	Source SourceID
	Name   string
	Server string
	Port   uint16
	UDP    bool
}

type Snapshot struct {
	Source  SourceID
	Version uint64
	Nodes   []Node // canonical order by stable ID
}

type Pool map[SourceID]Snapshot

type Binding string

const (
	Outbound Binding = "outbound"
	SubRules Binding = "subRules"
	Follow   Binding = "follow"
)

type Selection string

const (
	Fixed   Selection = "fixed"
	Dynamic Selection = "dynamic"
)

// Fixed remembers the original display label even while a reference is missing.
type Reference struct {
	ID     NodeID
	Source SourceID
	Label  string
}

func Ref(n Node) Reference { return Reference{n.ID, n.Source, n.Name} }

type Policy struct {
	Binding   Binding
	RuleSet   string
	Selection Selection
	Fixed     Reference
	Contains  string
}

type Tunnel struct {
	ID        TunnelID
	Logical   string
	Device    string
	Addresses []netip.Prefix
	Sources   []SourceID
	Policy    Policy
}

type Rule struct{ Kind, Match, Target string }
type Instance struct {
	ID         InstanceID
	Name       string
	Controller netip.AddrPort
	WorkDir    string
	Tunnels    []Tunnel
	Rules      []Rule
}

func (t Tunnel) Candidates(pool Pool) []Node {
	nodes := []Node{}
	for _, source := range t.Sources {
		for _, n := range pool[source].Nodes {
			if t.Policy.Selection != Dynamic || strings.Contains(n.Name, t.Policy.Contains) {
				nodes = append(nodes, n)
			}
		}
	}
	return nodes
}

func (t Tunnel) Lookup(pool Pool, id NodeID) (Node, bool) {
	for _, source := range t.Sources {
		nodes := pool[source].Nodes
		idx, ok := slices.BinarySearchFunc(nodes, id, func(n Node, id NodeID) int { return strings.Compare(string(n.ID), string(id)) })
		if ok {
			return nodes[idx], true
		}
	}
	return Node{}, false
}

// LatchMissing is monotone. Only an explicit, verified selection may clear a latch.
func LatchMissing(instances []Instance, pool Pool, locked map[TunnelID]bool) {
	for _, in := range instances {
		for _, t := range in.Tunnels {
			if t.Policy.Selection == Fixed {
				if _, ok := t.Lookup(pool, t.Policy.Fixed.ID); !ok {
					locked[t.ID] = true
				}
			}
		}
	}
}
