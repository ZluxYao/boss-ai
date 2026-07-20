package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	domain "boss-ai/internal/domain/analysis"
	"boss-ai/internal/domain/job"
	"github.com/google/uuid"
)

func (s *Store) CreateAITask(ctx context.Context, name string, sourceTaskIDs, jobIDs []string, settings AISettings) (domain.Task, error) {
	if len(sourceTaskIDs) == 0 {
		return domain.Task{}, fmt.Errorf("请至少选择一个采集结果")
	}
	config := domain.ConfigSnapshot{Provider: settings.Provider, BaseURL: settings.BaseURL, APIKey: settings.APIKey, Model: settings.Model}
	configJSON, _ := json.Marshal(config)
	sourceJSON, _ := json.Marshal(uniqueStrings(sourceTaskIDs))
	selected, err := s.resolveAIJobIDs(ctx, sourceTaskIDs, jobIDs)
	if err != nil {
		return domain.Task{}, err
	}
	if len(selected) == 0 {
		return domain.Task{}, fmt.Errorf("所选采集结果中没有可分析岗位")
	}
	if len(selected) > 500 {
		return domain.Task{}, fmt.Errorf("单次最多分析 500 个岗位，当前为 %d 个", len(selected))
	}
	if strings.TrimSpace(name) == "" {
		name = fmt.Sprintf("AI 分析 %s", time.Now().Format("01-02 15:04"))
	}
	now := time.Now().UTC()
	task := domain.Task{ID: uuid.NewString(), Name: name, SourceTaskIDs: uniqueStrings(sourceTaskIDs), Provider: settings.Provider,
		Model: settings.Model, Preference: settings.Preference, Config: config, Status: domain.StatusPending,
		TotalItems: len(selected), CreatedAt: now, UpdatedAt: now}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Task{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO ai_tasks (id,name,source_task_ids_json,config_json,preference,status,total_items,created_at,updated_at) VALUES (?,?,?,?,?,'pending',?,?,?)`,
		task.ID, task.Name, sourceJSON, configJSON, settings.Preference, len(selected), now, now)
	if err != nil {
		return domain.Task{}, err
	}
	for _, jobID := range selected {
		_, err = tx.ExecContext(ctx, `INSERT INTO ai_task_items (id,task_id,job_id,created_at,updated_at) VALUES (?,?,?,?,?)`, uuid.NewString(), task.ID, jobID, now, now)
		if err != nil {
			return domain.Task{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.Task{}, err
	}
	task.SourceTaskNames, _ = s.collectionTaskNames(ctx, task.SourceTaskIDs)
	return task, nil
}

func (s *Store) resolveAIJobIDs(ctx context.Context, sourceTaskIDs, requested []string) ([]string, error) {
	sourceTaskIDs = uniqueStrings(sourceTaskIDs)
	placeholders := strings.TrimRight(strings.Repeat("?,", len(sourceTaskIDs)), ",")
	args := make([]any, len(sourceTaskIDs))
	for i, value := range sourceTaskIDs {
		args[i] = value
	}
	query := `SELECT DISTINCT job_id FROM collection_items WHERE job_id IS NOT NULL AND status='completed' AND task_id IN (` + placeholders + `)`
	if len(requested) > 0 {
		requested = uniqueStrings(requested)
		query += ` AND job_id IN (` + strings.TrimRight(strings.Repeat("?,", len(requested)), ",") + `)`
		for _, value := range requested {
			args = append(args, value)
		}
	}
	rows, err := s.db.QueryContext(ctx, query+` ORDER BY job_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) ListAITasks(ctx context.Context) ([]domain.Task, error) {
	rows, err := s.db.QueryContext(ctx, aiTaskSelect+` ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	tasks := make([]domain.Task, 0)
	for rows.Next() {
		task, err := scanAITask(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for i := range tasks {
		tasks[i].SourceTaskNames, _ = s.collectionTaskNames(ctx, tasks[i].SourceTaskIDs)
	}
	return tasks, nil
}

func (s *Store) GetAITask(ctx context.Context, id string) (domain.Task, error) {
	task, err := scanAITask(s.db.QueryRowContext(ctx, aiTaskSelect+` WHERE id = ?`, id))
	if err == nil {
		task.SourceTaskNames, _ = s.collectionTaskNames(ctx, task.SourceTaskIDs)
	}
	return task, err
}

const aiTaskSelect = `SELECT id,name,source_task_ids_json,config_json,preference,status,total_items,completed_items,failed_items,current_job_title,last_error,created_at,started_at,finished_at,updated_at FROM ai_tasks`

func scanAITask(row rowScanner) (domain.Task, error) {
	var task domain.Task
	var sourceJSON, configJSON string
	var created, started, finished, updated any
	err := row.Scan(&task.ID, &task.Name, &sourceJSON, &configJSON, &task.Preference, &task.Status, &task.TotalItems, &task.CompletedItems, &task.FailedItems, &task.CurrentJobTitle, &task.LastError, &created, &started, &finished, &updated)
	if err != nil {
		return task, err
	}
	_ = json.Unmarshal([]byte(sourceJSON), &task.SourceTaskIDs)
	_ = json.Unmarshal([]byte(configJSON), &task.Config)
	task.Provider, task.Model = task.Config.Provider, task.Config.Model
	task.CreatedAt, err = scanTime(created)
	if err != nil {
		return task, err
	}
	task.UpdatedAt, err = scanTime(updated)
	if err != nil {
		return task, err
	}
	if started != nil {
		value, e := scanTime(started)
		if e != nil {
			return task, e
		}
		task.StartedAt = &value
	}
	if finished != nil {
		value, e := scanTime(finished)
		if e != nil {
			return task, e
		}
		task.FinishedAt = &value
	}
	return task, nil
}

func (s *Store) collectionTaskNames(ctx context.Context, ids []string) ([]string, error) {
	if len(ids) == 0 {
		return []string{}, nil
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,plan_json FROM collection_tasks WHERE id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byID := map[string]string{}
	for rows.Next() {
		var id, raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var plan struct {
			Keyword string `json:"keyword"`
			City    string `json:"city"`
		}
		_ = json.Unmarshal([]byte(raw), &plan)
		byID[id] = strings.TrimSpace(plan.Keyword + " " + plan.City)
	}
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if name := byID[id]; name != "" {
			names = append(names, name)
		}
	}
	return names, rows.Err()
}

func (s *Store) SetAITaskStatus(ctx context.Context, id string, status domain.Status, reason string) error {
	now := time.Now().UTC()
	finished := any(nil)
	if status == domain.StatusCompleted || status == domain.StatusFailed || status == domain.StatusStopped {
		finished = now
	}
	_, err := s.db.ExecContext(ctx, `UPDATE ai_tasks SET status=?,last_error=?,current_job_title='',started_at=CASE WHEN ?='running' THEN COALESCE(started_at,?) ELSE started_at END,finished_at=?,updated_at=? WHERE id=?`, status, reason, status, now, finished, now, id)
	return err
}

func (s *Store) PauseRunningAITasks(ctx context.Context) error {
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `UPDATE ai_tasks SET status='paused',last_error='应用重启，任务已自动暂停',current_job_title='',updated_at=? WHERE status='running'`, now)
	if err == nil {
		_, err = s.db.ExecContext(ctx, `UPDATE ai_task_items SET status='pending',updated_at=? WHERE status='running'`, now)
	}
	return err
}

func (s *Store) ClaimNextAIItem(ctx context.Context, taskID string) (*domain.Item, error) {
	var item domain.Item
	err := s.db.QueryRowContext(ctx, `SELECT i.id,i.job_id,j.title,i.retry_count FROM ai_task_items i JOIN jobs j ON j.id=i.job_id WHERE i.task_id=? AND i.status='pending' ORDER BY i.created_at LIMIT 1`, taskID).Scan(&item.ID, &item.Job.ID, &item.Job.Title, &item.RetryCount)
	if err != nil {
		return nil, err
	}
	item.TaskID, item.Status = taskID, domain.ItemRunning
	_, err = s.db.ExecContext(ctx, `UPDATE ai_task_items SET status='running',updated_at=? WHERE id=? AND status='pending'`, time.Now().UTC(), item.ID)
	if err != nil {
		return nil, err
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE ai_tasks SET current_job_title=?,updated_at=? WHERE id=?`, item.Job.Title, time.Now().UTC(), taskID)
	return &item, nil
}

func (s *Store) ResetRunningAIItem(ctx context.Context, itemID string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE ai_task_items SET status='pending',updated_at=? WHERE id=? AND status='running'`, time.Now().UTC(), itemID)
	return err
}

func (s *Store) CompleteAIItem(ctx context.Context, task domain.Task, itemID string, result job.Analysis, inputHash string, failure string) error {
	now := time.Now().UTC()
	if failure != "" {
		_, err := s.db.ExecContext(ctx, `UPDATE ai_task_items SET status='failed',retry_count=retry_count+1,last_error=?,updated_at=? WHERE id=?`, failure, now, itemID)
		if err != nil {
			return err
		}
		return s.refreshAITaskProgress(ctx, task.ID)
	}
	result.TaskID = task.ID
	strengths, _ := json.Marshal(result.Strengths)
	gaps, _ := json.Marshal(result.Gaps)
	risks, _ := json.Marshal(result.Risks)
	evidence, _ := json.Marshal(result.Evidence)
	_, err := s.db.ExecContext(ctx, `UPDATE ai_task_items SET status='completed',last_error='',input_hash=?,score=?,recommendation=?,technical_score=?,experience_score=?,salary_score=?,direction_score=?,risk_score=?,summary=?,evaluation=?,strengths_json=?,gaps_json=?,risks_json=?,advice=?,evidence_json=?,analyzed_at=?,updated_at=? WHERE id=?`,
		inputHash, result.Score, result.Recommendation, result.TechnicalScore, result.ExperienceScore, result.SalaryScore, result.DirectionScore, result.RiskScore, result.Summary, result.Evaluation, strengths, gaps, risks, result.Advice, evidence, result.AnalyzedAt, now, itemID)
	if err != nil {
		return err
	}
	if err := s.SaveAnalysis(ctx, result, inputHash); err != nil {
		return err
	}
	return s.refreshAITaskProgress(ctx, task.ID)
}

func (s *Store) refreshAITaskProgress(ctx context.Context, taskID string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE ai_tasks SET completed_items=(SELECT COUNT(*) FROM ai_task_items WHERE task_id=? AND status='completed'),failed_items=(SELECT COUNT(*) FROM ai_task_items WHERE task_id=? AND status='failed'),updated_at=? WHERE id=?`, taskID, taskID, time.Now().UTC(), taskID)
	return err
}

func (s *Store) RetryFailedAIItems(ctx context.Context, taskID string) error {
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `UPDATE ai_task_items SET status='pending',last_error='',updated_at=? WHERE task_id=? AND status='failed'`, now, taskID)
	if err == nil {
		err = s.refreshAITaskProgress(ctx, taskID)
	}
	return err
}

func (s *Store) ListAITaskItems(ctx context.Context, taskID string) ([]domain.Item, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,job_id,status,retry_count,last_error,input_hash,score,recommendation,technical_score,experience_score,salary_score,direction_score,risk_score,summary,evaluation,strengths_json,gaps_json,risks_json,advice,evidence_json,analyzed_at FROM ai_task_items WHERE task_id=? ORDER BY CASE recommendation WHEN 'priority' THEN 1 WHEN 'apply' THEN 2 WHEN 'consider' THEN 3 WHEN 'skip' THEN 4 ELSE 5 END,score DESC,created_at`, taskID)
	if err != nil {
		return nil, err
	}
	type rawItem struct {
		item                                                                          domain.Item
		jobID, inputHash                                                              string
		score, technical, experience, salary, direction, risk                         sql.NullInt64
		recommendation, summary, evaluation, strengths, gaps, risks, advice, evidence sql.NullString
		analyzed                                                                      any
	}
	var raw []rawItem
	for rows.Next() {
		var v rawItem
		v.item.TaskID = taskID
		if err := rows.Scan(&v.item.ID, &v.jobID, &v.item.Status, &v.item.RetryCount, &v.item.LastError, &v.inputHash, &v.score, &v.recommendation, &v.technical, &v.experience, &v.salary, &v.direction, &v.risk, &v.summary, &v.evaluation, &v.strengths, &v.gaps, &v.risks, &v.advice, &v.evidence, &v.analyzed); err != nil {
			rows.Close()
			return nil, err
		}
		raw = append(raw, v)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	items := make([]domain.Item, 0, len(raw))
	for _, v := range raw {
		itemJob, err := s.GetJob(ctx, v.jobID)
		if err != nil {
			return nil, err
		}
		v.item.Job = itemJob
		if v.score.Valid {
			r := &job.Analysis{JobID: v.jobID, TaskID: taskID, Score: int(v.score.Int64), Recommendation: v.recommendation.String, TechnicalScore: int(v.technical.Int64), ExperienceScore: int(v.experience.Int64), SalaryScore: int(v.salary.Int64), DirectionScore: int(v.direction.Int64), RiskScore: int(v.risk.Int64), Summary: v.summary.String, Evaluation: v.evaluation.String, Advice: v.advice.String}
			_ = json.Unmarshal([]byte(v.strengths.String), &r.Strengths)
			_ = json.Unmarshal([]byte(v.gaps.String), &r.Gaps)
			_ = json.Unmarshal([]byte(v.risks.String), &r.Risks)
			_ = json.Unmarshal([]byte(v.evidence.String), &r.Evidence)
			if v.analyzed != nil {
				r.AnalyzedAt, _ = scanTime(v.analyzed)
			}
			v.item.Result = r
		}
		items = append(items, v.item)
	}
	return items, nil
}

func (s *Store) DeleteAITask(ctx context.Context, id string) error {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT job_id FROM ai_task_items WHERE task_id=?`, id)
	if err != nil {
		return err
	}
	var jobIDs []string
	for rows.Next() {
		var jobID string
		if err := rows.Scan(&jobID); err != nil {
			rows.Close()
			return err
		}
		jobIDs = append(jobIDs, jobID)
	}
	rows.Close()
	if _, err = s.db.ExecContext(ctx, `DELETE FROM ai_tasks WHERE id=?`, id); err != nil {
		return err
	}
	for _, jobID := range jobIDs {
		if err := s.restoreLatestAnalysis(ctx, jobID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) restoreLatestAnalysis(ctx context.Context, jobID string) error {
	var taskID, itemID string
	err := s.db.QueryRowContext(ctx, `SELECT task_id,id FROM ai_task_items WHERE job_id=? AND status='completed' ORDER BY analyzed_at DESC LIMIT 1`, jobID).Scan(&taskID, &itemID)
	if err == sql.ErrNoRows {
		_, err = s.db.ExecContext(ctx, `DELETE FROM ai_analyses WHERE job_id=?`, jobID)
		return err
	}
	if err != nil {
		return err
	}
	items, err := s.ListAITaskItems(ctx, taskID)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.ID == itemID && item.Result != nil {
			return s.SaveAnalysis(ctx, *item.Result, "")
		}
	}
	return nil
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}
