package job

import "time"

type Status string

const (
	StatusNew         Status = "new"
	StatusViewed      Status = "viewed"
	StatusShortlisted Status = "shortlisted"
	StatusApplied     Status = "applied"
	StatusIgnored     Status = "ignored"
)

type Job struct {
	ID             string    `json:"id"`
	Source         string    `json:"source"`
	SourceJobID    string    `json:"sourceJobId"`
	SourceURL      string    `json:"sourceUrl"`
	Title          string    `json:"title"`
	CompanyName    string    `json:"companyName"`
	SalaryText     string    `json:"salaryText"`
	SalaryMinK     *int      `json:"salaryMinK"`
	SalaryMaxK     *int      `json:"salaryMaxK"`
	SalaryMonths   *int      `json:"salaryMonths"`
	PayUnit        string    `json:"payUnit"`
	PayMin         *int      `json:"payMin"`
	PayMax         *int      `json:"payMax"`
	City           string    `json:"city"`
	District       string    `json:"district"`
	JobType        string    `json:"jobType"`
	Tags           []string  `json:"tags"`
	ExperienceText string    `json:"experienceText"`
	EducationText  string    `json:"educationText"`
	InternshipDays string    `json:"internshipDays"`
	InternshipTerm string    `json:"internshipTerm"`
	Description    string    `json:"description"`
	Status         Status    `json:"status"`
	Note           string    `json:"note"`
	FirstSeenAt    time.Time `json:"firstSeenAt"`
	LastSeenAt     time.Time `json:"lastSeenAt"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	Analysis       *Analysis `json:"analysis,omitempty"`
}

// CollectedJob 是油猴与后端之间的稳定协议，不包含数据库字段。
type CollectedJob struct {
	SourceJobID    string   `json:"sourceJobId"`
	SourceURL      string   `json:"sourceUrl"`
	Title          string   `json:"title"`
	CompanyName    string   `json:"companyName"`
	SalaryText     string   `json:"salaryText"`
	LocationText   string   `json:"locationText"`
	JobType        string   `json:"jobType"`
	Tags           []string `json:"tags"`
	ExperienceText string   `json:"experienceText"`
	EducationText  string   `json:"educationText"`
	Description    string   `json:"description"`
}

type Query struct {
	Page              int
	PageSize          int
	Keyword           string
	City              string
	JobType           string
	Education         string
	MinSalaryK        *int
	SalaryStrategy    string
	Status            Status
	OnlyAnalyzed      bool
	CollectionTaskIDs []string
	PayUnit           string
	MinPay            *int
	PayStrategy       string
	MaxPay            *int
	IncludeUnknownPay bool
}

type Page struct {
	Items []Job `json:"items"`
	Total int   `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}

type Analysis struct {
	JobID           string    `json:"jobId"`
	TaskID          string    `json:"taskId,omitempty"`
	Score           int       `json:"score"`
	Recommendation  string    `json:"recommendation"`
	TechnicalScore  int       `json:"technicalScore"`
	ExperienceScore int       `json:"experienceScore"`
	SalaryScore     int       `json:"salaryScore"`
	DirectionScore  int       `json:"directionScore"`
	RiskScore       int       `json:"riskScore"`
	Summary         string    `json:"summary"`
	Evaluation      string    `json:"evaluation"`
	Strengths       []string  `json:"strengths"`
	Gaps            []string  `json:"gaps"`
	Risks           []string  `json:"risks"`
	Advice          string    `json:"advice"`
	Evidence        []string  `json:"evidence"`
	Model           string    `json:"model"`
	Provider        string    `json:"provider"`
	AnalyzedAt      time.Time `json:"analyzedAt"`
}
