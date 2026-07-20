package aitask

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"boss-ai/internal/analyzer"
	domain "boss-ai/internal/domain/analysis"
	"boss-ai/internal/domain/job"
	"boss-ai/internal/repository/sqlite"
)

// Runner 每个任务只启动一个串行协程，降低本地模型或第三方接口的瞬时压力。
type Runner struct {
	store    *sqlite.Store
	analyzer *analyzer.Service
	mu       sync.Mutex
	runs     map[string]*runControl
	closed   bool
}

type runControl struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func New(store *sqlite.Store, service *analyzer.Service) *Runner {
	return &Runner{store: store, analyzer: service, runs: map[string]*runControl{}}
}

func (r *Runner) Start(taskID string) {
	r.mu.Lock()
	if r.closed || r.runs[taskID] != nil {
		r.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	control := &runControl{cancel: cancel, done: make(chan struct{})}
	r.runs[taskID] = control
	r.mu.Unlock()
	go r.run(ctx, taskID, control)
}

func (r *Runner) run(ctx context.Context, taskID string, control *runControl) {
	defer func() {
		r.mu.Lock()
		if r.runs[taskID] == control {
			delete(r.runs, taskID)
		}
		r.mu.Unlock()
		close(control.done)
	}()
	task, err := r.store.GetAITask(ctx, taskID)
	if err != nil {
		return
	}
	if err := r.store.SetAITaskStatus(ctx, taskID, domain.StatusRunning, ""); err != nil {
		return
	}
	task.Status = domain.StatusRunning
	config := analyzer.Config{Provider: task.Config.Provider, BaseURL: task.Config.BaseURL, APIKey: task.Config.APIKey, Model: task.Config.Model}
	for {
		if ctx.Err() != nil {
			return
		}
		item, err := r.store.ClaimNextAIItem(ctx, taskID)
		if errors.Is(err, sql.ErrNoRows) {
			latest, getErr := r.store.GetAITask(context.Background(), taskID)
			if getErr == nil {
				status := domain.StatusCompleted
				if latest.FailedItems > 0 {
					status = domain.StatusFailed
				}
				_ = r.store.SetAITaskStatus(context.Background(), taskID, status, latest.LastError)
			}
			return
		}
		if err != nil {
			_ = r.store.SetAITaskStatus(context.Background(), taskID, domain.StatusFailed, err.Error())
			return
		}
		fullJob, err := r.store.GetJob(ctx, item.Job.ID)
		if err != nil {
			_ = r.store.CompleteAIItem(context.Background(), task, item.ID, job.Analysis{}, "", err.Error())
			continue
		}
		callCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
		result, hash, analyzeErr := r.analyzer.Analyze(callCtx, config, task.Preference, fullJob)
		cancel()
		if ctx.Err() != nil {
			_ = r.store.ResetRunningAIItem(context.Background(), item.ID)
			return
		}
		failure := ""
		if analyzeErr != nil {
			failure = analyzeErr.Error()
		}
		if err := r.store.CompleteAIItem(context.Background(), task, item.ID, result, hash, failure); err != nil {
			_ = r.store.SetAITaskStatus(context.Background(), taskID, domain.StatusFailed, err.Error())
			return
		}
	}
}

func (r *Runner) Pause(taskID string) error {
	if err := r.store.SetAITaskStatus(context.Background(), taskID, domain.StatusPaused, "用户暂停"); err != nil {
		return err
	}
	r.cancelAndWait(taskID)
	return nil
}

func (r *Runner) Stop(taskID string) error {
	if err := r.store.SetAITaskStatus(context.Background(), taskID, domain.StatusStopped, "用户终止"); err != nil {
		return err
	}
	r.cancelAndWait(taskID)
	return nil
}

func (r *Runner) cancelAndWait(taskID string) {
	r.mu.Lock()
	control := r.runs[taskID]
	r.mu.Unlock()
	if control != nil {
		control.cancel()
		select {
		case <-control.done:
		case <-time.After(3 * time.Second):
		}
	}
}

func (r *Runner) Shutdown() {
	r.mu.Lock()
	r.closed = true
	for _, control := range r.runs {
		control.cancel()
	}
	r.mu.Unlock()
}
