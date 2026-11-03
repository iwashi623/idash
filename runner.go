package main

import (
	"errors"
	"log"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

var errNotRunning = errors.New("job is not running")

// Runner は PENDING のジョブを 1 本ずつ順に実行する。知っているのは Store と作業ディレクトリ・結果ファイルだけ。
type Runner struct {
	store      *Store
	workDir    string
	resultFile string // 絶対パス。空なら使わない
	wake       chan struct{}

	mu        sync.Mutex
	current   *exec.Cmd
	currentID int
	killed    bool
}

func NewRunner(store *Store, workDir, resultFile string) *Runner {
	return &Runner{store: store, workDir: workDir, resultFile: resultFile, wake: make(chan struct{}, 1)}
}

// Wake は Enqueue 直後にループを起こす。
func (r *Runner) Wake() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

func (r *Runner) Loop() {
	for {
		job := r.store.NextPending()
		if job == nil {
			select {
			case <-r.wake:
			case <-time.After(2 * time.Second):
			}
			continue
		}
		r.run(job)
	}
}

func (r *Runner) run(job *Job) {
	id := job.ID
	startedAt := time.Now()
	if _, err := r.store.Update(id, func(j *Job) { j.start(startedAt) }); err != nil {
		log.Printf("job %d: %v", id, err)
		return
	}
	logf, err := os.OpenFile(r.store.LogPath(id), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		r.fail(id, "ログファイルを開けません: "+err.Error())
		return
	}
	defer logf.Close()

	cmd := exec.Command("bash", "-lc", job.Command)
	cmd.Dir = r.workDir
	cmd.Stdout = logf
	cmd.Stderr = logf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// Start と current の登録をロック内で行い、Kill が Process の無い cmd を見ないようにする。
	r.mu.Lock()
	if err := cmd.Start(); err != nil {
		r.mu.Unlock()
		r.fail(id, "ベンチを起動できません: "+err.Error())
		return
	}
	r.current, r.currentID, r.killed = cmd, id, false
	r.mu.Unlock()
	werr := cmd.Wait()
	r.mu.Lock()
	killed := r.killed
	r.current, r.currentID = nil, 0
	r.mu.Unlock()

	exitCode := 0
	var ee *exec.ExitError
	if errors.As(werr, &ee) {
		exitCode = ee.ExitCode()
	} else if werr != nil {
		exitCode = -1
	}
	end := time.Now()
	if killed {
		_, _ = r.store.Update(id, func(j *Job) { j.cancel(&exitCode, end) })
		log.Printf("job %d: cancelled exit=%d", id, exitCode)
		return
	}
	res := ParseResult(r.store.ReadLog(id), readResultFile(r.resultFile, startedAt), exitCode)
	_, _ = r.store.Update(id, func(j *Job) { j.finish(res, exitCode, end) })
	log.Printf("job %d: finished passed=%v score=%d exit=%d", id, res.Passed, res.Score, exitCode)
}

// readResultFile は結果ファイルが走行開始より新しいときだけ中身を返す(古い走行の結果を拾わない)。
func readResultFile(path string, startedAt time.Time) []byte {
	if path == "" {
		return nil
	}
	st, err := os.Stat(path)
	if err != nil || st.ModTime().Before(startedAt.Add(-time.Second)) {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}

func (r *Runner) fail(id int, reason string) {
	now := time.Now()
	_, _ = r.store.Update(id, func(j *Job) { j.errored(reason, now) })
}

// Kill は走行中のジョブのプロセスグループに SIGTERM(5 秒後に SIGKILL)を送る。走行中でなければ errNotRunning。
func (r *Runner) Kill(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil || r.currentID != id {
		return errNotRunning
	}
	r.killed = true
	pgid := -r.current.Process.Pid
	_ = syscall.Kill(pgid, syscall.SIGTERM)
	go func() {
		time.Sleep(5 * time.Second)
		_ = syscall.Kill(pgid, syscall.SIGKILL)
	}()
	return nil
}
