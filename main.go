// idash: ISUCON 練習用ポータル。ブラウザからベンチを Enqueue し、結果とログを見る。
package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", ":9000", "listen address")
	configPath := flag.String("config", "config.json", "config.json のパス")
	dataDir := flag.String("data", "data", "ジョブとログを保存するディレクトリ")
	flag.Parse()

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.BenchIP == "" {
		cfg.BenchIP = detectPrivateIP()
	}
	store, err := OpenStore(*dataDir)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	runner := NewRunner(store, cfg.WorkDir, cfg.ResultFile)
	go runner.Loop()
	srv := NewServer(NewPortal(cfg, store, runner), webDist())
	log.Printf("idash: contest=%s title=%q targets=%d bench_ip=%s listen=%s", cfg.Contest, cfg.Title, len(cfg.Targets), cfg.BenchIP, *addr)
	log.Fatal(http.ListenAndServe(*addr, srv))
}
