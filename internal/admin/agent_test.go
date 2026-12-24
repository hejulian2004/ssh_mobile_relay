package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAgentRoutesRequireAdmin(t *testing.T) {
	s := NewServer(Config{})
	defer s.Close()
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/admin/v1/agent/accounts", nil))
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
	req := httptest.NewRequest("POST", "/api/admin/v1/agent/accounts/acct-1/destroy", nil)
	req.Header.Set("Origin", "https://other.example")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}

func TestAgentForwardsOnlyManagementCredentials(t *testing.T) {
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "Bearer internal" || r.URL.RequestURI() != "/internal/agent/v1/accounts/acct-1/destroy?delete_volume=true" {
			t.Error("unexpected management request")
		}
		w.Write([]byte(`{"status":"destroyed"}`))
	}))
	defer gw.Close()
	s := NewServer(Config{AgentGatewayURL: gw.URL, AgentInternalToken: "internal"})
	defer s.Close()
	req := httptest.NewRequest("POST", agentPrefix+"accounts/acct-1/destroy?delete_volume=true", nil)
	req.Header.Set("Cookie", "browser")
	w := httptest.NewRecorder()
	s.agentHandler(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}

// TestAgentHandlerFailClosedCases verifies unconfigured gateway, invalid account IDs,
// upstream redirects, non-200 statuses, invalid JSON, and transport failures all fail closed.
func TestAgentHandlerFailClosedCases(t *testing.T) {
	unconfigured := NewServer(Config{})
	defer unconfigured.Close()
	w := httptest.NewRecorder()
	unconfigured.agentHandler(w, httptest.NewRequest(http.MethodGet, agentPrefix+"accounts", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when unconfigured, got %d", w.Code)
	}

	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/internal/agent/v1/redirect":
			http.Redirect(w, r, "/internal/agent/v1/accounts", http.StatusFound)
		case "/internal/agent/v1/bad-status":
			http.Error(w, "boom", http.StatusBadGateway)
		case "/internal/agent/v1/bad-json":
			_, _ = w.Write([]byte("{not-json"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer gw.Close()
	s := NewServer(Config{AgentGatewayURL: gw.URL, AgentInternalToken: "internal"})
	defer s.Close()

	badAcct := httptest.NewRequest(http.MethodPost, agentPrefix+"accounts/invalid/stop", nil)
	badAcct.SetPathValue("account", "invalid")
	w = httptest.NewRecorder()
	s.agentHandler(w, badAcct)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid account id, got %d", w.Code)
	}

	for _, path := range []string{"redirect", "bad-status", "bad-json"} {
		w = httptest.NewRecorder()
		s.agentHandler(w, httptest.NewRequest(http.MethodGet, agentPrefix+path, nil))
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s: expected 503, got %d", path, w.Code)
		}
	}

	dead := NewServer(Config{AgentGatewayURL: "http://127.0.0.1:1", AgentInternalToken: "internal"})
	defer dead.Close()
	w = httptest.NewRecorder()
	dead.agentHandler(w, httptest.NewRequest(http.MethodGet, agentPrefix+"accounts", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on unreachable gateway, got %d", w.Code)
	}
}
