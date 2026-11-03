package main

import (
	"testing"
	"time"
)

func TestJobTransitions(t *testing.T) {
	now := time.Now()
	j := newJob(1, 0, Target{Name: "i1", IP: "127.0.0.1"}, "true", "me", now)
	if j.Status != StatusPending || !j.isActive() {
		t.Fatalf("new job %+v", j)
	}
	j.start(now)
	if j.Status != StatusRunning || j.StartedAt == nil || !j.isActive() {
		t.Fatalf("after start %+v", j)
	}
	j.finish(Result{Passed: true, Score: 10, Messages: []string{}}, 0, now)
	if j.Status != StatusFinished || j.isActive() || j.ExitCode == nil || *j.ExitCode != 0 || j.Result.Score != 10 {
		t.Fatalf("after finish %+v", j)
	}

	c := newJob(2, 0, Target{}, "true", "me", now)
	c.cancel(nil, now)
	if c.Status != StatusCancelled || c.ExitCode != nil || c.Result == nil || c.Result.Messages == nil {
		t.Fatalf("after cancel %+v", c)
	}

	e := newJob(3, 0, Target{}, "true", "me", now)
	e.errored("boom", now)
	if e.Status != StatusErrored || e.Result.Reason != "boom" || e.FinishedAt == nil {
		t.Fatalf("after errored %+v", e)
	}
	// 既に Result があれば上書きしない
	e.Result.Reason = "keep"
	e.errored("again", now)
	if e.Result.Reason != "keep" {
		t.Fatalf("errored overwrote result: %+v", e.Result)
	}
}

func TestJobCloneCopiesMessages(t *testing.T) {
	j := &Job{Result: &Result{Messages: []string{}}}
	c := j.clone()
	if c.Result.Messages == nil {
		t.Fatal("empty messages must stay non-nil")
	}
	c.Result.Messages = append(c.Result.Messages, "x")
	if len(j.Result.Messages) != 0 {
		t.Fatal("clone shares the messages slice")
	}
}
