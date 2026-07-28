package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/JeremiahDMoore/fab2-go-project/internal/audit"
	"github.com/JeremiahDMoore/fab2-go-project/internal/fab"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	log, err := audit.New(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatalf("audit.New() error = %v", err)
	}
	return NewServer(fab.NewService(log), filepath.Join(t.TempDir(), "missing-web"), nil).Handler()
}

func TestOverviewEndpoint(t *testing.T) {
	t.Parallel()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/overview", nil)

	testHandler(t).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var response map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("response JSON error = %v", err)
	}
	if response["toolsTotal"].(float64) != 5 {
		t.Fatalf("toolsTotal = %v, want 5", response["toolsTotal"])
	}
}

func TestCommandRequiresIdempotencyKey(t *testing.T) {
	t.Parallel()
	body := bytes.NewBufferString(`{"command":"start","actor":"test"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/tools/MET-03/commands", body)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	testHandler(t).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestCreateExperiment(t *testing.T) {
	t.Parallel()
	body := bytes.NewBufferString(`{
		"name":"CD verification",
		"recipe":"cd_sweep_v2",
		"owner":"Metrology",
		"priority":"high",
		"toolIds":["MET-03"]
	}`)
	request := httptest.NewRequest(http.MethodPost, "/api/experiments", body)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	testHandler(t).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
}

func TestSecurityHeadersAndSameOriginAPI(t *testing.T) {
	t.Parallel()
	request := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	request.Header.Set("Origin", "https://untrusted.example")
	recorder := httptest.NewRecorder()

	testHandler(t).ServeHTTP(recorder, request)

	if recorder.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("Content-Security-Policy header is missing")
	}
	if origin := recorder.Header().Get("Access-Control-Allow-Origin"); origin != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want empty", origin)
	}
}

func TestStaticFilesStayInsideWebRoot(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	webDir := filepath.Join(root, "web")
	if err := os.MkdirAll(webDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("safe index"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "secret.txt"), []byte("do not serve"), 0o600); err != nil {
		t.Fatal(err)
	}

	log, err := audit.New(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	handler := NewServer(fab.NewService(log), webDir, nil).Handler()
	request := httptest.NewRequest(http.MethodGet, "/..%5csecret.txt", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if bytes.Contains(recorder.Body.Bytes(), []byte("do not serve")) {
		t.Fatal("static handler served a file outside the web root")
	}
}

func TestRejectsMultipleJSONValues(t *testing.T) {
	t.Parallel()
	body := bytes.NewBufferString(`{"name":"one","recipe":"r","toolIds":["MET-03"]} {"extra":true}`)
	request := httptest.NewRequest(http.MethodPost, "/api/experiments", body)
	recorder := httptest.NewRecorder()

	testHandler(t).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
