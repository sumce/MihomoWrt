package compiler_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/sumce/MihomoWrt/backend/internal/adapters/samples"
	"github.com/sumce/MihomoWrt/backend/internal/compiler"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
)

func TestPlanDeterminismAndNoSilentFallback(t *testing.T) {
	s, err := (samples.Catalog{FS: os.DirFS("../../../tests/fixtures")}).Initial()
	if err != nil {
		t.Fatal(err)
	}
	in := s.Instances[0]
	a, err := compiler.Build(in, s.Pool, s.Locked)
	if err != nil {
		t.Fatal(err)
	}
	b, err := compiler.Build(in, s.Pool, s.Locked)
	if err != nil || !reflect.DeepEqual(a, b) || len(b.Exits[0].Targets) != 1 || len(b.Exits[1].Targets) != 2 || !reflect.DeepEqual(in.Rules, b.Rules) {
		t.Fatal("non-canonical plan")
	}
	s.Locked["tun-hk"] = true
	closed, err := compiler.Build(in, s.Pool, s.Locked)
	if err != nil || !closed.Exits[0].Reject || len(closed.Exits[0].Targets) != 0 {
		t.Fatal("locked plan can forward")
	}
	for _, binding := range []domain.Binding{domain.SubRules, domain.Follow, "unknown"} {
		in.Tunnels[0].Policy.Binding = binding
		if _, err = compiler.Build(in, s.Pool, s.Locked); err == nil {
			t.Fatal("unsupported binding silently accepted")
		}
	}
}
