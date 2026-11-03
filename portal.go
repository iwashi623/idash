package main

import (
	"errors"
	"fmt"
	"time"
)

// Portal はユースケース(Enqueue / Cancel / 参照)を束ねる。HTTP 層はこれだけを使う。
type Portal struct {
	cfg    *Config
	store  *Store
	runner *Runner
}

func NewPortal(cfg *Config, store *Store, runner *Runner) *Portal {
	return &Portal{cfg: cfg, store: store, runner: runner}
}

// Enqueue は向き先のコマンドを決めてジョブを登録し、Runner を起こす。
func (p *Portal) Enqueue(targetIndex int, by string) (*Job, error) {
	if targetIndex < 0 || targetIndex >= len(p.cfg.Targets) {
		return nil, fmt.Errorf("target_index が範囲外です")
	}
	t := p.cfg.Targets[targetIndex]
	if by == "" {
		by = "Unknown"
	}
	job, err := p.store.Create(targetIndex, t, p.cfg.CommandFor(t), by)
	if err != nil {
		return nil, err
	}
	p.runner.Wake()
	return job, nil
}

// Cancel は走行中ならプロセスを止め、PENDING なら即 CANCELLED にする。
func (p *Portal) Cancel(id int) error {
	if err := p.runner.Kill(id); err == nil {
		return nil
	} else if !errors.Is(err, errNotRunning) {
		return err
	}
	job, err := p.store.Get(id)
	if err != nil {
		return err
	}
	if job.Status != StatusPending {
		return fmt.Errorf("このジョブはキャンセルできません（%s）", job.Status)
	}
	now := time.Now()
	_, err = p.store.Update(id, func(j *Job) {
		if j.Status == StatusPending {
			j.cancel(nil, now)
		}
	})
	return err
}

func (p *Portal) Get(id int) (*Job, string, error) {
	job, err := p.store.Get(id)
	if err != nil {
		return nil, "", err
	}
	return job, p.store.ReadLog(id), nil
}

func (p *Portal) List(status string) []*Job {
	return p.store.List(status)
}
