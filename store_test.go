package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreCreateUpdateList(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, _ := s.Create(0, Target{Name: "i1"}, "true", "me")
	b, _ := s.Create(1, Target{Name: "i2"}, "true", "")
	if a.ID != 1 || b.ID != 2 {
		t.Fatalf("ids %d %d", a.ID, b.ID)
	}
	if _, err := s.Update(2, func(j *Job) { j.start(time.Now()) }); err != nil {
		t.Fatal(err)
	}
	if got := s.List(""); len(got) != 2 || got[0].ID != 2 {
		t.Fatalf("list desc: %+v", got)
	}
	if got := s.List(StatusRunning); len(got) != 1 || got[0].ID != 2 {
		t.Fatalf("list running: %+v", got)
	}
	if np := s.NextPending(); np == nil || np.ID != 1 {
		t.Fatalf("next pending %+v", np)
	}
	if _, err := s.Get(99); err != errNotFound {
		t.Fatalf("missing: %v", err)
	}
	if _, err := s.Update(99, func(*Job) {}); err != errNotFound {
		t.Fatalf("update missing: %v", err)
	}
}

func TestStoreRestartRecovery(t *testing.T) {
	dir := t.TempDir()
	s, _ := OpenStore(dir)
	s.Create(0, Target{}, "true", "me")               // PENDING
	s.Create(0, Target{}, "true", "me")               // RUNNING
	s.Update(2, func(j *Job) { j.start(time.Now()) }) // -> RUNNING
	s.Create(0, Target{}, "true", "me")               // FINISHED
	s.Update(3, func(j *Job) { j.finish(Result{Passed: true, Score: 1, Messages: []string{}}, 0, time.Now()) })

	// 別プロセスとして開き直す
	s2, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{1, 2} {
		j, _ := s2.Get(id)
		if j.Status != StatusErrored || j.Result == nil || j.Result.Reason == "" {
			t.Fatalf("job %d not recovered: %+v", id, j)
		}
	}
	if j, _ := s2.Get(3); j.Status != StatusFinished || j.Result.Score != 1 {
		t.Fatalf("finished job changed: %+v", j)
	}
	if n, _ := s2.Create(0, Target{}, "true", "me"); n.ID != 4 {
		t.Fatalf("next id after reopen: %d", n.ID)
	}
	// ディスク上も ERRORED になっている
	s3, _ := OpenStore(dir)
	if j, _ := s3.Get(1); j.Status != StatusErrored {
		t.Fatalf("recovery not persisted: %s", j.Status)
	}
}

func TestStoreCorruptFile(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "jobs"), 0o755)
	os.WriteFile(filepath.Join(dir, "jobs", "1.json"), []byte("{broken"), 0o644)
	if _, err := OpenStore(dir); err == nil {
		t.Fatal("corrupt job file must fail OpenStore")
	}
}
