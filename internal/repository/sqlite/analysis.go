package sqlite

import (
	"context"
	"encoding/json"
	"time"

	"boss-ai/internal/domain/job"
)

type AISettings struct {
	Provider   string `json:"provider"`
	BaseURL    string `json:"baseUrl"`
	APIKey     string `json:"apiKey,omitempty"`
	Model      string `json:"model"`
	Preference string `json:"preference"`
}

func (s *Store) GetAISettings(ctx context.Context) (AISettings, error) {
	var settings AISettings
	err := s.db.QueryRowContext(ctx, `SELECT provider, base_url, api_key, model, preference FROM ai_settings WHERE id = 1`).Scan(&settings.Provider, &settings.BaseURL, &settings.APIKey, &settings.Model, &settings.Preference)
	return settings, err
}

func (s *Store) SaveAISettings(ctx context.Context, settings AISettings) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO ai_settings (id, provider, base_url, api_key, model, preference, updated_at) VALUES (1, ?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET provider = excluded.provider, base_url = excluded.base_url, api_key = excluded.api_key, model = excluded.model, preference = excluded.preference, updated_at = excluded.updated_at`, settings.Provider, settings.BaseURL, settings.APIKey, settings.Model, settings.Preference, time.Now().UTC())
	return err
}

func (s *Store) SaveAnalysis(ctx context.Context, analysis job.Analysis, inputHash string) error {
	strengths, _ := json.Marshal(analysis.Strengths)
	gaps, _ := json.Marshal(analysis.Gaps)
	risks, _ := json.Marshal(analysis.Risks)
	evidence, _ := json.Marshal(analysis.Evidence)
	_, err := s.db.ExecContext(ctx, `INSERT INTO ai_analyses (
job_id, task_id, score, recommendation, technical_score, experience_score, salary_score, direction_score, risk_score,
summary, evaluation, strengths_json, gaps_json, risks_json, advice, evidence_json, provider, model, input_hash, analyzed_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(job_id) DO UPDATE SET task_id=excluded.task_id, score=excluded.score, recommendation=excluded.recommendation,
technical_score=excluded.technical_score, experience_score=excluded.experience_score, salary_score=excluded.salary_score,
direction_score=excluded.direction_score, risk_score=excluded.risk_score, summary=excluded.summary,
evaluation=excluded.evaluation, strengths_json=excluded.strengths_json, gaps_json=excluded.gaps_json,
risks_json=excluded.risks_json, advice=excluded.advice, evidence_json=excluded.evidence_json,
provider=excluded.provider, model=excluded.model, input_hash=excluded.input_hash, analyzed_at=excluded.analyzed_at`,
		analysis.JobID, analysis.TaskID, analysis.Score, analysis.Recommendation, analysis.TechnicalScore,
		analysis.ExperienceScore, analysis.SalaryScore, analysis.DirectionScore, analysis.RiskScore,
		analysis.Summary, analysis.Evaluation, strengths, gaps, risks, analysis.Advice, evidence,
		analysis.Provider, analysis.Model, inputHash, analysis.AnalyzedAt)
	return err
}

func (s *Store) AnalysisHash(ctx context.Context, jobID string) (string, error) {
	var hash string
	err := s.db.QueryRowContext(ctx, `SELECT input_hash FROM ai_analyses WHERE job_id = ?`, jobID).Scan(&hash)
	return hash, err
}
