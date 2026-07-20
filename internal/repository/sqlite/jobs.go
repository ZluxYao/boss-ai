package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"boss-ai/internal/domain/job"
	"boss-ai/internal/filter"
	"github.com/google/uuid"
)

func (s *Store) UpsertJobs(ctx context.Context, source string, jobs []job.CollectedJob) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	ids := make([]string, 0, len(jobs))
	for _, collected := range jobs {
		id, err := upsertJob(ctx, tx, source, collected)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}

func upsertJob(ctx context.Context, tx *sql.Tx, source string, collected job.CollectedJob) (string, error) {
	now := time.Now().UTC()
	sourceID := strings.TrimSpace(collected.SourceJobID)
	if sourceID == "" {
		hash := sha256.Sum256([]byte(strings.TrimSpace(collected.SourceURL)))
		sourceID = "url:" + hex.EncodeToString(hash[:12])
	}
	location := strings.SplitN(strings.TrimSpace(collected.LocationText), "·", 2)
	city, district := location[0], ""
	if len(location) == 2 {
		district = location[1]
	}
	collected.SalaryText = strings.TrimSpace(collected.SalaryText)
	if !filter.ContainsPrivateDigits(collected.SalaryText) {
		collected.SalaryText = filter.NormalizeBossDigits(collected.SalaryText)
	}
	salary := filter.ParseSalary(collected.SalaryText)
	compensation := filter.ParseCompensation(collected.SalaryText)
	metadata := normalizeMetadata(collected)
	tagsJSON, _ := json.Marshal(metadata.tags)
	id := uuid.NewString()

	// 详情页的非空字段覆盖列表页；空字段不能擦掉已经采集到的信息。
	_, err := tx.ExecContext(ctx, `
INSERT INTO jobs (
  id, source, source_job_id, source_url, title, company_name, salary_text,
  salary_min_k, salary_max_k, salary_months, pay_unit, pay_min, pay_max,
  city, district, job_type, tags_json, experience_text, education_text,
  internship_days, internship_term, description, first_seen_at, last_seen_at, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(source, source_job_id) DO UPDATE SET
  source_url = CASE WHEN excluded.source_url <> '' THEN excluded.source_url ELSE jobs.source_url END,
  title = CASE WHEN excluded.title <> '' THEN excluded.title ELSE jobs.title END,
  company_name = CASE WHEN excluded.company_name <> '' THEN excluded.company_name ELSE jobs.company_name END,
  salary_text = CASE WHEN excluded.salary_text <> '' THEN excluded.salary_text ELSE jobs.salary_text END,
  salary_min_k = COALESCE(excluded.salary_min_k, jobs.salary_min_k),
  salary_max_k = COALESCE(excluded.salary_max_k, jobs.salary_max_k),
  salary_months = COALESCE(excluded.salary_months, jobs.salary_months),
	pay_unit = CASE WHEN excluded.pay_unit <> '' THEN excluded.pay_unit ELSE jobs.pay_unit END,
	pay_min = COALESCE(excluded.pay_min, jobs.pay_min),
	pay_max = COALESCE(excluded.pay_max, jobs.pay_max),
  city = CASE WHEN excluded.city <> '' THEN excluded.city ELSE jobs.city END,
  district = CASE WHEN excluded.district <> '' THEN excluded.district ELSE jobs.district END,
	job_type = CASE WHEN excluded.job_type <> '' THEN excluded.job_type ELSE jobs.job_type END,
	tags_json = CASE WHEN excluded.tags_json <> '[]' THEN excluded.tags_json ELSE jobs.tags_json END,
  experience_text = CASE WHEN excluded.experience_text <> '' THEN excluded.experience_text ELSE jobs.experience_text END,
  education_text = CASE WHEN excluded.education_text <> '' THEN excluded.education_text ELSE jobs.education_text END,
	internship_days = CASE WHEN excluded.internship_days <> '' THEN excluded.internship_days ELSE jobs.internship_days END,
	internship_term = CASE WHEN excluded.internship_term <> '' THEN excluded.internship_term ELSE jobs.internship_term END,
  description = CASE WHEN excluded.description <> '' THEN excluded.description ELSE jobs.description END,
  last_seen_at = excluded.last_seen_at,
  updated_at = excluded.updated_at`,
		id, source, sourceID, strings.TrimSpace(collected.SourceURL), strings.TrimSpace(collected.Title),
		strings.TrimSpace(collected.CompanyName), collected.SalaryText, salary.MinK,
		salary.MaxK, salary.Months, compensation.Unit, compensation.Min, compensation.Max,
		city, district, metadata.jobType, tagsJSON, metadata.experience, metadata.education,
		metadata.internshipDays, metadata.internshipTerm, strings.TrimSpace(collected.Description), now, now, now, now)
	if err != nil {
		return "", fmt.Errorf("保存岗位 %s: %w", sourceID, err)
	}
	if err := tx.QueryRowContext(ctx, `SELECT id FROM jobs WHERE source = ? AND source_job_id = ?`, source, sourceID).Scan(&id); err != nil {
		return "", err
	}
	return id, nil
}

var (
	experiencePattern     = regexp.MustCompile(`^(经验不限|应届生|在校/?应届|\d+-\d+年|\d+年以内|\d+年以上)$`)
	educationPattern      = regexp.MustCompile(`^(学历不限|初中及以下|初中|中专|中技|中专/中技|高中|大专|本科|硕士|博士)$`)
	internshipDaysPattern = regexp.MustCompile(`^\d+天/周$`)
	internshipTermPattern = regexp.MustCompile(`^\d+个月$`)
)

type jobMetadata struct {
	jobType, experience, education, internshipDays, internshipTerm string
	tags                                                           []string
}

func normalizeMetadata(collected job.CollectedJob) jobMetadata {
	result := jobMetadata{jobType: strings.TrimSpace(collected.JobType)}
	seen := map[string]bool{}
	for _, raw := range collected.Tags {
		value := filter.NormalizeBossDigits(strings.TrimSpace(raw))
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result.tags = append(result.tags, value)
		if result.experience == "" && experiencePattern.MatchString(value) {
			result.experience = value
		}
		if result.education == "" && educationPattern.MatchString(value) {
			result.education = filter.NormalizeEducation(value)
		}
		if result.internshipDays == "" && internshipDaysPattern.MatchString(value) {
			result.internshipDays = value
		}
		if result.internshipTerm == "" && internshipTermPattern.MatchString(value) {
			result.internshipTerm = value
		}
	}
	if value := strings.TrimSpace(collected.ExperienceText); experiencePattern.MatchString(value) {
		result.experience = value
	}
	if value := strings.TrimSpace(collected.EducationText); educationPattern.MatchString(value) {
		result.education = filter.NormalizeEducation(value)
	}
	title := strings.ToLower(collected.Title)
	if result.jobType == "" {
		switch {
		case strings.Contains(title, "实习") || result.internshipDays != "" || result.internshipTerm != "":
			result.jobType = "internship"
		case strings.Contains(title, "兼职"):
			result.jobType = "part_time"
		default:
			result.jobType = "full_time"
		}
	}
	return result
}

func (s *Store) ListJobs(ctx context.Context, query job.Query) (job.Page, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 200 {
		query.PageSize = 30
	}
	where := []string{"1 = 1"}
	args := make([]any, 0)
	if query.Keyword != "" {
		where = append(where, "(j.title LIKE ? OR j.company_name LIKE ? OR j.description LIKE ?)")
		term := "%" + query.Keyword + "%"
		args = append(args, term, term, term)
	}
	if query.City != "" {
		where = append(where, "j.city LIKE ?")
		args = append(args, "%"+query.City+"%")
	}
	if query.JobType != "" {
		where = append(where, "j.job_type = ?")
		args = append(args, query.JobType)
	}
	if query.Education != "" {
		where = append(where, "j.education_text = ?")
		args = append(args, filter.NormalizeEducation(query.Education))
	}
	if query.MinSalaryK != nil {
		column := "j.salary_max_k"
		if query.SalaryStrategy == "lower_bound" {
			column = "j.salary_min_k"
		}
		where = append(where, column+" >= ?")
		args = append(args, *query.MinSalaryK)
	}
	if len(query.CollectionTaskIDs) > 0 {
		placeholders := strings.TrimRight(strings.Repeat("?,", len(query.CollectionTaskIDs)), ",")
		where = append(where, `EXISTS (SELECT 1 FROM collection_items ci WHERE ci.job_id=j.id AND ci.status='completed' AND ci.task_id IN (`+placeholders+`))`)
		for _, id := range query.CollectionTaskIDs {
			args = append(args, id)
		}
	}
	if query.PayUnit != "" {
		if query.PayUnit == "unknown" {
			where = append(where, "(j.pay_unit = '' OR j.pay_min IS NULL OR j.pay_max IS NULL)")
		} else {
			where = append(where, "j.pay_unit = ?")
			args = append(args, query.PayUnit)
		}
	}
	if query.MinPay != nil {
		column := "j.pay_max"
		if query.PayStrategy == "lower_bound" {
			column = "j.pay_min"
		}
		where = append(where, column+" >= ?")
		args = append(args, *query.MinPay)
	}
	if query.MaxPay != nil {
		where = append(where, "j.pay_min <= ?")
		args = append(args, *query.MaxPay)
	}
	if (query.MinPay != nil || query.MaxPay != nil) && !query.IncludeUnknownPay {
		where = append(where, "j.pay_min IS NOT NULL AND j.pay_max IS NOT NULL")
	}
	if query.Status != "" {
		where = append(where, "j.status = ?")
		args = append(args, query.Status)
	}
	if query.OnlyAnalyzed {
		where = append(where, "a.job_id IS NOT NULL")
	}

	clause := strings.Join(where, " AND ")
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs j LEFT JOIN ai_analyses a ON a.job_id = j.id WHERE `+clause, args...).Scan(&total); err != nil {
		return job.Page{}, err
	}

	listArgs := append(append([]any{}, args...), query.PageSize, (query.Page-1)*query.PageSize)
	rows, err := s.db.QueryContext(ctx, `
SELECT j.id, j.source, j.source_job_id, j.source_url, j.title, j.company_name,
 j.salary_text, j.salary_min_k, j.salary_max_k, j.salary_months, j.pay_unit, j.pay_min, j.pay_max,
 j.city, j.district, j.job_type, j.tags_json, j.experience_text, j.education_text,
 j.internship_days, j.internship_term, j.description, j.status, j.note,
 j.first_seen_at, j.last_seen_at, j.created_at, j.updated_at,
 a.score, a.task_id, a.recommendation, a.technical_score, a.experience_score, a.salary_score, a.direction_score, a.risk_score,
 a.summary, a.evaluation, a.strengths_json, a.gaps_json, a.risks_json, a.advice, a.evidence_json, a.provider, a.model, a.analyzed_at
FROM jobs j LEFT JOIN ai_analyses a ON a.job_id = j.id
WHERE `+clause+` ORDER BY COALESCE(a.score, -1) DESC, j.updated_at DESC LIMIT ? OFFSET ?`, listArgs...)
	if err != nil {
		return job.Page{}, err
	}
	defer rows.Close()

	items := make([]job.Job, 0, query.PageSize)
	for rows.Next() {
		item, err := scanJob(rows)
		if err != nil {
			return job.Page{}, err
		}
		items = append(items, item)
	}
	return job.Page{Items: items, Total: total, Page: query.Page, Size: query.PageSize}, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanJob(row rowScanner) (job.Job, error) {
	var item job.Job
	var minK, maxK, months, payMin, payMax sql.NullInt64
	var score, technicalScore, experienceScore, salaryScore, directionScore, riskScore sql.NullInt64
	var tagsJSON string
	var taskID, recommendation, summary, evaluation, strengths, gaps, risks, advice, evidence, provider, model, analyzedAt sql.NullString
	var firstSeenAt, lastSeenAt, createdAt, updatedAt any
	err := row.Scan(&item.ID, &item.Source, &item.SourceJobID, &item.SourceURL, &item.Title,
		&item.CompanyName, &item.SalaryText, &minK, &maxK, &months, &item.PayUnit, &payMin, &payMax,
		&item.City, &item.District, &item.JobType, &tagsJSON, &item.ExperienceText, &item.EducationText,
		&item.InternshipDays, &item.InternshipTerm, &item.Description, &item.Status, &item.Note,
		&firstSeenAt, &lastSeenAt, &createdAt, &updatedAt,
		&score, &taskID, &recommendation, &technicalScore, &experienceScore, &salaryScore, &directionScore, &riskScore,
		&summary, &evaluation, &strengths, &gaps, &risks, &advice, &evidence, &provider, &model, &analyzedAt)
	if err != nil {
		return item, err
	}
	item.SalaryMinK = nullableInt(minK)
	item.SalaryMaxK = nullableInt(maxK)
	item.SalaryMonths = nullableInt(months)
	item.PayMin = nullableInt(payMin)
	item.PayMax = nullableInt(payMax)
	_ = json.Unmarshal([]byte(tagsJSON), &item.Tags)
	if item.FirstSeenAt, err = scanTime(firstSeenAt); err != nil {
		return item, err
	}
	if item.LastSeenAt, err = scanTime(lastSeenAt); err != nil {
		return item, err
	}
	if item.CreatedAt, err = scanTime(createdAt); err != nil {
		return item, err
	}
	if item.UpdatedAt, err = scanTime(updatedAt); err != nil {
		return item, err
	}
	if score.Valid {
		analysis := &job.Analysis{JobID: item.ID, TaskID: taskID.String, Score: int(score.Int64), Recommendation: recommendation.String,
			TechnicalScore: int(technicalScore.Int64), ExperienceScore: int(experienceScore.Int64), SalaryScore: int(salaryScore.Int64),
			DirectionScore: int(directionScore.Int64), RiskScore: int(riskScore.Int64), Summary: summary.String,
			Evaluation: evaluation.String, Advice: advice.String, Provider: provider.String, Model: model.String}
		_ = json.Unmarshal([]byte(strengths.String), &analysis.Strengths)
		_ = json.Unmarshal([]byte(gaps.String), &analysis.Gaps)
		_ = json.Unmarshal([]byte(risks.String), &analysis.Risks)
		_ = json.Unmarshal([]byte(evidence.String), &analysis.Evidence)
		analysis.AnalyzedAt, _ = parseTime(analyzedAt.String)
		item.Analysis = analysis
	}
	return item, nil
}

func nullableInt(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	result := int(value.Int64)
	return &result
}

func (s *Store) GetJob(ctx context.Context, id string) (job.Job, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT j.id, j.source, j.source_job_id, j.source_url, j.title, j.company_name,
 j.salary_text, j.salary_min_k, j.salary_max_k, j.salary_months, j.pay_unit, j.pay_min, j.pay_max,
 j.city, j.district, j.job_type, j.tags_json, j.experience_text, j.education_text,
 j.internship_days, j.internship_term, j.description, j.status, j.note,
 j.first_seen_at, j.last_seen_at, j.created_at, j.updated_at,
 a.score, a.task_id, a.recommendation, a.technical_score, a.experience_score, a.salary_score, a.direction_score, a.risk_score,
 a.summary, a.evaluation, a.strengths_json, a.gaps_json, a.risks_json, a.advice, a.evidence_json, a.provider, a.model, a.analyzed_at
FROM jobs j LEFT JOIN ai_analyses a ON a.job_id = j.id WHERE j.id = ?`, id)
	return scanJob(row)
}

func (s *Store) UpdateJob(ctx context.Context, id string, status job.Status, note string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE jobs SET status = ?, note = ?, updated_at = ? WHERE id = ?`, status, note, time.Now().UTC(), id)
	return err
}

func (s *Store) backfillCompensation(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT id, salary_text FROM jobs`)
	if err != nil {
		return err
	}
	type salaryRecord struct{ id, text string }
	var records []salaryRecord
	for rows.Next() {
		var record salaryRecord
		if err := rows.Scan(&record.id, &record.text); err != nil {
			rows.Close()
			return err
		}
		records = append(records, record)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, record := range records {
		normalized := record.text
		if !filter.ContainsPrivateDigits(normalized) {
			normalized = filter.NormalizeBossDigits(normalized)
		}
		monthly := filter.ParseSalary(normalized)
		compensation := filter.ParseCompensation(normalized)
		if _, err := s.db.ExecContext(ctx, `UPDATE jobs SET salary_text = ?, salary_min_k = ?, salary_max_k = ?, salary_months = ?, pay_unit = ?, pay_min = ?, pay_max = ? WHERE id = ?`, normalized, monthly.MinK, monthly.MaxK, monthly.Months, compensation.Unit, compensation.Min, compensation.Max, record.id); err != nil {
			return err
		}
	}
	return nil
}
