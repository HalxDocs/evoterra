package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/HalxDocs/evoterra/internal/app"
	"github.com/HalxDocs/evoterra/internal/storage"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	store, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	svc := app.NewService(store)
	srv := httptest.NewServer(New(svc, ""))
	t.Cleanup(srv.Close)
	return srv
}

func doJSON(t *testing.T, method, url string, body any) (int, map[string]any) {
	t.Helper()
	var buf *bytes.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		buf = bytes.NewReader(data)
	} else {
		buf = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, url, buf)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestAPIFullLifecycle(t *testing.T) {
	srv := testServer(t)
	code, health := doJSON(t, "GET", srv.URL+"/api/health", nil)
	if code != 200 || health["status"] != "ok" {
		t.Fatalf("health: %d %+v", code, health)
	}
	code, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{
		"name": "Meadow-01", "preset": "balanced-meadow", "seed": 481029})
	if code != 201 {
		t.Fatalf("create: %d %+v", code, created)
	}
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("missing run id: %+v", created)
	}
	// step 10 ticks while paused, read snapshot
	code, _ = doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/step", map[string]any{"ticks": 10})
	if code != 200 {
		t.Fatalf("step: %d", code)
	}
	code, snap := doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/snapshot", nil)
	if code != 200 || snap["tick"].(float64) != 10 {
		t.Fatalf("snapshot tick: %d %+v", code, snap["tick"])
	}
	orgs, _ := snap["organisms"].([]any)
	if len(orgs) == 0 {
		t.Fatal("snapshot must contain organisms")
	}
	first := orgs[0].(map[string]any)
	oid := first["id"].(float64)
	code, detail := doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/organisms/"+intStr(int64(oid)), nil)
	if code != 200 {
		t.Fatalf("organism detail: %d %+v", code, detail)
	}
	// start/pause/save/metrics/events/export/reset
	code, _ = doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/start", map[string]any{"ticks_per_second": 200})
	if code != 200 {
		t.Fatalf("start: %d", code)
	}
	time.Sleep(120 * time.Millisecond)
	code, paused := doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/pause", nil)
	if code != 200 || paused["status"] != "paused" {
		t.Fatalf("pause: %d %+v", code, paused)
	}
	code, saved := doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/save", nil)
	if code != 200 || saved["checksum"] == "" {
		t.Fatalf("save: %d %+v", code, saved)
	}
	code, metrics := doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/metrics", nil)
	if code != 200 || len(metrics["metrics"].([]any)) == 0 {
		t.Fatalf("metrics: %d %+v", code, metrics)
	}
	code, _ = doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/events", nil)
	if code != 200 {
		t.Fatalf("events: %d", code)
	}
	code, _ = doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/export?format=csv", nil)
	if code != 200 {
		t.Fatalf("export csv: %d", code)
	}
	code, reset := doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/reset", nil)
	if code != 200 || reset["tick"].(float64) != 0 {
		t.Fatalf("reset: %d %+v", code, reset)
	}
}

func intStr(v int64) string { return strconv.FormatInt(v, 10) }

func TestAPIValidationErrors(t *testing.T) {
	srv := testServer(t)
	code, body := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "nope", "seed": 1})
	if code != 400 || body["error"].(map[string]any)["code"] != "unknown_preset" {
		t.Fatalf("unknown preset: %d %+v", code, body)
	}
	code, body = doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{
		"preset": "balanced-meadow", "seed": 1,
		"config": map[string]any{"width": 5}})
	if code != 400 {
		t.Fatalf("invalid config must be 400: %d %+v", code, body)
	}
	code, _ = doJSON(t, "GET", srv.URL+"/api/runs/missing/snapshot", nil)
	if code != 404 {
		t.Fatalf("missing run must be 404: %d", code)
	}
	code, body = doJSON(t, "GET", srv.URL+"/api/presets", nil)
	if code != 200 || len(body["presets"].([]any)) != 5 {
		t.Fatalf("presets: %d %+v", code, body)
	}
	_, list := doJSON(t, "GET", srv.URL+"/api/runs", nil)
	if len(list["runs"].([]any)) != 0 {
		t.Fatal("failed creates must not register runs")
	}
}

func TestAPIStreamSSEDeliversSnapshots(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "balanced-meadow", "seed": 5})
	id := created["id"].(string)
	req, _ := http.NewRequest("GET", srv.URL+"/api/runs/"+id+"/stream", nil)
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()
	resp, err := http.DefaultClient.Do(req.WithContext(ctx))
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("want text/event-stream, got %q", ct)
	}
	buf := make([]byte, 4096)
	n, _ := resp.Body.Read(buf)
	payload := string(buf[:n])
	if !strings.Contains(payload, "event: snapshot") || !strings.Contains(payload, `"run_id":"`+id+`"`) {
		t.Fatalf("unexpected SSE payload: %q", payload)
	}
}

func TestAPIStepLimitsAndSpeedValidation(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "balanced-meadow", "seed": 6})
	id := created["id"].(string)
	if code, _ := doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/step", map[string]any{"ticks": 100000}); code != 400 {
		t.Fatalf("oversized step must be 400, got %d", code)
	}
	if code, _ := doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/start", map[string]any{"ticks_per_second": 99999}); code != 400 {
		t.Fatalf("oversized speed must be 400, got %d", code)
	}
	if code, _ := doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/pause", nil); code != 200 {
		t.Fatalf("pause idle run must be 200, got %d", code)
	}
}
