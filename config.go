package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

//go:embed contests.json
var contestsFS embed.FS

// ContestDef は大会ごとの既定値(contests.json)。
type ContestDef struct {
	Title          string `json:"title"`
	BenchCmd       string `json:"bench_cmd"`
	BenchCmdRemote string `json:"bench_cmd_remote"`
	ResultFile     string `json:"result_file"`
}

// Config は config.json の内容。contest の既定値を bench_cmd 等で上書きできる。
type Config struct {
	Contest        string   `json:"contest"`
	Title          string   `json:"title,omitempty"`
	Targets        []Target `json:"targets"`
	BenchCmd       string   `json:"bench_cmd,omitempty"`
	BenchCmdRemote string   `json:"bench_cmd_remote,omitempty"`
	ResultFile     string   `json:"result_file,omitempty"` // LoadConfig 後は絶対パス
	WorkDir        string   `json:"work_dir,omitempty"`    // LoadConfig 後は絶対パス
	BenchIP        string   `json:"bench_ip,omitempty"`    // 空なら main が detectPrivateIP で埋める
}

func loadContests() (map[string]ContestDef, error) {
	b, err := contestsFS.ReadFile("contests.json")
	if err != nil {
		return nil, err
	}
	var m map[string]ContestDef
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("contests.json: %w", err)
	}
	return m, nil
}

// LoadConfig は config.json を読み、大会の既定値を埋め、パスを絶対にする。環境(NIC など)には触らない。
func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	contests, err := loadContests()
	if err != nil {
		return nil, err
	}
	def, ok := contests[cfg.Contest]
	if !ok {
		return nil, fmt.Errorf("未知の大会 key です: %q(contests.json を参照)", cfg.Contest)
	}
	if cfg.Title == "" {
		cfg.Title = def.Title
	}
	if cfg.BenchCmd == "" {
		cfg.BenchCmd = def.BenchCmd
	}
	if cfg.BenchCmdRemote == "" {
		cfg.BenchCmdRemote = def.BenchCmdRemote
	}
	if cfg.ResultFile == "" {
		cfg.ResultFile = def.ResultFile
	}
	if cfg.BenchCmd == "" {
		return nil, fmt.Errorf("大会 %q にはベンチコマンドの既定値が無いので bench_cmd を config.json に書いてください", cfg.Contest)
	}
	if len(cfg.Targets) == 0 {
		cfg.Targets = []Target{{Name: "local", IP: "127.0.0.1"}}
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = os.Getenv("HOME")
	}
	if cfg.WorkDir, err = filepath.Abs(cfg.WorkDir); err != nil {
		return nil, err
	}
	if cfg.ResultFile != "" && !filepath.IsAbs(cfg.ResultFile) {
		cfg.ResultFile = filepath.Join(cfg.WorkDir, cfg.ResultFile)
	}
	return &cfg, nil
}

// CommandFor は target に向けたベンチコマンドを返す。
func (c *Config) CommandFor(t Target) string {
	if t.IsLocal() || c.BenchCmdRemote == "" {
		return c.BenchCmd
	}
	r := strings.NewReplacer("{{ip}}", t.IP, "{{bench_ip}}", c.BenchIP)
	return r.Replace(c.BenchCmdRemote)
}

// detectPrivateIP はこのホストの最初の非ループバック IPv4 を返す(無ければ 127.0.0.1)。
func detectPrivateIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok && !ipn.IP.IsLoopback() && ipn.IP.To4() != nil {
			return ipn.IP.String()
		}
	}
	return "127.0.0.1"
}
