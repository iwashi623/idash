package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := LoadConfig(writeConfig(t, `{"contest":"isucon14","targets":[{"name":"i1","ip":"127.0.0.1"},{"name":"i2","ip":"10.0.0.2"}],"work_dir":"/home/isucon"}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Title == "" || cfg.BenchCmd == "" || cfg.BenchCmdRemote == "" {
		t.Fatalf("defaults not filled: %+v", cfg)
	}
	if cfg.BenchIP != "" {
		t.Fatalf("LoadConfig must not detect IP: %q", cfg.BenchIP)
	}
	cfg.BenchIP = "10.0.0.1"
	if got := cfg.CommandFor(cfg.Targets[0]); got != cfg.BenchCmd {
		t.Fatalf("local target: %q", got)
	}
	got := cfg.CommandFor(cfg.Targets[1])
	if !strings.Contains(got, "--addr 10.0.0.2:443") || !strings.Contains(got, "http://10.0.0.1:12346") {
		t.Fatalf("remote target: %q", got)
	}
}

func TestLoadConfigResultFileAbs(t *testing.T) {
	cfg, err := LoadConfig(writeConfig(t, `{"contest":"isucon7-qualify","work_dir":"/home/isucon"}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ResultFile != "/home/isucon/isubata/bench/result.json" {
		t.Fatalf("result file: %q", cfg.ResultFile)
	}
	if len(cfg.Targets) != 1 || !cfg.Targets[0].IsLocal() {
		t.Fatalf("default target: %+v", cfg.Targets)
	}
	cfg, err = LoadConfig(writeConfig(t, `{"contest":"isucon13"}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ResultFile != "/tmp/result.json" {
		t.Fatalf("absolute result file changed: %q", cfg.ResultFile)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	if _, err := LoadConfig(writeConfig(t, `{"contest":"nope"}`)); err == nil {
		t.Fatal("unknown contest must fail")
	}
	if _, err := LoadConfig(writeConfig(t, `{"contest":"custom"}`)); err == nil {
		t.Fatal("custom without bench_cmd must fail")
	}
	if _, err := LoadConfig(writeConfig(t, `{"contest":"custom","bench_cmd":"true"}`)); err != nil {
		t.Fatalf("custom with bench_cmd: %v", err)
	}
}
