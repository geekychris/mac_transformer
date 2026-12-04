package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/geekychris/mac_transformer/internal/core"
	"github.com/geekychris/mac_transformer/internal/plugin"
)

const testToken = "test-token"

func authed(r *http.Request) *http.Request {
	r.Header.Set("Authorization", "Bearer "+testToken)
	return r
}

// helper — spin up a Server with the minimum bits to serve read-only
// endpoints. The queue is real but empty; the registry has no plugins.
func newTestServer() *Server {
	reg, _ := plugin.Load(context.Background(), nil)
	store, _ := core.LoadStore()
	dispatcher := &core.Dispatcher{Registry: reg, Config: store}
	queue := core.NewQueue(dispatcher, nil)
	return &Server{Queue: queue, Registry: reg, Store: store, Token: testToken}
}

func TestServer_Health(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("GET", "/health", nil)
	req = authed(req)
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("status: %d", w.Code)
	}
	var body map[string]any
	_ = json.NewDecoder(w.Body).Decode(&body)
	if body["ok"] != true {
		t.Errorf("no ok field: %v", body)
	}
	if _, ok := body["queue_pending"]; !ok {
		t.Errorf("no queue_pending field: %v", body)
	}
}

func TestServer_ListJobsEmpty(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("GET", "/jobs", nil)
	req = authed(req)
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("status: %d", w.Code)
	}
	if !strings.HasPrefix(strings.TrimSpace(w.Body.String()), "[") {
		t.Errorf("expected JSON array: %s", w.Body.String())
	}
}

func TestServer_TransformRejectsRelativePath(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("POST", "/transform",
		bytes.NewReader([]byte(`{"path":"relative.md","outputs":["pdf"]}`)))
	req.Header.Set("Content-Type", "application/json")
	req = authed(req)
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status: %d, body: %s", w.Code, w.Body.String())
	}
}

func TestServer_CancelNotFound(t *testing.T) {
	s := newTestServer()
	req := httptest.NewRequest("POST", "/jobs/nonexistent/cancel", nil)
	req = authed(req)
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status: %d", w.Code)
	}
}

// MACT-3: the localhost API must not be drivable by arbitrary web pages.
func TestServer_RefusesUnauthenticatedAndCrossOrigin(t *testing.T) {
	s := newTestServer()
	h := s.routes()

	t.Run("no wildcard CORS header", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		req.Header.Set("Origin", "https://evil.example")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want it absent", got)
		}
	})

	t.Run("request without token is 401", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/jobs", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("GET /jobs without token: status = %d, want 401", w.Code)
		}
	})
}

func TestServer_TokenAccepted(t *testing.T) {
	h := newTestServer().routes()
	for name, auth := range map[string]string{"wrong": "Bearer nope", "no-scheme": testToken, "empty": ""} {
		req := httptest.NewRequest("GET", "/jobs", nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", name, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, authed(httptest.NewRequest("GET", "/jobs", nil)))
	if w.Code != http.StatusOK {
		t.Errorf("valid token: status = %d, want 200", w.Code)
	}
}

func TestServer_EmptyServerTokenFailsClosed(t *testing.T) {
	s := newTestServer()
	s.Token = ""
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, httptest.NewRequest("GET", "/jobs", nil))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
}
