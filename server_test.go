package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

var testWeb = fstest.MapFS{"index.html": {Data: []byte("<html>idash</html>")}}

// testServer は実 bash でベンチコマンドを回す統合テスト用のサーバーを作る。
func testServer(t *testing.T, benchCmd string) (*Server, *Store) {
	t.Helper()
	dir := t.TempDir()
	q := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	cfgPath := writeConfig(t, `{"contest":"custom","targets":[{"name":"i1","ip":"127.0.0.1"},{"name":"i2","ip":"10.0.0.2"}],"bench_cmd":`+q(benchCmd)+`,"bench_cmd_remote":"echo remote {{ip}} from {{bench_ip}}","work_dir":`+q(dir)+`,"bench_ip":"10.0.0.1"}`)
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	st, err := OpenStore(filepath.Join(dir, "data"))
	if err != nil {
		t.Fatal(err)
	}
	r := NewRunner(st, cfg.WorkDir, cfg.ResultFile)
	go r.Loop()
	return NewServer(NewPortal(cfg, st, r), testWeb), st
}

func do(t *testing.T, s *Server, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	var m map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	return w.Code, m
}

func waitStatus(t *testing.T, s *Server, id string, want string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		_, m := do(t, s, "GET", "/api/jobs/"+id, "")
		job := m["job"].(map[string]any)
		if job["status"] == want {
			return m
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("job %s did not reach %s", id, want)
	return nil
}

func TestEnqueueAndFinish(t *testing.T) {
	s, _ := testServer(t, `echo "line 1"; echo '{"pass":true,"score":42,"messages":[]}'`)
	code, m := do(t, s, "POST", "/api/jobs", `{"target_index":0,"enqueued_by":"kensho"}`)
	if code != 201 {
		t.Fatalf("code %d %v", code, m)
	}
	job := m["job"].(map[string]any)
	if job["status"] != "PENDING" || job["enqueued_by"] != "kensho" {
		t.Fatalf("job %v", job)
	}
	res := waitStatus(t, s, "1", "FINISHED")
	r := res["job"].(map[string]any)["result"].(map[string]any)
	if r["passed"] != true || r["score"].(float64) != 42 {
		t.Fatalf("result %v", r)
	}
	if _, ok := r["messages"].([]any); !ok {
		t.Fatalf("messages must be an array, got %v", r["messages"])
	}
	if !strings.Contains(res["stdout"].(string), "line 1") {
		t.Fatalf("stdout %q", res["stdout"])
	}
	code, m = do(t, s, "GET", "/api/jobs?status=4", "")
	if code != 200 || len(m["jobs"].([]any)) != 1 {
		t.Fatalf("list by code %d %v", code, m)
	}
	code, m = do(t, s, "GET", "/api/jobs?status=PENDING", "")
	if code != 200 || len(m["jobs"].([]any)) != 0 {
		t.Fatalf("list by name %d %v", code, m)
	}
	if code, _ := do(t, s, "POST", "/api/jobs", `{"target_index":5}`); code != 400 {
		t.Fatalf("out of range target: %d", code)
	}
}

func TestRemoteCommandAndCancel(t *testing.T) {
	s, st := testServer(t, `sleep 30`)
	// 2 本入れると 2 本目は PENDING で待つ
	do(t, s, "POST", "/api/jobs", `{"target_index":0}`)
	_, m := do(t, s, "POST", "/api/jobs", `{"target_index":1}`)
	j2 := m["job"].(map[string]any)
	if j2["command"] != "echo remote 10.0.0.2 from 10.0.0.1" {
		t.Fatalf("remote command %q", j2["command"])
	}
	if j2["enqueued_by"] != "Unknown" {
		t.Fatalf("enqueued_by %v", j2["enqueued_by"])
	}
	waitStatus(t, s, "1", "RUNNING")
	if code, _ := do(t, s, "POST", "/api/jobs/2/cancel", ""); code != 200 {
		t.Fatalf("cancel pending: %d", code)
	}
	if j, _ := st.Get(2); j.Status != "CANCELLED" {
		t.Fatalf("job 2 %s", j.Status)
	}
	// 走行中のキャンセル。Start 直後の小さな窓で 409 になることがあるので少し待つ
	code := 0
	for i := 0; i < 20 && code != 200; i++ {
		code, _ = do(t, s, "POST", "/api/jobs/1/cancel", "")
		if code != 200 {
			time.Sleep(50 * time.Millisecond)
		}
	}
	if code != 200 {
		t.Fatalf("cancel running: %d", code)
	}
	waitStatus(t, s, "1", "CANCELLED")
	if code, _ := do(t, s, "POST", "/api/jobs/1/cancel", ""); code != 409 {
		t.Fatalf("cancel twice: %d", code)
	}
	if code, _ := do(t, s, "GET", "/api/jobs/99", ""); code != 404 {
		t.Fatalf("missing job: %d", code)
	}
	if code, _ := do(t, s, "POST", "/api/jobs/99/cancel", ""); code != 404 {
		t.Fatalf("cancel missing job: %d", code)
	}
}

func TestStaticHandler(t *testing.T) {
	get := func(h http.Handler, path string) (int, string) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Code, w.Body.String()
	}
	h := staticHandler(testWeb)
	if code, body := get(h, "/benchmark_jobs/3"); code != 200 || !strings.Contains(body, "idash") {
		t.Fatalf("spa fallback: %d %q", code, body)
	}
	if code, _ := get(h, "/"); code != 200 {
		t.Fatalf("root: %d", code)
	}
	if code, _ := get(staticHandler(fstest.MapFS{}), "/"); code != 503 {
		t.Fatalf("unbuilt web must be 503: %d", code)
	}
	s, _ := testServer(t, "true")
	if code, _ := do(t, s, "GET", "/api/nope", ""); code != 404 {
		t.Fatalf("unknown api: %d", code)
	}
}
