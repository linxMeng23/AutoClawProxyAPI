package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"autoclaw2api/internal/accounts"
	"autoclaw2api/internal/config"
	"autoclaw2api/internal/proxypool"
)

func TestOverviewUsesRuntimeListenOnly(t *testing.T) {
	mgr, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	saved := mgr.Get()
	pool, proxies := &accounts.Pool{}, &proxypool.Manager{}
	s := NewServer(mgr, pool, accounts.NewRouter(mgr, pool, proxies, nil), proxies, nil, nil)
	const runtimeAddr = "[::1]:9043"
	req := httptest.NewRequest(http.MethodGet, "/api/admin/overview", nil)
	req.Host = "example.test:1234"
	active := req.WithContext(context.WithValue(req.Context(), http.ServerContextKey, &http.Server{Addr: runtimeAddr}))
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		request *http.Request
		listen  string
		port    string
	}{
		{"overview", s.handleAdminOverview, active, runtimeAddr, "9043"},
		{"no server", s.handleAdminOverview, req, saved.Listen, saved.ListenPort()},
		{"settings", s.handleAdminGetSettings, active, saved.Listen, ""},
	} {
		rec := httptest.NewRecorder()
		tc.handler(rec, tc.request)
		var got struct{ Listen, Port string }
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK || got.Listen != tc.listen || got.Port != tc.port {
			t.Errorf("%s: status=%d listen=%q port=%q, want 200 %q %q", tc.name, rec.Code, got.Listen, got.Port, tc.listen, tc.port)
		}
	}
}
