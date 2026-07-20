package collection

import (
	"time"

	"boss-ai/internal/filter"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusListing   Status = "listing"
	StatusDetail    Status = "detail"
	StatusPaused    Status = "paused"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusStopped   Status = "stopped"
)

type SearchPlan struct {
	Keyword    string `json:"keyword"`
	City       string `json:"city"`
	CityCode   string `json:"cityCode"`
	JobType    string `json:"jobType"`
	Experience string `json:"experience"`
	Education  string `json:"education"`
	// MinSalaryK 只用于兼容旧任务，新任务统一使用 PayUnit、MinPay 和 PayStrategy。
	MinSalaryK    int    `json:"minSalaryK,omitempty"`
	PayUnit       string `json:"payUnit"`
	MinPay        int    `json:"minPay"`
	PayStrategy   string `json:"payStrategy"`
	MaxPages      int    `json:"maxPages"`
	MaxScanJobs   int    `json:"maxScanJobs"`
	MaxJobs       int    `json:"maxJobs"`
	IntervalMS    int    `json:"intervalMs"`
	FilterProfile string `json:"filterProfile"`
}

// Normalize 补齐旧任务和缺省值，保证油猴与本地筛选使用同一份规则。
func (p *SearchPlan) Normalize() {
	p.Education = filter.NormalizeEducation(p.Education)
	if p.MinPay <= 0 && p.MinSalaryK > 0 {
		p.MinPay = p.MinSalaryK
		p.PayUnit = "month_k"
	}
	if p.PayUnit == "" {
		switch p.JobType {
		case "internship", "part_time":
			p.PayUnit = "day_cny"
		case "full_time":
			p.PayUnit = "month_k"
		}
	}
	if p.PayStrategy != "lower_bound" && p.PayStrategy != "upper_bound" {
		p.PayStrategy = "upper_bound"
	}
	if p.MaxScanJobs <= 0 {
		p.MaxScanJobs = 200
	}
	if p.MaxJobs > 0 && p.MaxScanJobs < p.MaxJobs {
		p.MaxScanJobs = p.MaxJobs
	}
}

type Task struct {
	ID               string     `json:"id"`
	Plan             SearchPlan `json:"plan"`
	Status           Status     `json:"status"`
	StageBeforePause Status     `json:"stageBeforePause,omitempty"`
	CurrentPage      int        `json:"currentPage"`
	ScannedJobs      int        `json:"scannedJobs"`
	CollectedJobs    int        `json:"collectedJobs"`
	PendingDetails   int        `json:"pendingDetails"`
	CompletedDetails int        `json:"completedDetails"`
	ExcludedDetails  int        `json:"excludedDetails"`
	CandidateJobs    int        `json:"candidateJobs"`
	CurrentURL       string     `json:"currentUrl"`
	LastError        string     `json:"lastError"`
	WorkerID         string     `json:"workerId"`
	LastHeartbeat    *time.Time `json:"lastHeartbeat,omitempty"`
	RetryCount       int        `json:"retryCount"`
	RetryAfter       *time.Time `json:"retryAfter,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

type DetailItem struct {
	ID        string `json:"id"`
	TaskID    string `json:"taskId"`
	SourceURL string `json:"sourceUrl"`
	Status    string `json:"status"`
	Attempts  int    `json:"attempts"`
}
