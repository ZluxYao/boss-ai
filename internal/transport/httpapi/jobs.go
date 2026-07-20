package httpapi

import (
	"database/sql"
	"net/http"
	"strconv"

	"boss-ai/internal/domain/job"
)

func (s *Server) listJobs(writer http.ResponseWriter, request *http.Request) {
	values := request.URL.Query()
	query := job.Query{
		Page: parseInt(values.Get("page"), 1), PageSize: parseInt(values.Get("pageSize"), 30),
		Keyword: values.Get("keyword"), City: values.Get("city"), Status: job.Status(values.Get("status")),
		JobType: values.Get("jobType"), Education: values.Get("education"),
		SalaryStrategy: values.Get("salaryStrategy"), OnlyAnalyzed: values.Get("onlyAnalyzed") == "true",
		CollectionTaskIDs: values["collectionTaskId"], PayUnit: values.Get("payUnit"),
		PayStrategy:       values.Get("payStrategy"),
		IncludeUnknownPay: values.Get("includeUnknownPay") == "true",
	}
	if raw := values.Get("minSalaryK"); raw != "" {
		value := parseInt(raw, 0)
		query.MinSalaryK = &value
	}
	if raw := values.Get("minPay"); raw != "" {
		value := parseInt(raw, 0)
		query.MinPay = &value
	}
	if raw := values.Get("maxPay"); raw != "" {
		value := parseInt(raw, 0)
		query.MaxPay = &value
	}
	page, err := s.store.ListJobs(request.Context(), query)
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(writer, http.StatusOK, page)
}

func (s *Server) deleteCollectionResult(writer http.ResponseWriter, request *http.Request) {
	taskIDs := request.URL.Query()["collectionTaskId"]
	if len(taskIDs) == 0 {
		writeError(writer, http.StatusBadRequest, "请至少选择一个采集任务")
		return
	}
	if _, err := s.store.DeleteCollectionResult(request.Context(), taskIDs, request.PathValue("jobId")); err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (s *Server) getJob(writer http.ResponseWriter, request *http.Request) {
	item, err := s.store.GetJob(request.Context(), request.PathValue("id"))
	if err == sql.ErrNoRows {
		writeError(writer, http.StatusNotFound, "岗位不存在")
		return
	}
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(writer, http.StatusOK, item)
}

func (s *Server) updateJob(writer http.ResponseWriter, request *http.Request) {
	var body struct {
		Status job.Status `json:"status"`
		Note   string     `json:"note"`
	}
	if err := readJSON(request, &body); err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.UpdateJob(request.Context(), request.PathValue("id"), body.Status, body.Note); err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func parseInt(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
