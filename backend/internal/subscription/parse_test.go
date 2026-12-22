package subscription

import (
	"errors"
	"slices"
	"testing"
)

const one = "{name: Alpha, type: socks5, server: a.example.invalid, port: 1080}"
const two = "{name: Alpha, type: socks5, server: b.example.invalid, port: 1080}"

func TestIdentityAndCanonicalOrder(t *testing.T) {
	a, err := Parse("A", []byte("proxies: ["+one+","+two+"]\ndns: {enable: true}\nexternal-controller: secret\nstart-script: ignored"))
	if err != nil || len(a) != 2 || a[0].ID == a[1].ID {
		t.Fatal(a, err)
	}
	reordered, err := Parse("A", []byte("proxies: ["+two+","+one+"]"))
	if err != nil || !slices.Equal(a, reordered) {
		t.Fatal("order affected identity")
	}
	b, err := Parse("B", []byte("proxies: ["+one+","+two+"]"))
	if err != nil || a[0].ID == b[0].ID {
		t.Fatal("lost provenance")
	}
}
func TestRejectWholeIncompleteOrUnsupportedResponse(t *testing.T) {
	for _, raw := range []string{
		"", "proxies:", "proxy-providers: {}", "proxies: []\nproxy-providers: {remote: {}}", "proxies: [" + one + ", {name: secret, type: missing}]",
		"proxies: [" + one + "," + one + "]", "proxies: []\nproxies: []", "proxies: []\n---\nproxies: []",
		"proxies: [ &x " + one + ", *x ]", "proxies: [{name: a, type: socks5, server: a.example.invalid, port: 65536}]",
		"proxies: [{name: a, type: socks5, server: a.example.invalid, port: 1, dialer-proxy: secret}]",
		string(make([]byte, MaxBytes+1)),
	} {
		if nodes, err := Parse("A", []byte(raw)); !errors.Is(err, ErrInvalid) || nodes != nil {
			t.Fatal("accepted invalid response")
		}
	}
	if nodes, err := Parse("A", []byte("proxies: []")); err != nil || len(nodes) != 0 {
		t.Fatal("valid empty set rejected")
	}
}
