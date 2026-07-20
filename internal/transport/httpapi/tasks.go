package httpapi

import (
	"database/sql"
	"net/http"
	"net/url"

	domain "boss-ai/internal/domain/collection"
	"github.com/pkg/browser"
)

func (s *Server) listTasks(writer http.ResponseWriter, request *http.Request) {
	tasks, err := s.store.ListTasks(request.Context())
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(writer, http.StatusOK, tasks)
}

func (s *Server) createTask(writer http.ResponseWriter, request *http.Request) {
	var plan domain.SearchPlan
	if err := readJSON(request, &plan); err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	if plan.Keyword == "" {
		writeError(writer, http.StatusBadRequest, "请填写岗位关键词")
		return
	}
	task, err := s.store.CreateTask(request.Context(), plan)
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"task": task, "startUrl": bossSearchURL(task.Plan)})
}

func (s *Server) getTask(writer http.ResponseWriter, request *http.Request) {
	task, err := s.store.GetTask(request.Context(), request.PathValue("id"))
	if err == sql.ErrNoRows {
		writeError(writer, http.StatusNotFound, "采集任务不存在")
		return
	}
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(writer, http.StatusOK, task)
}

func (s *Server) pauseTask(writer http.ResponseWriter, request *http.Request) {
	s.setTaskStatus(writer, request, domain.StatusPaused, "用户暂停")
}

func (s *Server) resumeTask(writer http.ResponseWriter, request *http.Request) {
	s.setTaskStatus(writer, request, domain.StatusListing, "resume")
}

func (s *Server) stopTask(writer http.ResponseWriter, request *http.Request) {
	s.setTaskStatus(writer, request, domain.StatusStopped, "用户停止")
}

func (s *Server) deleteTask(writer http.ResponseWriter, request *http.Request) {
	err := s.store.DeleteTask(request.Context(), request.PathValue("id"))
	if err == sql.ErrNoRows {
		writeError(writer, http.StatusNotFound, "采集任务不存在")
		return
	}
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (s *Server) openTaskBrowser(writer http.ResponseWriter, request *http.Request) {
	task, err := s.store.GetTask(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, http.StatusNotFound, "采集任务不存在")
		return
	}
	if err := browser.OpenURL(bossSearchURL(task.Plan)); err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (s *Server) setTaskStatus(writer http.ResponseWriter, request *http.Request, status domain.Status, reason string) {
	if err := s.store.SetTaskStatus(request.Context(), request.PathValue("id"), status, reason); err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func bossSearchURL(plan domain.SearchPlan) string {
	query := url.Values{"query": []string{plan.Keyword}}
	if plan.CityCode != "" {
		query.Set("city", plan.CityCode)
	}
	if code := map[string]string{"full_time": "1901", "internship": "1902", "part_time": "1903"}[plan.JobType]; code != "" {
		query.Set("jobType", code)
	}
	if code := map[string]string{"应届生": "102", "1年以内": "103", "1-3年": "104", "3-5年": "105", "5-10年": "106", "10年以上": "107"}[plan.Experience]; code != "" {
		query.Set("experience", code)
	}
	if code := map[string]string{"大专": "202", "本科": "203", "硕士": "204", "博士": "205", "中专/中技": "206", "高中": "207", "初中及以下": "208"}[plan.Education]; code != "" {
		query.Set("degree", code)
	}
	return "https://www.zhipin.com/web/geek/jobs?" + query.Encode()
}
