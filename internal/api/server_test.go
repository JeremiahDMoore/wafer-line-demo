package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
