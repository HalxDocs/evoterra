package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/HalxDocs/evoterra/internal/app"
	"github.com/HalxDocs/evoterra/internal/simulation"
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
	if code != 200 || len(body["presets"].([]any)) != len(simulation.Presets()) {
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

func TestAPIExportJSONIncludesConfigMetricsAndReproduceHint(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "scarce-resources", "seed": 77})
	id := created["id"].(string)
	_, _ = doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/step", map[string]any{"ticks": 15})
	code, body := doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/export?format=json", nil)
	if code != 200 {
		t.Fatalf("export: %d", code)
	}
	for _, key := range []string{"run", "config", "metrics", "reproduce"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("export missing %q: %+v", key, body)
		}
	}
	if body["reproduce"].(string) == "" {
		t.Fatal("reproduce hint must not be empty")
	}
	if len(body["metrics"].([]any)) == 0 {
		t.Fatal("metrics must be sampled after 15 ticks")
	}
}

func TestAPIWebServingSPAFallbackAndCSP(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/index.html", []byte("<html><body>EvoTerra</body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, _ := storage.Open(":memory:")
	defer store.Close()
	srv := httptest.NewServer(New(app.NewService(store), dir))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/analytics") // SPA route fallback
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("Content-Security-Policy") == "" {
		t.Fatalf("SPA fallback: status=%d csp=%q", resp.StatusCode, resp.Header.Get("Content-Security-Policy"))
	}
	resp2, err := http.Get(srv.URL + "/api/does-not-exist")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != 404 {
		t.Fatalf("unknown API route must be 404, got %d", resp2.StatusCode)
	}
}

func TestAPIWebServingWithoutBuild(t *testing.T) {
	srv := testServer(t) // webDir ""
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("no web build must return 404, got %d", resp.StatusCode)
	}
	var body map[string]map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if body["error"]["code"] != "no_web_build" {
		t.Fatalf("expected no_web_build code, got %+v", body)
	}
}

func TestAPIDebugSeedUsedWhenRequestOmitsSeed(t *testing.T) {
	store, _ := storage.Open(":memory:")
	defer store.Close()
	seed := int64(481029)
	srv := httptest.NewServer(New(app.NewService(store), "", WithDebugSeed(&seed)))
	defer srv.Close()
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "balanced-meadow"})
	if got := int64(created["seed"].(float64)); got != seed {
		t.Fatalf("seed = %d, want debug seed %d", got, seed)
	}
	// An explicit request seed always wins over the debug seed.
	_, created2 := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "balanced-meadow", "seed": 7})
	if got := int64(created2["seed"].(float64)); got != 7 {
		t.Fatalf("explicit seed = %d, want 7", got)
	}
}

func TestAPILineageEndpoint(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "fast-world", "seed": 21})
	id := created["id"].(string)
	_, _ = doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/step", map[string]any{"ticks": 60})
	_, snap := doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/snapshot", nil)
	orgs := snap["organisms"].([]any)
	if len(orgs) == 0 {
		t.Fatal("expected living organisms")
	}
	oid := int64(orgs[0].(map[string]any)["id"].(float64))
	code, body := doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/lineage/"+intStr(oid), nil)
	if code != 200 {
		t.Fatalf("lineage: %d %+v", code, body)
	}
	chain, ok := body["lineage"].([]any)
	if !ok || len(chain) == 0 {
		t.Fatalf("expected non-empty lineage chain, got %+v", body)
	}
	first := chain[0].(map[string]any)
	if int64(first["id"].(float64)) != oid {
		t.Fatalf("chain must start at the organism %d, got %+v", oid, first)
	}
	code, _ = doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/lineage/not-a-number", nil)
	if code != 400 {
		t.Fatalf("non-numeric organism id must be 400, got %d", code)
	}
	code, body = doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/lineage/999999", nil)
	if code != 200 || len(body["lineage"].([]any)) != 0 {
		t.Fatalf("unknown organism must yield empty chain: %d %+v", code, body)
	}
}

// TestAPIMissingRunReturns404OnEveryRoute keeps the error contract uniform.
func TestAPIMissingRunReturns404OnEveryRoute(t *testing.T) {
	srv := testServer(t)
	cases := []struct{ method, path string }{
		{"GET", "/api/runs/missing"},
		{"POST", "/api/runs/missing/start"},
		{"POST", "/api/runs/missing/pause"},
		{"POST", "/api/runs/missing/step"},
		{"POST", "/api/runs/missing/reset"},
		{"POST", "/api/runs/missing/save"},
		{"GET", "/api/runs/missing/snapshot"},
		{"GET", "/api/runs/missing/metrics"},
		{"GET", "/api/runs/missing/events"},
		{"GET", "/api/runs/missing/export"},
		{"GET", "/api/runs/missing/organisms/1"},
		{"GET", "/api/runs/missing/lineage/1"},
		{"GET", "/api/runs/missing/stream"},
	}
	for _, tc := range cases {
		req, _ := http.NewRequest(tc.method, srv.URL+tc.path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, err)
		}
		var body map[string]map[string]string
		_ = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if resp.StatusCode != 404 {
			t.Fatalf("%s %s: status %d, want 404", tc.method, tc.path, resp.StatusCode)
		}
		if body["error"]["code"] != "run_not_found" {
			t.Fatalf("%s %s: code %q, want run_not_found", tc.method, tc.path, body["error"]["code"])
		}
	}
}

func TestAPISweepEndpoint(t *testing.T) {
	srv := testServer(t)
	code, body := doJSON(t, "POST", srv.URL+"/api/sweeps", map[string]any{
		"preset": "fast-world", "seeds": 3, "first_seed": 5, "ticks": 30})
	if code != 200 {
		t.Fatalf("sweep: %d %+v", code, body)
	}
	runs := body["runs"].([]any)
	if len(runs) != 3 {
		t.Fatalf("expected 3 runs, got %d", len(runs))
	}
	summary := body["summary"].(map[string]any)
	if summary["seeds"].(float64) != 3 || summary["preset"] != "fast-world" {
		t.Fatalf("bad summary: %+v", summary)
	}
	code, body = doJSON(t, "POST", srv.URL+"/api/sweeps", map[string]any{"seeds": 200})
	if code != 400 || body["error"].(map[string]any)["code"] != "sweep_too_large" {
		t.Fatalf("oversized sweep must be 400 sweep_too_large: %d %+v", code, body)
	}
	code, body = doJSON(t, "POST", srv.URL+"/api/sweeps", map[string]any{"preset": "nope", "seeds": 2})
	if code != 400 || body["error"].(map[string]any)["code"] != "invalid_sweep" {
		t.Fatalf("unknown preset sweep must be 400 invalid_sweep: %d %+v", code, body)
	}
}

func TestAPIExportJSONIncludesEvents(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "fast-world", "seed": 3})
	id := created["id"].(string)
	_, _ = doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/step", map[string]any{"ticks": 50})
	_, body := doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/export?format=json", nil)
	events, ok := body["events"].([]any)
	if !ok || len(events) == 0 {
		t.Fatalf("export must include the event window, got %T", body["events"])
	}
	if _, ok := events[0].(map[string]any)["type"]; !ok {
		t.Fatalf("event missing type: %+v", events[0])
	}
}

// TestAPIWebServingRejectsPathTraversal ensures the SPA file server never
// escapes the configured web directory.
func TestAPIWebServingRejectsPathTraversal(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/index.html", []byte("<html>EvoTerra</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	store, _ := storage.Open(":memory:")
	defer store.Close()
	handler := New(app.NewService(store), dir)

	for _, target := range []string{"/../../etc/passwd", "/..%2f..%2fetc%2fpasswd", "/assets/../../../etc/passwd"} {
		req := httptest.NewRequest("GET", "http://127.0.0.1/", nil)
		req.URL.Path = target // bypass client-side path cleaning
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		body := rec.Body.String()
		if rec.Code == http.StatusOK || strings.Contains(body, "root:") {
			t.Fatalf("%s escaped the web dir: status=%d body=%q", target, rec.Code, body)
		}
	}
}

func TestAPICreateRunWithConfigOverride(t *testing.T) {
	srv := testServer(t)
	code, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{
		"preset": "balanced-meadow", "seed": 9,
		"config": map[string]any{
			"width": 800, "height": 600, "initial_organisms": 30, "max_organisms": 5000,
			"food_patches": 60, "food_capacity": 50, "food_regrowth_per_tick": 0.1,
			"energy_capacity": 100, "start_energy": 50, "reproduction_cost": 25,
			"min_repro_age": 20, "movement_cost_factor": 0.1, "eat_radius": 1.5,
			"eat_per_tick": 2, "metrics_every_n_ticks": 10, "season_period": 0,
			"season_min_factor": 0.25, "founder_jitter": false,
			"founder_genome": map[string]any{
				"speed": 0.7, "vision": 7, "metabolism": 0.15, "efficiency": 1,
				"reproduction_threshold": 65, "max_age": 900, "mutation_rate": 0.2,
			},
		},
	})
	if code != 201 {
		t.Fatalf("create with override: %d %+v", code, created)
	}
	cfg := created["config"].(map[string]any)
	if cfg["food_patches"].(float64) != 60 {
		t.Fatalf("override not applied: %+v", cfg)
	}
	if cfg["founder_genome"].(map[string]any)["mutation_rate"].(float64) != 0.2 {
		t.Fatalf("nested override not applied: %+v", cfg["founder_genome"])
	}
}

// TestAPICreateRunRejectsOversizedBody: request bodies are capped at 1 MiB,
// so a huge payload fails decoding with a structured 400, never OOM.
func TestAPICreateRunRejectsOversizedBody(t *testing.T) {
	srv := testServer(t)
	huge := `{"name":"` + strings.Repeat("x", 2<<20) + `","preset":"balanced-meadow"}`
	resp, err := http.Post(srv.URL+"/api/runs", "application/json", strings.NewReader(huge))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("oversized body: status %d, want 400", resp.StatusCode)
	}
	var body map[string]map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if body["error"]["code"] != "invalid_json" {
		t.Fatalf("expected invalid_json, got %+v", body)
	}
}

func TestAPIStatsEndpoint(t *testing.T) {
	srv := testServer(t)
	code, body := doJSON(t, "GET", srv.URL+"/api/stats", nil)
	if code != 200 {
		t.Fatalf("stats: %d %+v", code, body)
	}
	for _, key := range []string{"runs", "snapshots", "metrics", "events"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("stats missing %q: %+v", key, body)
		}
	}
	_, _ = doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "balanced-meadow", "seed": 2})
	_, body = doJSON(t, "GET", srv.URL+"/api/stats", nil)
	if body["runs"].(float64) != 1 {
		t.Fatalf("stats must count the created run: %+v", body)
	}
}

func TestAPISnapshotIncludesSpeciesRegistry(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "balanced-meadow", "seed": 4})
	id := created["id"].(string)
	_, snap := doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/snapshot", nil)
	species, ok := snap["species"].([]any)
	if !ok || len(species) == 0 {
		t.Fatalf("snapshot must expose the species registry, got %T", snap["species"])
	}
	first := species[0].(map[string]any)
	if first["id"] != "sp-1" {
		t.Fatalf("founding species id = %v, want sp-1", first["id"])
	}
	if _, ok := first["founder_genome"].(map[string]any); !ok {
		t.Fatalf("species record must include its founding genome: %+v", first)
	}
}

// TestAPIMethodNotAllowed: known routes reject the wrong method with 405.
func TestAPIMethodNotAllowed(t *testing.T) {
	srv := testServer(t)
	cases := []struct{ method, path string }{
		{"POST", "/api/health"},
		{"DELETE", "/api/runs"},
		{"PUT", "/api/runs/x"},
	}
	for _, tc := range cases {
		req, _ := http.NewRequest(tc.method, srv.URL+tc.path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s: status %d, want 405", tc.method, tc.path, resp.StatusCode)
		}
	}
	// A wrong method on a nested route falls to the /api/ fallback: a
	// structured 404 rather than an HTML page or a panic.
	req, _ := http.NewRequest("GET", srv.URL+"/api/runs/x/start", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET on a POST-only nested route: status %d, want 404", resp.StatusCode)
	}
	var body map[string]map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if body["error"]["code"] != "not_found" {
		t.Fatalf("expected structured not_found, got %+v", body)
	}
}

// BenchmarkSnapshotOf1000Organisms measures building one render snapshot
// (deep copies + hash) at a typical population.
func BenchmarkSnapshotOf1000Organisms(b *testing.B) {
	store, err := storage.Open(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()
	svc := app.NewService(store)
	cfg := simulation.DefaultWorldConfig()
	cfg.InitialOrganisms = 1000
	cfg.FoodPatches = 300
	run, err := svc.CreateRun("bench", "balanced-meadow", 1, &cfg)
	if err != nil {
		b.Fatal(err)
	}
	if err := run.Step(50); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := snapshotOf(run); err != nil {
			b.Fatal(err)
		}
	}
}

func TestAPICORSPreflightOnlyForLocalOrigins(t *testing.T) {
	srv := testServer(t)
	req, _ := http.NewRequest(http.MethodOptions, srv.URL+"/api/runs", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status %d, want 204", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("ACAO = %q for local origin", got)
	}
	if resp.Header.Get("Access-Control-Allow-Methods") == "" {
		t.Fatal("preflight must advertise allowed methods")
	}

	// A remote origin gets no CORS grant (localhost tool boundary).
	req, _ = http.NewRequest(http.MethodOptions, srv.URL+"/api/runs", nil)
	req.Header.Set("Origin", "https://evil.example")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("remote origin must not receive ACAO, got %q", got)
	}
}

func TestAPICreateRunRejectsOverlongName(t *testing.T) {
	srv := testServer(t)
	code, body := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{
		"name": strings.Repeat("x", 121), "preset": "balanced-meadow", "seed": 1})
	if code != 400 || body["error"].(map[string]any)["code"] != "invalid_name" {
		t.Fatalf("overlong name: %d %+v", code, body)
	}
}

func TestAPISweepDefaultsWhenOmitted(t *testing.T) {
	srv := testServer(t)
	code, body := doJSON(t, "POST", srv.URL+"/api/sweeps", map[string]any{"preset": "balanced-meadow"})
	if code != 200 {
		t.Fatalf("sweep: %d %+v", code, body)
	}
	sum := body["summary"].(map[string]any)
	if sum["seeds"].(float64) != 5 || sum["ticks"].(float64) != 200 {
		t.Fatalf("defaults not applied: %+v", sum)
	}
}

func TestAPIMarksRebuiltRuns(t *testing.T) {
	store, _ := storage.Open(":memory:")
	defer store.Close()
	svc := app.NewService(store)
	if _, err := svc.CreateRun("unsaved", "balanced-meadow", 3, nil); err != nil {
		t.Fatal(err)
	}
	// A fresh service over the same store restores the run without a snapshot.
	rehydrated := app.NewService(store)
	if err := rehydrated.LoadPersisted(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(rehydrated, ""))
	defer srv.Close()
	_, body := doJSON(t, "GET", srv.URL+"/api/runs", nil)
	runs := body["runs"].([]any)
	if len(runs) != 1 || runs[0].(map[string]any)["rebuilt"] != true {
		t.Fatalf("expected one rebuilt run, got %+v", runs)
	}
}

func TestAPISweepWithConfigOverride(t *testing.T) {
	srv := testServer(t)
	cfg := simulation.DefaultWorldConfig()
	cfg.InitialOrganisms = 0
	cfg.FoodPatches = 1
	code, body := doJSON(t, "POST", srv.URL+"/api/sweeps", map[string]any{
		"preset": "balanced-meadow", "seeds": 2, "ticks": 10, "config": cfg})
	if code != 200 {
		t.Fatalf("sweep with config: %d %+v", code, body)
	}
	for _, r := range body["runs"].([]any) {
		if row := r.(map[string]any); row["population"].(float64) != 0 {
			t.Fatalf("override not applied: %+v", row)
		}
	}
	bad := simulation.DefaultWorldConfig()
	bad.Width = 1
	code, body = doJSON(t, "POST", srv.URL+"/api/sweeps", map[string]any{"seeds": 1, "config": bad})
	if code != 400 {
		t.Fatalf("invalid sweep config must be 400: %d %+v", code, body)
	}
}

func TestAPIExportConfigIsReusable(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "fast-world", "seed": 8})
	id := created["id"].(string)
	code, exported := doJSON(t, "GET", srv.URL+"/api/runs/"+id+"/export?format=config", nil)
	if code != 200 {
		t.Fatalf("config export: %d", code)
	}
	if exported["food_patches"].(float64) != created["config"].(map[string]any)["food_patches"].(float64) {
		t.Fatalf("exported config differs from the run config: %+v", exported)
	}
	// Round-trip: the exported config can create a new run unchanged.
	code, recreated := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "balanced-meadow", "seed": 9, "config": exported})
	if code != 201 {
		t.Fatalf("re-create from exported config: %d %+v", code, recreated)
	}
	if recreated["config"].(map[string]any)["food_patches"] != exported["food_patches"] {
		t.Fatal("round-tripped config lost values")
	}
}

func TestAPIImportSnapshotRoundTrip(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "fast-world", "seed": 15})
	id := created["id"].(string)
	_, _ = doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/step", map[string]any{"ticks": 25})

	// Export the restorable engine state document.
	resp, err := http.Get(srv.URL + "/api/runs/" + id + "/state")
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	// Import it back as a new run.
	resp, err = http.Post(srv.URL+"/api/runs/import", "application/json", bytes.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	var imported map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&imported)
	resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("import: %d %+v", resp.StatusCode, imported)
	}
	if imported["tick"].(float64) != 25 || imported["preset"] != "imported" || imported["seed"].(float64) != 15 {
		t.Fatalf("imported run metadata wrong: %+v", imported)
	}

	// Garbage is rejected with a stable code, and the run list is unchanged.
	resp, _ = http.Post(srv.URL+"/api/runs/import", "application/json", strings.NewReader("{}"))
	var body map[string]map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	resp.Body.Close()
	if resp.StatusCode != 400 || body["error"]["code"] != "invalid_snapshot" {
		t.Fatalf("garbage import: %d %+v", resp.StatusCode, body)
	}
}

// TestAPIConcurrentReadsDuringStepping exercises the run lock from many
// readers while the world advances (meaningful under -race).
func TestAPIConcurrentReadsDuringStepping(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "fast-world", "seed": 2})
	id := created["id"].(string)

	done := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() {
			for j := 0; j < 15; j++ {
				resp, err := http.Get(srv.URL + "/api/runs/" + id + "/snapshot")
				if err != nil {
					done <- err
					return
				}
				var body map[string]any
				_ = json.NewDecoder(resp.Body).Decode(&body)
				resp.Body.Close()
				if _, ok := body["organisms"]; !ok {
					done <- errMissingOrganisms
					return
				}
			}
			done <- nil
		}()
	}
	for i := 0; i < 5; i++ {
		if code, _ := doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/step", map[string]any{"ticks": 4}); code != 200 {
			t.Fatalf("step %d failed", i)
		}
	}
	for i := 0; i < 8; i++ {
		if err := <-done; err != nil {
			t.Fatalf("concurrent reader: %v", err)
		}
	}
}

var errMissingOrganisms = fmt.Errorf("snapshot missing organisms")

// TestAPIStreamAdvancesAfterStep proves the SSE stream is live, not a
// one-shot dump: after stepping the world, later events show a higher tick.
func TestAPIStreamAdvancesAfterStep(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{"preset": "balanced-meadow", "seed": 5})
	id := created["id"].(string)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/runs/"+id+"/stream", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	defer resp.Body.Close()

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64<<10), 4<<20)
	readTick := func() (uint64, bool) {
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			var snap struct {
				Tick uint64 `json:"tick"`
			}
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &snap); err != nil {
				t.Fatalf("bad SSE data: %v", err)
			}
			return snap.Tick, true // tick 0 is a valid initial value
		}
		return 0, false
	}

	first, ok := readTick()
	if !ok {
		t.Fatal("no initial event received")
	}
	// Advance the world *after* the first event so the next ones must differ.
	if code, _ := doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/step", map[string]any{"ticks": 3}); code != 200 {
		t.Fatalf("step failed: %d", code)
	}
	for i := 0; i < 25; i++ { // ~5s of 200ms events
		if tick, ok := readTick(); ok && tick > first {
			return // stream advanced: live
		}
	}
	t.Fatalf("stream never advanced past tick %d", first)
}

// TestAPIExportCSVMatchesCLIGolden pins the two CSV writers together: for the
// same seed/preset/ticks the API export must equal the CLI golden artifact
// byte-for-byte, so duplicated formatting code cannot drift silently.
func TestAPIExportCSVMatchesCLIGolden(t *testing.T) {
	srv := testServer(t)
	_, created := doJSON(t, "POST", srv.URL+"/api/runs", map[string]any{
		"preset": "balanced-meadow", "seed": 481029})
	id := created["id"].(string)
	if code, _ := doJSON(t, "POST", srv.URL+"/api/runs/"+id+"/step", map[string]any{"ticks": 500}); code != 200 {
		t.Fatalf("step failed: %d", code)
	}
	resp, err := http.Get(srv.URL + "/api/runs/" + id + "/export?format=csv")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	got, _ := io.ReadAll(resp.Body)
	want, err := os.ReadFile("../../testdata/balanced-meadow-481029-500.csv")
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if !bytes.Equal(got, want) {
		gl, wl := bytes.Split(got, []byte("\n")), bytes.Split(want, []byte("\n"))
		for i := 0; i < len(gl) && i < len(wl); i++ {
			if !bytes.Equal(gl[i], wl[i]) {
				t.Fatalf("CSV drift at line %d:\n api: %s\n cli: %s", i+1, gl[i], wl[i])
			}
		}
		t.Fatalf("CSV drift: api %d lines, cli golden %d lines", len(gl), len(wl))
	}
}
