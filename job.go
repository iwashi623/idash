package main

import "time"

const (
	StatusPending   = "PENDING"
	StatusRunning   = "RUNNING"
	StatusErrored   = "ERRORED"
	StatusCancelled = "CANCELLED"
	StatusFinished  = "FINISHED"
)

// Target はベンチの向き先。IP が空または 127.0.0.1 ならベンチサーバー自身。
type Target struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
}

// IsLocal は target がベンチサーバー自身かどうか。
func (t Target) IsLocal() bool {
	return t.IP == "" || t.IP == "127.0.0.1" || t.IP == "localhost"
}

// Result はベンチの出力から読み取った結果。
type Result struct {
	Passed    bool     `json:"passed"`
	Score     int      `json:"score"`
	Base      int      `json:"base"`
	Deduction int      `json:"deduction"`
	Reason    string   `json:"reason"`
	Messages  []string `json:"messages"`
	Parsed    bool     `json:"parsed"`
}

// Job は 1 回のベンチ走行。状態遷移はこのファイルのメソッドだけが行う。
type Job struct {
	ID          int        `json:"id"`
	TargetIndex int        `json:"target_index"`
	Target      Target     `json:"target"`
	Command     string     `json:"command"`
	Status      string     `json:"status"`
	EnqueuedBy  string     `json:"enqueued_by"`
	EnqueuedAt  time.Time  `json:"enqueued_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	StartedAt   *time.Time `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at"`
	MarkedAt    *time.Time `json:"marked_at"`
	ExitCode    *int       `json:"exit_code"`
	Result      *Result    `json:"result"`
}

func newJob(id, targetIndex int, target Target, command, by string, now time.Time) *Job {
	return &Job{
		ID: id, TargetIndex: targetIndex, Target: target, Command: command,
		Status: StatusPending, EnqueuedBy: by, EnqueuedAt: now, UpdatedAt: now,
	}
}

func (j *Job) clone() *Job {
	c := *j
	if j.Result != nil {
		r := *j.Result
		if j.Result.Messages != nil {
			r.Messages = make([]string, len(j.Result.Messages))
			copy(r.Messages, j.Result.Messages)
		}
		c.Result = &r
	}
	return &c
}

// isActive は PENDING か RUNNING(まだ終わっていない)。
func (j *Job) isActive() bool {
	return j.Status == StatusPending || j.Status == StatusRunning
}

func (j *Job) start(now time.Time) {
	j.Status = StatusRunning
	j.StartedAt = &now
}

func (j *Job) finish(res Result, exitCode int, now time.Time) {
	j.Status = StatusFinished
	j.FinishedAt, j.MarkedAt, j.ExitCode, j.Result = &now, &now, &exitCode, &res
}

// cancel は PENDING / RUNNING のジョブを CANCELLED にする。exitCode はプロセスが終わっていれば渡す。
func (j *Job) cancel(exitCode *int, now time.Time) {
	j.Status = StatusCancelled
	j.FinishedAt, j.MarkedAt, j.ExitCode = &now, &now, exitCode
	j.Result = reasonOnly("キャンセルされました")
}

// errored はベンチを始められなかった / 続けられなかったジョブを ERRORED にする。
func (j *Job) errored(reason string, now time.Time) {
	j.Status = StatusErrored
	j.FinishedAt, j.MarkedAt = &now, &now
	if j.Result == nil {
		j.Result = reasonOnly(reason)
	}
}

func reasonOnly(reason string) *Result {
	return &Result{Reason: reason, Messages: []string{}}
}
