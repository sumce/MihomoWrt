package domain

import (
	"errors"
	"net/netip"
	"path"
	"strings"
)

// Conflict only contains managed identifiers, never upstream strings.
type Conflict struct{ Resource, Owner, Other string }

func (e *Conflict) Error() string { return e.Resource + " conflict: " + e.Owner + " / " + e.Other }

var ErrInvalid = errors.New("invalid configuration")

// ValidateHost enforces exclusive device, subnet and control resources in this demo.
func ValidateHost(instances []Instance, pool Pool) error {
	owners := map[string]string{}
	claim := func(kind, key, owner string) error {
		if key == "" {
			return ErrInvalid
		}
		k := kind + "/" + key
		if other, ok := owners[k]; ok {
			return &Conflict{kind, owner, other}
		}
		owners[k] = owner
		return nil
	}
	networks := map[netip.Prefix]string{}
	for i, in := range instances {
		owner := string(in.ID)
		if err := claim("instance", owner, owner); err != nil {
			return err
		}
		if !in.Controller.IsValid() || in.Controller.Port() == 0 || !path.IsAbs(in.WorkDir) || path.Clean(in.WorkDir) != in.WorkDir || in.WorkDir == "/" {
			return ErrInvalid
		}
		for _, other := range instances[:i] {
			a, b := in.Controller, other.Controller
			if a.Port() == b.Port() && (a.Addr().Unmap() == b.Addr().Unmap() || a.Addr().IsUnspecified() || b.Addr().IsUnspecified()) {
				return &Conflict{"controller", owner, string(other.ID)}
			}
			if strings.HasPrefix(in.WorkDir+"/", other.WorkDir+"/") || strings.HasPrefix(other.WorkDir+"/", in.WorkDir+"/") {
				return &Conflict{"directory", owner, string(other.ID)}
			}
		}
		for _, t := range in.Tunnels {
			ref := owner + "/" + string(t.ID)
			if err := claim("tunnel", string(t.ID), ref); err != nil {
				return err
			}
			if err := claim("device", t.Device, ref); err != nil {
				return err
			}
			if err := claim("logical", t.Logical, ref); err != nil {
				return err
			}
			if len(t.Device) > 15 || len(t.Addresses) < MinAddresses || len(t.Addresses) > MaxAddresses || len(t.Sources) == 0 {
				return ErrInvalid
			}
			for i, s := range t.Sources {
				if _, ok := pool[s]; !ok {
					return ErrInvalid
				}
				for _, prev := range t.Sources[:i] {
					if s == prev {
						return ErrInvalid
					}
				}
			}
			for _, addr := range t.Addresses {
				if !addr.IsValid() || !addr.Addr().Is4() || !addr.Addr().IsGlobalUnicast() || addr.Bits() == 0 {
					return ErrInvalid
				}
				for used, other := range networks {
					if used.Overlaps(addr) {
						return &Conflict{"address", ref, other}
					}
				}
				networks[addr] = ref
			}
		}
	}
	return nil
}
