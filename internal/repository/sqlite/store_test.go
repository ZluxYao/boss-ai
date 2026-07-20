package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	domain "boss-ai/internal/domain/collection"
	"boss-ai/internal/domain/job"
)

func TestJobAndCollectionLifecycle(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()

	collected := job.CollectedJob{
		SourceJobID: "job-1", SourceURL: "https://www.zhipin.com/job_detail/job-1.html",
		Title: "Go 后端开发", CompanyName: "示例公司", SalaryText: "20-30K·13薪", LocationText: "上海·浦东新区",
	}
	if _, err := store.UpsertJobs(ctx, "boss", []job.CollectedJob{collected}); err != nil {
		t.Fatal(err)
	}
	collected.Description = "负责 Go 服务开发"
	if _, err := store.UpsertJobs(ctx, "boss", []job.CollectedJob{collected}); err != nil {
		t.Fatal(err)
	}
	minimum := 25
	page, err := store.ListJobs(ctx, job.Query{Page: 1, PageSize: 20, MinSalaryK: &minimum})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.Items[0].Description == "" || page.Items[0].SalaryMonths == nil || *page.Items[0].SalaryMonths != 13 {
		t.Fatalf("unexpected job page: %#v", page)
	}
	internship := job.CollectedJob{
		SourceJobID: "intern-1", SourceURL: "https://www.zhipin.com/job_detail/intern-1.html",
		Title: "Golang 开发实习生", SalaryText: "180-280元/天", LocationText: "广州·番禺区",
		Tags: []string{"5天/周", "6个月", "本科"},
	}
	if _, err := store.UpsertJobs(ctx, "boss", []job.CollectedJob{internship}); err != nil {
		t.Fatal(err)
	}
	internPage, err := store.ListJobs(ctx, job.Query{Page: 1, PageSize: 20, JobType: "internship"})
	if err != nil {
		t.Fatal(err)
	}
	if internPage.Total != 1 || internPage.Items[0].PayUnit != "day_cny" || internPage.Items[0].InternshipDays != "5天/周" || internPage.Items[0].EducationText != "本科" {
		t.Fatalf("unexpected internship: %#v", internPage)
	}

	task, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go", MaxPages: 2, MaxJobs: 10})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Heartbeat(ctx, task.ID, "worker-1", "https://www.zhipin.com/", "0.2.0"); err != nil {
		t.Fatal(err)
	}
	worker, err := store.CollectorStatus(ctx)
	if err != nil || !worker.Online {
		t.Fatalf("collector status: %#v err=%v", worker, err)
	}
	if _, err := store.RecordListing(ctx, task.ID, 1, 1, "https://search/1", "", []job.CollectedJob{collected}); err != nil {
		t.Fatal(err)
	}
	item, err := store.NextDetail(ctx, task.ID)
	if err != nil || item == nil {
		t.Fatalf("next detail: item=%#v err=%v", item, err)
	}
	if err := store.CompleteDetail(ctx, task.ID, item.ID, collected, ""); err != nil {
		t.Fatal(err)
	}
	item, err = store.NextDetail(ctx, task.ID)
	if err != nil || item != nil {
		t.Fatalf("queue should be empty: item=%#v err=%v", item, err)
	}
	completed, err := store.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != domain.StatusCompleted || completed.CompletedDetails != 1 {
		t.Fatalf("unexpected task: %#v", completed)
	}
}

func TestAITaskCombinesSourcesAndRestoresPreviousResult(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	firstJob := job.CollectedJob{SourceJobID: "a", SourceURL: "https://www.zhipin.com/job_detail/a.html", Title: "Go 实习生", SalaryText: "200-300元/天"}
	secondJob := job.CollectedJob{SourceJobID: "b", SourceURL: "https://www.zhipin.com/job_detail/b.html", Title: "Go 工程师", SalaryText: "15-20K"}
	firstSource, _ := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go", MaxPages: 1, MaxJobs: 10})
	secondSource, _ := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Golang", MaxPages: 1, MaxJobs: 10})
	if _, err := store.RecordListing(ctx, firstSource.ID, 1, 2, "one", "", []job.CollectedJob{firstJob, secondJob}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordListing(ctx, secondSource.ID, 1, 1, "two", "", []job.CollectedJob{firstJob}); err != nil {
		t.Fatal(err)
	}
	completeTaskDetails(t, store, ctx, firstSource.ID, []job.CollectedJob{firstJob, secondJob})
	completeTaskDetails(t, store, ctx, secondSource.ID, []job.CollectedJob{firstJob})
	settings := AISettings{Provider: "openai", Model: "test-model", Preference: "Go 实习优先"}
	firstTask, err := store.CreateAITask(ctx, "合并分析", []string{firstSource.ID, secondSource.ID}, nil, settings)
	if err != nil {
		t.Fatal(err)
	}
	if firstTask.TotalItems != 2 {
		t.Fatalf("expected two deduplicated jobs, got %d", firstTask.TotalItems)
	}
	claimed, err := store.ClaimNextAIItem(ctx, firstTask.ID)
	if err != nil {
		t.Fatal(err)
	}
	firstResult := job.Analysis{JobID: claimed.Job.ID, Score: 70, Recommendation: "apply", Evaluation: "第一次评价", Provider: "openai", Model: "test-model", AnalyzedAt: time.Now().UTC()}
	if err := store.CompleteAIItem(ctx, firstTask, claimed.ID, firstResult, "first", ""); err != nil {
		t.Fatal(err)
	}

	secondTask, err := store.CreateAITask(ctx, "复评", []string{firstSource.ID}, []string{claimed.Job.ID}, settings)
	if err != nil {
		t.Fatal(err)
	}
	secondClaimed, err := store.ClaimNextAIItem(ctx, secondTask.ID)
	if err != nil {
		t.Fatal(err)
	}
	secondResult := job.Analysis{JobID: claimed.Job.ID, Score: 91, Recommendation: "priority", Evaluation: "第二次评价", Provider: "openai", Model: "test-model", AnalyzedAt: time.Now().UTC().Add(time.Second)}
	if err := store.CompleteAIItem(ctx, secondTask, secondClaimed.ID, secondResult, "second", ""); err != nil {
		t.Fatal(err)
	}
	latest, err := store.GetJob(ctx, claimed.Job.ID)
	if err != nil || latest.Analysis == nil || latest.Analysis.Evaluation != "第二次评价" {
		t.Fatalf("unexpected latest analysis: %#v err=%v", latest.Analysis, err)
	}
	if err := store.DeleteAITask(ctx, secondTask.ID); err != nil {
		t.Fatal(err)
	}
	restored, err := store.GetJob(ctx, claimed.Job.ID)
	if err != nil || restored.Analysis == nil || restored.Analysis.Evaluation != "第一次评价" {
		t.Fatalf("previous analysis was not restored: %#v err=%v", restored.Analysis, err)
	}
	if err := store.DeleteTask(ctx, firstSource.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteTask(ctx, secondSource.ID); err != nil {
		t.Fatal(err)
	}
	tasks, err := store.ListAITasks(ctx)
	if err != nil || len(tasks) != 1 || tasks[0].SourceTaskNames == nil {
		t.Fatalf("deleted sources must produce an empty name array: %#v err=%v", tasks, err)
	}
}

func TestCollectionSalaryStrategiesAndDeletion(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	jobs := []job.CollectedJob{
		{SourceJobID: "low", SourceURL: "https://www.zhipin.com/job_detail/low.html", Title: "Go 实习生", JobType: "internship", SalaryText: "180-280元/天"},
		{SourceJobID: "high", SourceURL: "https://www.zhipin.com/job_detail/high.html", Title: "Go 实习生", JobType: "internship", SalaryText: "250-300元/天"},
	}
	lowerTask, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go", JobType: "internship", PayUnit: "day_cny", MinPay: 250, PayStrategy: "lower_bound"})
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := store.RecordListing(ctx, lowerTask.ID, 1, len(jobs), "lower", "", jobs)
	if err != nil || accepted != 1 {
		t.Fatalf("lower-bound accepted=%d err=%v", accepted, err)
	}
	upperTask, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go", JobType: "internship", PayUnit: "day_cny", MinPay: 250, PayStrategy: "upper_bound"})
	if err != nil {
		t.Fatal(err)
	}
	accepted, err = store.RecordListing(ctx, upperTask.ID, 1, len(jobs), "upper", "", jobs)
	if err != nil || accepted != 2 {
		t.Fatalf("upper-bound accepted=%d err=%v", accepted, err)
	}
	completeTaskDetails(t, store, ctx, lowerTask.ID, jobs)
	completeTaskDetails(t, store, ctx, upperTask.ID, jobs)
	threshold := 250
	lowerPage, err := store.ListJobs(ctx, job.Query{Page: 1, PageSize: 20, CollectionTaskIDs: []string{upperTask.ID}, PayUnit: "day_cny", MinPay: &threshold, PayStrategy: "lower_bound"})
	if err != nil || lowerPage.Total != 1 {
		t.Fatalf("lower-bound query=%#v err=%v", lowerPage, err)
	}
	upperPage, err := store.ListJobs(ctx, job.Query{Page: 1, PageSize: 20, CollectionTaskIDs: []string{upperTask.ID}, PayUnit: "day_cny", MinPay: &threshold, PayStrategy: "upper_bound"})
	if err != nil || upperPage.Total != 2 {
		t.Fatalf("upper-bound query=%#v err=%v", upperPage, err)
	}
	removed, err := store.DeleteCollectionResult(ctx, []string{upperTask.ID}, upperPage.Items[0].ID)
	if err != nil || removed != 1 {
		t.Fatalf("remove result=%d err=%v", removed, err)
	}
	if err := store.DeleteTask(ctx, lowerTask.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetTask(ctx, lowerTask.ID); err != sql.ErrNoRows {
		t.Fatalf("deleted task still exists: %v", err)
	}
}

func TestCollectionDefaultsAndJobTargetLimit(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()

	defaults, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go"})
	if err != nil {
		t.Fatal(err)
	}
	if defaults.Plan.MaxJobs != 30 || defaults.Plan.MaxScanJobs != 200 || defaults.Plan.MaxPages != 100 || defaults.Plan.IntervalMS != 1000 {
		t.Fatalf("unexpected defaults: %#v", defaults.Plan)
	}

	limited, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go", MaxJobs: 1, MaxScanJobs: 10, MaxPages: 100, IntervalMS: 1000})
	if err != nil {
		t.Fatal(err)
	}
	jobs := []job.CollectedJob{
		{SourceJobID: "target-1", SourceURL: "https://www.zhipin.com/job_detail/target-1.html", Title: "Go 开发"},
		{SourceJobID: "target-2", SourceURL: "https://www.zhipin.com/job_detail/target-2.html", Title: "Go 后端"},
	}
	if _, err := store.RecordListing(ctx, limited.ID, 1, len(jobs), "current", "", jobs); err != nil {
		t.Fatal(err)
	}
	completeTaskDetails(t, store, ctx, limited.ID, jobs)
	updated, err := store.GetTask(ctx, limited.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ScannedJobs != 2 || updated.CollectedJobs != 1 || updated.ExcludedDetails != 1 || updated.Status != domain.StatusCompleted {
		t.Fatalf("target limit was not enforced: %#v", updated)
	}

	scanLimited, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go", JobType: "internship", MaxJobs: 2, MaxScanJobs: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.RecordListing(ctx, scanLimited.ID, 1, len(jobs), "current", "next", jobs); err != nil {
		t.Fatal(err)
	}
	scanLimited, err = store.GetTask(ctx, scanLimited.ID)
	if err != nil {
		t.Fatal(err)
	}
	if scanLimited.ScannedJobs != 2 || scanLimited.CollectedJobs != 0 || scanLimited.Status != domain.StatusDetail {
		t.Fatalf("scan limit was not enforced: %#v", scanLimited)
	}
}

func TestCollectionDoesNotCompleteWhileDetailsAreProcessing(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	task, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go", MaxJobs: 2})
	if err != nil {
		t.Fatal(err)
	}
	jobs := []job.CollectedJob{
		{SourceJobID: "processing-1", SourceURL: "https://www.zhipin.com/job_detail/processing-1.html", Title: "Go 开发"},
		{SourceJobID: "processing-2", SourceURL: "https://www.zhipin.com/job_detail/processing-2.html", Title: "Go 后端"},
	}
	if _, err := store.RecordListing(ctx, task.ID, 1, len(jobs), "current", "", jobs); err != nil {
		t.Fatal(err)
	}
	if _, err := store.NextDetail(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.NextDetail(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	item, err := store.NextDetail(ctx, task.ID)
	if err != nil || item != nil {
		t.Fatalf("expected processing wait: item=%#v err=%v", item, err)
	}
	updated, err := store.GetTask(ctx, task.ID)
	if err != nil || updated.Status != domain.StatusDetail || updated.PendingDetails != 2 {
		t.Fatalf("task completed while details were processing: %#v err=%v", updated, err)
	}
}

func TestVerificationPauseBlocksFollowingTasks(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	first, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetTaskStatus(ctx, first.ID, domain.StatusPaused, "检测到登录页、验证码或平台验证，需要用户处理"); err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Java"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.ActiveTask(ctx); err != sql.ErrNoRows {
		t.Fatalf("verification pause did not block queue: %v", err)
	}
	if err := store.SetTaskStatus(ctx, first.ID, domain.StatusStopped, "用户停止"); err != nil {
		t.Fatal(err)
	}
	active, err := store.ActiveTask(ctx)
	if err != nil || active.ID != second.ID {
		t.Fatalf("queue did not resume after blocker stopped: %#v err=%v", active, err)
	}
}

func TestWorkerFailureSchedulesSameTaskRetry(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	first, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Java"})
	if err != nil {
		t.Fatal(err)
	}
	delay, err := store.ScheduleTaskRetry(ctx, first.ID, "页面暂时不可用")
	if err != nil || delay != 3*time.Second {
		t.Fatalf("unexpected retry schedule: %s err=%v", delay, err)
	}
	if _, err := store.ActiveTask(ctx); err != sql.ErrNoRows {
		t.Fatalf("another task ran during retry delay: %v", err)
	}
	if _, err := store.db.ExecContext(ctx, `UPDATE collection_tasks SET retry_after=datetime('now','-1 second') WHERE id=?`, first.ID); err != nil {
		t.Fatal(err)
	}
	active, err := store.ActiveTask(ctx)
	if err != nil || active.ID != first.ID || active.ID == second.ID || active.RetryCount != 1 {
		t.Fatalf("retry did not return the same task: %#v err=%v", active, err)
	}
}

func TestDetailRechecksPrivateSalaryAndEducation(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	task, err := store.CreateTask(ctx, domain.SearchPlan{Keyword: "Go", JobType: "internship", Education: "本科", PayUnit: "day_cny", MinPay: 260, PayStrategy: "lower_bound", MaxJobs: 2})
	if err != nil {
		t.Fatal(err)
	}
	candidates := []job.CollectedJob{
		{SourceJobID: "private-low", SourceURL: "https://www.zhipin.com/job_detail/private-low.html", Title: "Go 实习生", JobType: "internship", SalaryText: "\uE032\uE030\uE030-\uE032\uE035\uE030元/天", EducationText: "本科"},
		{SourceJobID: "private-high", SourceURL: "https://www.zhipin.com/job_detail/private-high.html", Title: "Go 实习生", JobType: "internship", SalaryText: "\uE033\uE030\uE030-\uE033\uE035\uE030元/天", EducationText: "本科"},
	}
	if accepted, err := store.RecordListing(ctx, task.ID, 1, len(candidates), "current", "", candidates); err != nil || accepted != 2 {
		t.Fatalf("private salary candidates=%d err=%v", accepted, err)
	}
	details := []job.CollectedJob{
		{SourceJobID: "private-low", SourceURL: candidates[0].SourceURL, Title: "Go 实习生", JobType: "internship", SalaryText: "200-250元/天", EducationText: "本科"},
		{SourceJobID: "private-high", SourceURL: candidates[1].SourceURL, Title: "Go 实习生", JobType: "internship", SalaryText: "300-350元/天", EducationText: "本科"},
	}
	completeTaskDetails(t, store, ctx, task.ID, details)
	updated, err := store.GetTask(ctx, task.ID)
	if err != nil || updated.CollectedJobs != 1 || updated.ExcludedDetails != 1 {
		t.Fatalf("detail recheck failed: %#v err=%v", updated, err)
	}
	page, err := store.ListJobs(ctx, job.Query{Page: 1, PageSize: 20, CollectionTaskIDs: []string{task.ID}})
	if err != nil || page.Total != 1 || page.Items[0].SalaryText != "300-350元/天" {
		t.Fatalf("unexpected final collection results: %#v err=%v", page, err)
	}
}

func TestMigrationsAreIdempotent(t *testing.T) {
	dir := t.TempDir()
	first, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	_ = second.Close()
}

func completeTaskDetails(t *testing.T, store *Store, ctx context.Context, taskID string, jobs []job.CollectedJob) {
	t.Helper()
	byURL := make(map[string]job.CollectedJob, len(jobs))
	for _, item := range jobs {
		byURL[item.SourceURL] = item
	}
	for {
		item, err := store.NextDetail(ctx, taskID)
		if err != nil {
			t.Fatal(err)
		}
		if item == nil {
			return
		}
		collected, ok := byURL[item.SourceURL]
		if !ok {
			t.Fatalf("missing detail fixture for %s", item.SourceURL)
		}
		if err := store.CompleteDetail(ctx, taskID, item.ID, collected, ""); err != nil {
			t.Fatal(err)
		}
	}
}
