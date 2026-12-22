// Package httpapi maps a loopback-only development API to application commands.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/sumce/MihomoWrt/backend/internal/application"
	"github.com/sumce/MihomoWrt/backend/internal/domain"
	"github.com/sumce/MihomoWrt/backend/internal/subscription"
)

type Samples interface {
	Supports(domain.SourceID, string) bool
	Load(domain.SourceID, string) ([]byte, error)
}

func New(m *application.Manager, samples Samples, assets fs.FS) http.Handler {
	mux := http.NewServeMux()
	respond := func(w http.ResponseWriter, err error) {
		if err != nil {
			problem(w, err)
			return
		}
		reply(w, http.StatusOK, present(m.View()))
	}
	mux.HandleFunc("GET /api/v1/state", func(w http.ResponseWriter, r *http.Request) { respond(w, nil) })
	mux.HandleFunc("POST /api/v1/samples/{source}", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Variant string `json:"variant"`
		}
		id := domain.SourceID(r.PathValue("source"))
		if !decode(w, r, &body) || !samples.Supports(id, body.Variant) {
			problem(w, domain.ErrInvalid)
			return
		}
		respond(w, m.Refresh(id, func() ([]byte, error) { return samples.Load(id, body.Variant) }))
	})
	mux.HandleFunc("PUT /api/v1/instances/{instance}/tunnels/{tunnel}", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Revision  uint64          `json:"revision"`
			Addresses []netip.Prefix  `json:"addresses"`
			NodeID    json.RawMessage `json:"nodeId"`
		}
		var id domain.NodeID
		if !decode(w, r, &body) || body.Revision == 0 || (body.NodeID != nil && (json.Unmarshal(body.NodeID, &id) != nil || id == "")) {
			problem(w, domain.ErrInvalid)
			return
		}
		respond(w, m.Edit(application.Edit{
			Instance: domain.InstanceID(r.PathValue("instance")), Tunnel: domain.TunnelID(r.PathValue("tunnel")),
			Revision: body.Revision, Addresses: body.Addresses, Select: id,
		}))
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { problem(w, application.ErrMissing) })
	files := http.FileServerFS(assets)
	mux.Handle("GET /assets/", files)
	mux.Handle("GET /{$}", files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'")
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		origin := r.Header.Get("Origin")
		if (host != "127.0.0.1" && host != "localhost") || (origin != "" && origin != "http://"+r.Host) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			reply(w, http.StatusForbidden, fault{"DENIED", "仅允许本机同源访问"})
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func decode(w http.ResponseWriter, r *http.Request, body any) bool {
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || kind != "application/json" {
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
	d.DisallowUnknownFields()
	return d.Decode(body) == nil && d.Decode(new(any)) == io.EOF
}

type fault struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func problem(w http.ResponseWriter, err error) {
	status, p := http.StatusBadRequest, fault{"INVALID", "请检查参数和 IPv4 地址格式"}
	var conflict *domain.Conflict
	switch {
	case errors.As(err, &conflict):
		status, p = 409, fault{"CONFLICT", "主机资源冲突，涉及 " + strings.Join([]string{conflict.Owner, conflict.Other}, " 与 ")}
	case errors.Is(err, application.ErrMissing):
		status, p = 404, fault{"UNKNOWN", "找不到指定资源"}
	case errors.Is(err, application.ErrStale):
		status, p = 409, fault{"STALE", "配置已更新，请刷新后重试"}
	case errors.Is(err, application.ErrNode):
		status, p = 422, fault{"NODE", "节点已失效或不在绑定范围内"}
	case errors.Is(err, subscription.ErrInvalid):
		status, p = 422, fault{"SOURCE", "样本读取或解析失败，已保留上次有效快照"}
	case errors.Is(err, application.ErrApply):
		status, p = 503, fault{"APPLY", "模拟验证失败，请检查生效版本"}
	case errors.Is(err, application.ErrSave):
		status, p = 503, fault{"STORAGE", "本地状态写入失败，请检查存储后重试同步"}
	}
	slog.Warn("request failed", "code", p.Code, "status", status)
	reply(w, status, p)
}
func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if json.NewEncoder(w).Encode(body) != nil {
		slog.Warn("response interrupted")
	}
}
