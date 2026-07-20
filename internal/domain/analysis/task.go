package analysis

import (
	"time"

	"boss-ai/internal/domain/job"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusPaused    Status = "paused"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusStopped   Status = "stopped"
)

type ItemStatus string

const (
	ItemPending   ItemStatus = "pending"
	ItemRunning   ItemStatus = "running"
	ItemCompleted ItemStatus = "completed"
	ItemFailed    ItemStatus = "failed"
)

type ConfigSnapshot struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseUrl"`
	APIKey   string `json:"apiKey"`
	Model    string `json:"model"`
}

// Task 保存一次批量分析的配置快照，后续修改全局 AI 设置不会改变该任务。
type Task struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	SourceTaskIDs   []string       `json:"sourceTaskIds"`
	SourceTaskNames []string       `json:"sourceTaskNames"`
	Provider        string         `json:"provider"`
	Model           string         `json:"model"`
	Preference      string         `json:"preference"`
	Config          ConfigSnapshot `json:"-"`
	Status          Status         `json:"status"`
	TotalItems      int            `json:"totalItems"`
	CompletedItems  int            `json:"completedItems"`
	FailedItems     int            `json:"failedItems"`
	CurrentJobTitle string         `json:"currentJobTitle"`
	LastError       string         `json:"lastError"`
	CreatedAt       time.Time      `json:"createdAt"`
	StartedAt       *time.Time     `json:"startedAt,omitempty"`
	FinishedAt      *time.Time     `json:"finishedAt,omitempty"`
	UpdatedAt       time.Time      `json:"updatedAt"`
}

type Item struct {
	ID         string        `json:"id"`
	TaskID     string        `json:"taskId"`
	Job        job.Job       `json:"job"`
	Status     ItemStatus    `json:"status"`
	RetryCount int           `json:"retryCount"`
	LastError  string        `json:"lastError"`
	Result     *job.Analysis `json:"result,omitempty"`
}
