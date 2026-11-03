package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var errNotFound = errors.New("job not found")

// Store はジョブを data/jobs/<id>.json、ログを data/logs/<id>.log に保存する。
// 保存と読み出しだけを担い、状態遷移は Job のメソッド(job.go)に任せる。
type Store struct {
	dir  string
	mu   sync.Mutex
	jobs map[int]*Job
	next int
}

// OpenStore は保存先を用意し、既存のジョブを読み込む。
// 前回のプロセスが途中で止まったジョブ(PENDING / RUNNING)は再開できないので ERRORED にする。
func OpenStore(dir string) (*Store, error) {
	for _, d := range []string{filepath.Join(dir, "jobs"), filepath.Join(dir, "logs")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	s := &Store{dir: dir, jobs: map[int]*Job{}, next: 1}
	entries, err := os.ReadDir(filepath.Join(dir, "jobs"))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, "jobs", e.Name()))
		if err != nil {
			return nil, err
		}
		var j Job
		if err := json.Unmarshal(b, &j); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		if j.isActive() {
			j.errored("ポータルの再起動で走行が中断されました", now)
			j.UpdatedAt = now
			if err := s.write(&j); err != nil {
				return nil, err
			}
		}
		s.jobs[j.ID] = &j
		if j.ID >= s.next {
			s.next = j.ID + 1
		}
	}
	return s, nil
}

func (s *Store) write(j *Job) error {
	b, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(s.dir, "jobs", strconv.Itoa(j.ID)+".json")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Create は新しいジョブを PENDING で登録する。
func (s *Store) Create(targetIndex int, target Target, command, by string) (*Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j := newJob(s.next, targetIndex, target, command, by, time.Now())
	if err := s.write(j); err != nil {
		return nil, err
	}
	s.jobs[j.ID] = j
	s.next++
	return j.clone(), nil
}

// Update は fn でジョブを書き換えて保存する。fn には Job の遷移メソッドを渡す。
func (s *Store) Update(id int, fn func(*Job)) (*Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	if !ok {
		return nil, errNotFound
	}
	fn(j)
	j.UpdatedAt = time.Now()
	if err := s.write(j); err != nil {
		return nil, err
	}
	return j.clone(), nil
}

func (s *Store) Get(id int) (*Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	if !ok {
		return nil, errNotFound
	}
	return j.clone(), nil
}

// List は ID の降順で返す。status(名前)が空でなければ絞り込む。
func (s *Store) List(status string) []*Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Job, 0, len(s.jobs))
	for _, j := range s.jobs {
		if status != "" && j.Status != status {
			continue
		}
		out = append(out, j.clone())
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ID > out[b].ID })
	return out
}

// NextPending は最も古い PENDING のジョブを返す(無ければ nil)。
func (s *Store) NextPending() *Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	var best *Job
	for _, j := range s.jobs {
		if j.Status == StatusPending && (best == nil || j.ID < best.ID) {
			best = j
		}
	}
	if best == nil {
		return nil
	}
	return best.clone()
}

func (s *Store) LogPath(id int) string {
	return filepath.Join(s.dir, "logs", strconv.Itoa(id)+".log")
}

// ReadLog はジョブの stdout(stderr 込み)を返す。無ければ空文字。
func (s *Store) ReadLog(id int) string {
	b, err := os.ReadFile(s.LogPath(id))
	if err != nil {
		return ""
	}
	return string(b)
}
