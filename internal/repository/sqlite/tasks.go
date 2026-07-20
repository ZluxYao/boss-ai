package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	domain "boss-ai/internal/domain/collection"
	"boss-ai/internal/domain/job"
	"boss-ai/internal/filter"
	"github.com/google/uuid"
)

func (s *Store) CreateTask(ctx context.Context, plan domain.SearchPlan) (domain.Task, error) {
	plan.Normalize()
	if plan.MaxPages <= 0 {
		plan.MaxPages = 100
	}
	if plan.MaxJobs <= 0 {
		plan.MaxJobs = 30
	}
	if plan.MaxScanJobs <= 0 {
		plan.MaxScanJobs = 200
	}
	if plan.MaxScanJobs < plan.MaxJobs {
		plan.MaxScanJobs = plan.MaxJobs
	}
	if plan.IntervalMS < 1000 {
		plan.IntervalMS = 1000
	}
	now := time.Now().UTC()
	task := domain.Task{ID: uuid.NewString(), Plan: plan, Status: domain.StatusPending, CreatedAt: now, UpdatedAt: now}
	planJSON, _ := json.Marshal(plan)
	_, err := s.db.ExecContext(ctx, `INSERT INTO collection_tasks (id, plan_json, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, task.ID, planJSON, task.Status, now, now)
	return task, err
}

func (s *Store) ListTasks(ctx context.Context) ([]domain.Task, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, plan_json, status, stage_before_pause, current_page, scanned_jobs, collected_jobs, current_url, last_error, worker_id, last_heartbeat, retry_count, retry_after, created_at, updated_at FROM collection_tasks ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []domain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 单连接 SQLite 必须先释放列表查询，再执行每个任务的统计查询。
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for index := range tasks {
		if err := s.fillTaskCounts(ctx, &tasks[index]); err != nil {
			return nil, err
		}
	}
	return tasks, nil
}

func (s *Store) GetTask(ctx context.Context, id string) (domain.Task, error) {
	task, err := scanTask(s.db.QueryRowContext(ctx, `SELECT id, plan_json, status, stage_before_pause, current_page, scanned_jobs, collected_jobs, current_url, last_error, worker_id, last_heartbeat, retry_count, retry_after, created_at, updated_at FROM collection_tasks WHERE id = ?`, id))
	if err != nil {
		return task, err
	}
	err = s.fillTaskCounts(ctx, &task)
	return task, err
}

func scanTask(row rowScanner) (domain.Task, error) {
	var task domain.Task
	var planJSON string
	var heartbeat, retryAfter, createdAt, updatedAt any
	err := row.Scan(&task.ID, &planJSON, &task.Status, &task.StageBeforePause, &task.CurrentPage,
		&task.ScannedJobs, &task.CollectedJobs, &task.CurrentURL, &task.LastError, &task.WorkerID,
		&heartbeat, &task.RetryCount, &retryAfter, &createdAt, &updatedAt)
	if err != nil {
		return task, err
	}
	if heartbeat != nil {
		value, err := scanTime(heartbeat)
		if err != nil {
			return task, err
		}
		task.LastHeartbeat = &value
	}
	if retryAfter != nil {
		value, err := scanTime(retryAfter)
		if err != nil {
			return task, err
		}
		task.RetryAfter = &value
	}
	if task.CreatedAt, err = scanTime(createdAt); err != nil {
		return task, err
	}
	if task.UpdatedAt, err = scanTime(updatedAt); err != nil {
		return task, err
	}
	if err := json.Unmarshal([]byte(planJSON), &task.Plan); err != nil {
		return task, err
	}
	task.Plan.Normalize()
	return task, nil
}

func (s *Store) fillTaskCounts(ctx context.Context, task *domain.Task) error {
	return s.db.QueryRowContext(ctx, `SELECT
		COUNT(*) FILTER (WHERE status IN ('pending','processing')),
		COUNT(*) FILTER (WHERE status = 'completed'),
		COUNT(*) FILTER (WHERE status IN ('excluded','failed')),
		COUNT(*)
		FROM collection_items WHERE task_id = ?`, task.ID).Scan(&task.PendingDetails, &task.CompletedDetails, &task.ExcludedDetails, &task.CandidateJobs)
}

func (s *Store) ActiveTask(ctx context.Context) (domain.Task, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, plan_json, status, stage_before_pause, current_page, scanned_jobs, collected_jobs, current_url, last_error, worker_id, last_heartbeat, retry_count, retry_after, created_at, updated_at
		FROM collection_tasks
		WHERE status IN ('pending','listing','detail')
		  AND (retry_after IS NULL OR retry_after <= CURRENT_TIMESTAMP)
		  AND NOT EXISTS (
			SELECT 1 FROM collection_tasks retry_blocker
			WHERE retry_blocker.status IN ('pending','listing','detail')
			  AND retry_blocker.retry_after > CURRENT_TIMESTAMP
		  )
		  AND NOT EXISTS (
			SELECT 1 FROM collection_tasks blocker
			WHERE blocker.status='paused'
			  AND (blocker.last_error LIKE '检测到%验证%' OR blocker.last_error LIKE '%验证码%')
		  )
		ORDER BY created_at LIMIT 1`)
	task, err := scanTask(row)
	if err == nil {
		err = s.fillTaskCounts(ctx, &task)
	}
	return task, err
}

func (s *Store) SetTaskStatus(ctx context.Context, id string, status domain.Status, reason string) error {
	now := time.Now().UTC()
	if status == domain.StatusPaused {
		_, err := s.db.ExecContext(ctx, `UPDATE collection_tasks SET stage_before_pause = status, status = ?, last_error = ?, updated_at = ? WHERE id = ?`, status, reason, now, id)
		return err
	}
	if status == domain.StatusListing && reason == "resume" {
		_, err := s.db.ExecContext(ctx, `UPDATE collection_tasks SET status = CASE WHEN stage_before_pause IN ('listing','detail') THEN stage_before_pause ELSE 'listing' END, last_error = '', retry_count=0, retry_after=NULL, updated_at = ? WHERE id = ?`, now, id)
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE collection_tasks SET status = ?, last_error = ?, retry_count=0, retry_after=NULL, updated_at = ? WHERE id = ?`, status, reason, now, id)
	return err
}

func (s *Store) ScheduleTaskRetry(ctx context.Context, id, reason string) (time.Duration, error) {
	task, err := s.GetTask(ctx, id)
	if err != nil {
		return 0, err
	}
	delays := []time.Duration{3 * time.Second, 5 * time.Second, 10 * time.Second, 20 * time.Second, 30 * time.Second, 60 * time.Second}
	retryCount := task.RetryCount + 1
	delay := delays[min(retryCount-1, len(delays)-1)]
	status := task.Status
	if status == domain.StatusPaused {
		if task.StageBeforePause == domain.StatusListing || task.StageBeforePause == domain.StatusDetail {
			status = task.StageBeforePause
		} else if task.CandidateJobs > 0 {
			status = domain.StatusDetail
		} else {
			status = domain.StatusListing
		}
	}
	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx, `UPDATE collection_tasks SET status=?,stage_before_pause='',retry_count=?,retry_after=?,last_error=?,updated_at=? WHERE id=?`,
		status, retryCount, now.Add(delay), fmt.Sprintf("等待本地自动重试（%s）：%s", delay, reason), now, id)
	return delay, err
}

func (s *Store) RecordListing(ctx context.Context, taskID string, page int, scannedInPage int, currentURL, nextURL string, jobs []job.CollectedJob) (int, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return 0, err
	}
	acceptedJobs := make([]job.CollectedJob, 0, len(jobs))
	for _, item := range jobs {
		if matchesCandidatePlan(task.Plan, item) {
			acceptedJobs = append(acceptedJobs, item)
		}
	}
	// 列表薪资可能使用动态私有字体，因此先按扫描上限保存候选，详情页再做最终判定。
	remaining := task.Plan.MaxScanJobs - task.ScannedJobs
	if remaining <= 0 {
		acceptedJobs = acceptedJobs[:0]
	} else if len(acceptedJobs) > remaining {
		acceptedJobs = acceptedJobs[:remaining]
	}
	jobIDs, err := s.UpsertJobs(ctx, "boss", acceptedJobs)
	if err != nil {
		return 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	for index, item := range acceptedJobs {
		if item.SourceURL == "" {
			continue
		}
		itemID := uuid.NewString()
		jobID := ""
		if index < len(jobIDs) {
			jobID = jobIDs[index]
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO collection_items (id, task_id, source_url, job_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(task_id, source_url) DO UPDATE SET job_id=excluded.job_id,updated_at=excluded.updated_at`, itemID, taskID, item.SourceURL, jobID, now, now)
		if err != nil {
			return 0, err
		}
	}
	var collectedJobs int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM collection_items WHERE task_id = ? AND status = 'completed'`, taskID).Scan(&collectedJobs); err != nil {
		return 0, err
	}
	if scannedInPage < 0 {
		scannedInPage = 0
	}
	scannedJobs := min(task.ScannedJobs+scannedInPage, task.Plan.MaxScanJobs)
	status := domain.StatusListing
	if nextURL == "" || scannedJobs >= task.Plan.MaxScanJobs {
		status = domain.StatusDetail
	}
	_, err = tx.ExecContext(ctx, `UPDATE collection_tasks SET status = ?, current_page = ?, scanned_jobs = ?, collected_jobs = ?, current_url = ?, last_error='', retry_count=0, retry_after=NULL, updated_at = ? WHERE id = ?`, status, page, scannedJobs, collectedJobs, currentURL, now, taskID)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(acceptedJobs), nil
}

func matchesSearchPlan(plan domain.SearchPlan, item job.CollectedJob) bool {
	if plan.JobType != "" && item.JobType != plan.JobType {
		return false
	}
	if !filter.MatchesEducation(item.EducationText, plan.Education) {
		return false
	}
	if plan.MinPay <= 0 && plan.PayUnit == "" {
		return true
	}
	return filter.MatchesCompensation(filter.ParseCompensation(item.SalaryText), plan.PayUnit, plan.MinPay, plan.PayStrategy, false)
}

func matchesCandidatePlan(plan domain.SearchPlan, item job.CollectedJob) bool {
	if plan.JobType != "" && item.JobType != plan.JobType {
		return false
	}
	if !filter.MatchesEducation(item.EducationText, plan.Education) {
		return false
	}
	if filter.ContainsPrivateDigits(item.SalaryText) {
		return true
	}
	return matchesSearchPlan(plan, item)
}

func (s *Store) DeleteTask(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM collection_tasks WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// DeleteCollectionResult 只删除采集批次与岗位的关联，岗位库和 AI 结果继续保留。
func (s *Store) DeleteCollectionResult(ctx context.Context, taskIDs []string, jobID string) (int64, error) {
	if len(taskIDs) == 0 {
		return 0, fmt.Errorf("至少选择一个采集任务")
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(taskIDs)), ",")
	args := make([]any, 0, len(taskIDs)+1)
	args = append(args, jobID)
	for _, id := range taskIDs {
		args = append(args, id)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `DELETE FROM collection_items WHERE job_id = ? AND task_id IN (`+placeholders+`)`, args...)
	if err != nil {
		return 0, err
	}
	for _, id := range taskIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE collection_tasks SET collected_jobs = (SELECT COUNT(*) FROM collection_items WHERE task_id = ? AND status = 'completed'), updated_at = ? WHERE id = ?`, id, time.Now().UTC(), id); err != nil {
			return 0, err
		}
	}
	count, _ := result.RowsAffected()
	return count, tx.Commit()
}

func (s *Store) NextDetail(ctx context.Context, taskID string) (*domain.DetailItem, error) {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if task.CollectedJobs >= task.Plan.MaxJobs {
		now := time.Now().UTC()
		if _, err := tx.ExecContext(ctx, `UPDATE collection_items SET status='excluded',last_error='已达到目标岗位数',updated_at=? WHERE task_id=? AND status='pending'`, now, taskID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE collection_tasks SET status='completed',updated_at=? WHERE id=?`, now, taskID); err != nil {
			return nil, err
		}
		return nil, tx.Commit()
	}
	// Worker 标签页关闭后，长时间未回报的详情项重新进入队列。
	if _, err := tx.ExecContext(ctx, `UPDATE collection_items SET status = 'pending', updated_at = ? WHERE task_id = ? AND status = 'processing' AND updated_at < datetime('now', '-10 minutes')`, time.Now().UTC(), taskID); err != nil {
		return nil, err
	}
	var item domain.DetailItem
	err = tx.QueryRowContext(ctx, `SELECT id, task_id, source_url, status, attempts FROM collection_items WHERE task_id = ? AND status = 'pending' ORDER BY created_at LIMIT 1`, taskID).Scan(&item.ID, &item.TaskID, &item.SourceURL, &item.Status, &item.Attempts)
	if err == sql.ErrNoRows {
		var processing int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM collection_items WHERE task_id = ? AND status = 'processing'`, taskID).Scan(&processing); err != nil {
			return nil, err
		}
		if processing > 0 {
			return nil, tx.Commit()
		}
		_, err = tx.ExecContext(ctx, `UPDATE collection_tasks SET status = 'completed', updated_at = ? WHERE id = ?`, time.Now().UTC(), taskID)
		if err != nil {
			return nil, err
		}
		return nil, tx.Commit()
	}
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE collection_items SET status = 'processing', attempts = attempts + 1, updated_at = ? WHERE id = ?`, time.Now().UTC(), item.ID)
	if err != nil {
		return nil, err
	}
	item.Status = "processing"
	item.Attempts++
	if _, err := tx.ExecContext(ctx, `UPDATE collection_tasks SET last_error='',retry_count=0,retry_after=NULL,updated_at=? WHERE id=?`, time.Now().UTC(), taskID); err != nil {
		return nil, err
	}
	return &item, tx.Commit()
}

func (s *Store) CompleteDetail(ctx context.Context, taskID, itemID string, collected job.CollectedJob, failure string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	if failure == "" {
		jobIDs, err := s.UpsertJobs(ctx, "boss", []job.CollectedJob{collected})
		if err != nil {
			return err
		}
		if len(jobIDs) > 0 {
			_, _ = s.db.ExecContext(ctx, `UPDATE collection_items SET job_id=? WHERE id=? AND task_id=?`, jobIDs[0], itemID, taskID)
		}
	}
	status := "completed"
	reason := failure
	if failure != "" {
		status = "failed"
	} else if !matchesSearchPlan(task.Plan, collected) {
		status = "excluded"
		reason = "详情不符合任务的薪资、学历或岗位类型要求"
	}
	now := time.Now().UTC()
	result, err := s.db.ExecContext(ctx, `UPDATE collection_items SET status = ?, last_error = ?, updated_at = ? WHERE id = ? AND task_id = ?`, status, reason, now, itemID, taskID)
	if err != nil {
		return err
	}
	count, _ := result.RowsAffected()
	if count == 0 {
		return fmt.Errorf("详情队列项不存在")
	}
	_, err = s.db.ExecContext(ctx, `UPDATE collection_tasks SET collected_jobs=(SELECT COUNT(*) FROM collection_items WHERE task_id=? AND status='completed'),last_error='',retry_count=0,retry_after=NULL,updated_at=? WHERE id=?`, taskID, now, taskID)
	return err
}

// reconcileCompletedCollectionItems 用详情页最终数据重新校验历史结果，修正列表私有字体造成的误收录。
func (s *Store) reconcileCompletedCollectionItems(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id,task_id,job_id FROM collection_items WHERE status='completed' AND job_id IS NOT NULL`)
	if err != nil {
		return err
	}
	type record struct{ id, taskID, jobID string }
	var records []record
	for rows.Next() {
		var value record
		if err := rows.Scan(&value.id, &value.taskID, &value.jobID); err != nil {
			rows.Close()
			return err
		}
		records = append(records, value)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	tasks := map[string]domain.Task{}
	for _, value := range records {
		task, ok := tasks[value.taskID]
		if !ok {
			task, err = s.GetTask(ctx, value.taskID)
			if err != nil {
				return err
			}
			tasks[value.taskID] = task
		}
		item, err := s.GetJob(ctx, value.jobID)
		if err != nil {
			return err
		}
		collected := job.CollectedJob{SourceJobID: item.SourceJobID, SourceURL: item.SourceURL, Title: item.Title,
			CompanyName: item.CompanyName, SalaryText: item.SalaryText, LocationText: strings.TrimSpace(item.City + "·" + item.District),
			JobType: item.JobType, Tags: item.Tags, ExperienceText: item.ExperienceText, EducationText: item.EducationText, Description: item.Description}
		if !matchesSearchPlan(task.Plan, collected) {
			if _, err := s.db.ExecContext(ctx, `UPDATE collection_items SET status='excluded',last_error='按详情数据重新校验后不符合任务条件',updated_at=? WHERE id=?`, time.Now().UTC(), value.id); err != nil {
				return err
			}
		}
	}
	for taskID := range tasks {
		if _, err := s.db.ExecContext(ctx, `UPDATE collection_tasks SET collected_jobs=(SELECT COUNT(*) FROM collection_items WHERE task_id=? AND status='completed'),updated_at=? WHERE id=?`, taskID, time.Now().UTC(), taskID); err != nil {
			return err
		}
	}
	return nil
}
