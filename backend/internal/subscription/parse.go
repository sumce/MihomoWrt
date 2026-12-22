// Package subscription imports the deliberately narrow synthetic SOCKS5 profile.
package subscription

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"

	"github.com/sumce/MihomoWrt/backend/internal/domain"
	"go.yaml.in/yaml/v3"
)

const MaxBytes = 128 << 10
const MaxNodes = 512

var ErrInvalid = errors.New("invalid or incomplete subscription")

// Parse accepts one complete list. No raw YAML errors cross this boundary.
func Parse(source domain.SourceID, raw []byte) ([]domain.Node, error) {
	if source == "" || len(raw) > MaxBytes {
		return nil, ErrInvalid
	}
	d := yaml.NewDecoder(bytes.NewReader(raw))
	var doc, extra yaml.Node
	if d.Decode(&doc) != nil || len(doc.Content) != 1 || d.Decode(&extra) != io.EOF {
		return nil, ErrInvalid
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, ErrInvalid
	}
	var list *yaml.Node
	for i := 0; i < len(root.Content); i += 2 {
		key := root.Content[i]
		if key.Kind != yaml.ScalarNode || key.Tag != "!!str" {
			return nil, ErrInvalid
		}
		if key.Value == "proxy-providers" {
			return nil, ErrInvalid
		}
		if key.Value == "proxies" {
			if list != nil {
				return nil, ErrInvalid
			}
			list = root.Content[i+1]
		}
	}
	if list == nil || list.Tag != "!!seq" || list.Kind != yaml.SequenceNode || len(list.Content) > MaxNodes {
		return nil, ErrInvalid
	}
	nodes := make([]domain.Node, 0, len(list.Content))
	seen := map[domain.NodeID]bool{}
	for _, item := range list.Content {
		n, ok := parseNode(source, item)
		if !ok || seen[n.ID] {
			return nil, ErrInvalid
		}
		seen[n.ID] = true
		nodes = append(nodes, n)
	}
	slices.SortFunc(nodes, func(a, b domain.Node) int { return strings.Compare(string(a.ID), string(b.ID)) })
	return nodes, nil
}

func parseNode(source domain.SourceID, item *yaml.Node) (domain.Node, bool) {
	var n domain.Node
	if item.Kind != yaml.MappingNode || item.Tag != "!!map" {
		return n, false
	}
	var kind string
	seen := map[string]bool{}
	for i := 0; i < len(item.Content); i += 2 {
		k, v := item.Content[i], item.Content[i+1]
		if k.Tag != "!!str" || seen[k.Value] || v.Kind != yaml.ScalarNode {
			return n, false
		}
		seen[k.Value] = true
		switch k.Value {
		case "name", "type", "server":
			if v.Tag != "!!str" || strings.TrimSpace(v.Value) == "" || len(v.Value) > 128 || strings.IndexFunc(v.Value, unicode.IsControl) >= 0 {
				return n, false
			}
			switch k.Value {
			case "name":
				n.Name = v.Value
			case "type":
				kind = v.Value
			case "server":
				n.Server = strings.ToLower(v.Value)
			}
		case "port":
			if v.Tag != "!!int" || v.Decode(&n.Port) != nil {
				return n, false
			}
		case "udp":
			if v.Tag != "!!bool" || v.Decode(&n.UDP) != nil {
				return n, false
			}
		default:
			return n, false
		}
	}
	if n.Name == "" || kind != "socks5" || !strings.HasSuffix(n.Server, ".example.invalid") || strings.ContainsAny(n.Server, "/@: ") || n.Port == 0 {
		return n, false
	}
	n.Source = source
	fingerprint := sha256.Sum256(fmt.Appendf(nil, "%s/%s/%d", kind, n.Server, n.Port))
	n.ID = domain.NodeID(fmt.Sprintf("%s-%x", source, fingerprint[:16]))
	return n, true
}
