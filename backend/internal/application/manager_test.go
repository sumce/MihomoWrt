package application_test

import (
	"bytes"
	"errors"
	"net/netip"
	"os"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/sumce/MihomoWrt/backend/internal/adapters/checkpoint"
	"github.com/sumce/MihomoWrt/backend/internal/adapters/mihomo"
	"github.com/sumce/MihomoWrt/backend/internal/adapters/openwrt"
	"github.com/sumce/MihomoWrt/backend/internal/adapters/samples"
	"github.com/sumce/MihomoWrt/backend/internal/application"
	"github.com/sumce/MihomoWrt/backend/internal/compiler"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
	"github.com/sumce/MihomoWrt/backend/internal/subscription"
)

var catalog = samples.Catalog{FS: os.DirFS("../../../tests/fixtures")}

func initial(t *testing.T) application.Checkpoint {
	t.Helper()
	s, err := catalog.Initial()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

type core struct {
	mihomo.Simulator
	fail  domain.InstanceID
	check func(compiler.Plan)
}

func (c *core) ApplyAndVerify(p compiler.Plan) error {
	if c.check != nil {
		c.check(p)
	}
	if p.Instance == c.fail {
		return application.ErrApply
	}
	return c.Simulator.ApplyAndVerify(p)
}

type store struct {
	writes int
	fail   bool
}

func (s *store) Save(application.Checkpoint) error {
	s.writes++
	if s.fail {
		return errors.New("disk full")
	}
	return nil
}

func newManager(t *testing.T, s application.Checkpoint, c *core, store application.Store) *application.Manager {
	t.Helper()
	m, err := application.New(s, c, &openwrt.Simulator{}, store)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
func refresh(m *application.Manager, variant string) error {
	return m.Refresh("A", func() ([]byte, error) { return catalog.Load("A", variant) })
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func hkEdit(v application.View) application.Edit {
	tun := v.Instances[0].Tunnels[0]
	return application.Edit{Instance: "prod", Tunnel: tun.ID, Revision: v.Revision, Select: tun.Policy.Fixed.ID, Addresses: tun.Addresses}
}
func checkLock(t *testing.T, m *application.Manager, locked bool) {
	t.Helper()
	v := m.View()
	obs := v.Observed["tun-hk"]
	if v.Locked["tun-hk"] != locked || obs.Guarded != locked || obs.CoreReject != locked {
		t.Fatalf("expected lock %v, got latch %v and observation %+v", locked, v.Locked, obs)
	}
}

func TestDeletionRestartReappearanceAndExplicitRecovery(t *testing.T) {
	file := checkpoint.File(t.TempDir() + "/private/demo.json")
	engine := &core{}
	m := newManager(t, initial(t), engine, file)
	orig := hkEdit(m.View())
	must(t, refresh(m, "removed"))
	checkLock(t, m, true)
	v := m.View()
	if v.Runtime["prod"].Reloads != 1 || v.Runtime["lab"].Reloads != 0 || len(v.Changes) != 1 || v.Changes[0].Reason != "missing" {
		t.Fatal(v.Runtime, v.Changes)
	}
	var duplicate domain.Node
	for _, n := range v.Pool["B"].Nodes {
		if n.Name == "香港 01" {
			duplicate = n
		}
	}
	if duplicate.ID == "" || duplicate.ID == orig.Select || hkEdit(v).Select != orig.Select {
		t.Fatal("cross-source substitution")
	}
	if !errors.Is(m.Edit(orig), application.ErrStale) {
		t.Fatal("accepted stale edit")
	}
	if !errors.Is(m.Edit(hkEdit(v)), application.ErrNode) {
		t.Fatal("accepted missing node")
	}
	must(t, refresh(m, "base"))
	checkLock(t, m, true)
	if m.View().Runtime["prod"].Reloads != 1 {
		t.Fatal("reappearance changed reject plan")
	}
	state, err := file.Load()
	must(t, err)
	engine = &core{}
	m = newManager(t, state, engine, file)
	checkLock(t, m, true)
	cmd := hkEdit(m.View())
	cmd.Select = ""
	cmd.Addresses = append(cmd.Addresses, netip.MustParsePrefix("192.0.2.1/30"))
	must(t, m.Edit(cmd))
	checkLock(t, m, true)
	engine.fail = "prod"
	if !errors.Is(m.Edit(hkEdit(m.View())), application.ErrApply) {
		t.Fatal("expected failed verification")
	}
	checkLock(t, m, true)
	engine.fail = ""
	must(t, m.Edit(hkEdit(m.View())))
	checkLock(t, m, false)
	state, err = file.Load()
	must(t, err)
	if len(state.Instances[0].Tunnels[0].Addresses) != 2 || len(state.Locked) != 0 {
		t.Fatal("checkpoint does not round trip")
	}
}

func TestGuardBeforeApplyAndReleaseAfterCheck(t *testing.T) {
	g := &openwrt.Simulator{}
	engine := &core{}
	m, err := application.New(initial(t), engine, g, &store{})
	must(t, err)
	calls := 0
	engine.check = func(p compiler.Plan) {
		calls++
		if p.Instance != "prod" || !g.Restricted("tun-hk") {
			t.Fatal("missing restriction during transition")
		}
	}
	must(t, refresh(m, "removed"))
	must(t, refresh(m, "base"))
	must(t, m.Edit(hkEdit(m.View())))
	if calls != 2 {
		t.Fatal(calls)
	}
	checkLock(t, m, false)
}

func TestNoChangeFailureAndRules(t *testing.T) {
	disk := &store{}
	m := newManager(t, initial(t), &core{}, disk)
	before := m.View()
	for _, load := range []func() ([]byte, error){
		func() ([]byte, error) { return catalog.Load("A", "broken") },
		func() ([]byte, error) { return nil, errors.New("timeout") },
	} {
		if !errors.Is(m.Refresh("A", load), subscription.ErrInvalid) {
			t.Fatal("bad source accepted")
		}
		v := m.View()
		if !v.Status["A"].Failed || !reflect.DeepEqual(v.Checkpoint, before.Checkpoint) {
			t.Fatal("last good data lost")
		}
	}
	must(t, refresh(m, "added"))
	must(t, refresh(m, "added"))
	if disk.writes != 1 || m.View().Runtime["prod"].Reloads != 1 || m.View().Runtime["lab"].Reloads != 0 {
		t.Fatal("unexpected write or reload")
	}
	a, err := catalog.Load("A", "added")
	must(t, err)
	for _, change := range [][2]string{{"udp: true", "udp: false"}, {"香港 01", "改名"}} {
		a = bytes.ReplaceAll(a, []byte(change[0]), []byte(change[1]))
		must(t, m.Refresh("A", func() ([]byte, error) { return a, nil }))
	}
	v := m.View()
	if !reflect.DeepEqual(v.Instances, before.Instances) || v.Runtime["prod"].Reloads != 2 || v.Status["A"].Failed {
		t.Fatal("refresh altered orchestration or reloaded on display-only change")
	}
	checkLock(t, m, false)
}

func TestLateResponseAndConcurrentEdits(t *testing.T) {
	m := newManager(t, initial(t), &core{}, &store{})
	old := hkEdit(m.View())
	started, finish := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- m.Refresh("A", func() ([]byte, error) {
			close(started)
			<-finish
			return catalog.Load("A", "base")
		})
	}()
	<-started
	must(t, refresh(m, "removed"))
	close(finish)
	if !errors.Is(<-done, application.ErrStale) || !errors.Is(m.Edit(old), application.ErrStale) {
		t.Fatal("stale input accepted")
	}
	checkLock(t, m, true)
	if len(m.View().Pool["A"].Nodes) != 2 {
		t.Fatal("old list published")
	}
	must(t, refresh(m, "base"))
	cmd := hkEdit(m.View())
	var workers sync.WaitGroup
	results := make(chan error, 16)
	for range cap(results) {
		workers.Go(func() { _ = m.View(); results <- m.Edit(cmd) })
	}
	workers.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		} else if !errors.Is(err, application.ErrStale) {
			t.Fatal(err)
		}
	}
	if successes != 1 {
		t.Fatal(successes)
	}
}

func TestPartialApplicationRetriesOnlyLaggingInstance(t *testing.T) {
	engine := &core{}
	m := newManager(t, initial(t), engine, &store{})
	engine.fail = "prod"
	empty := func() ([]byte, error) { return []byte("proxies: []"), nil }
	if !errors.Is(m.Refresh("A", empty), application.ErrApply) {
		t.Fatal("expected failure")
	}
	v := m.View()
	if !v.Locked["tun-hk"] || !v.Observed["tun-hk"].Guarded || v.Observed["tun-hk"].CoreReject ||
		v.Runtime["prod"].Desired == v.Runtime["prod"].Applied || v.Runtime["lab"].Reloads != 1 ||
		!v.Observed["tun-sg"].CoreReject || v.Locked["tun-sg"] {
		t.Fatal(v)
	}
	engine.fail = ""
	must(t, m.Refresh("A", empty))
	checkLock(t, m, true)
	if m.View().Runtime["lab"].Reloads != 1 {
		t.Fatal("successful instance reloaded twice")
	}
	must(t, refresh(m, "base"))
	if m.View().Observed["tun-sg"].CoreReject {
		t.Fatal("dynamic exit should recover")
	}
	checkLock(t, m, true)
}

func TestStorageFailureNeverUnlocks(t *testing.T) {
	disk := &store{fail: true}
	m := newManager(t, initial(t), &core{}, disk)
	if !errors.Is(refresh(m, "removed"), application.ErrSave) || !m.View().Unsaved {
		t.Fatal("storage failure hidden")
	}
	checkLock(t, m, true)
	disk.fail = false
	must(t, refresh(m, "base"))
	disk.fail = true
	if !errors.Is(m.Edit(hkEdit(m.View())), application.ErrSave) {
		t.Fatal("failed write reported success")
	}
	checkLock(t, m, true)
}

func TestViewIsolatedAndInvalidEditAtomic(t *testing.T) {
	m := newManager(t, initial(t), &core{}, &store{})
	before := m.View()
	view := m.View()
	view.Pool["A"].Nodes[0].Name = "x"
	view.Instances[0].Rules[0].Target = "x"
	view.Instances[0].Tunnels[0].Addresses[0] = netip.Prefix{}
	cmd := hkEdit(before)
	cmd.Addresses = slices.Clone(before.Instances[1].Tunnels[0].Addresses)
	var conflict *domain.Conflict
	if !errors.As(m.Edit(cmd), &conflict) || !reflect.DeepEqual(m.View(), before) {
		t.Fatal("conflicting edit leaked")
	}
}

// When a reject plan failed, the previous plan can be byte-for-byte identical
// to a user's new choice. Equality must never bypass a new verification.
func TestRecoveryRechecksEvenWhenPreviousPlanMatches(t *testing.T) {
	engine := &core{}
	m := newManager(t, initial(t), engine, &store{})
	engine.fail = "prod"
	for _, variant := range []string{"removed", "base"} {
		if !errors.Is(refresh(m, variant), application.ErrApply) {
			t.Fatal("expected failed reject plan")
		}
	}
	if !errors.Is(m.Edit(hkEdit(m.View())), application.ErrApply) {
		t.Fatal("recovery skipped verification")
	}
	if !m.View().Observed["tun-hk"].Guarded || !m.View().Locked["tun-hk"] {
		t.Fatal("restriction released early")
	}
	engine.fail = ""
	must(t, m.Edit(hkEdit(m.View())))
	checkLock(t, m, false)
}

func TestNoOpEditDoesNotWriteAndInitialInputIsDetached(t *testing.T) {
	disk := &store{}
	s := initial(t)
	m := newManager(t, s, &core{}, disk)
	s.Instances[0].Tunnels[0].Device = "mutated"
	s.Locked["tun-hk"] = true
	must(t, m.Edit(hkEdit(m.View())))
	if disk.writes != 0 || m.View().Instances[0].Tunnels[0].Device == "mutated" || m.View().Revision != 1 {
		t.Fatal("external mutation or redundant write")
	}
}
