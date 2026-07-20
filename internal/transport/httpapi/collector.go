package httpapi

import (
	"database/sql"
	"net/http"

	domain "boss-ai/internal/domain/collection"
	"boss-ai/internal/domain/job"
)

func (s *Server) activeTask(writer http.ResponseWriter, request *http.Request) {
	task, err := s.store.ActiveTask(request.Context())
	if err == sql.ErrNoRows {
		writer.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"task": task, "startUrl": bossSearchURL(task.Plan)})
}

func (s *Server) heartbeat(writer http.ResponseWriter, request *http.Request) {
	var body struct {
		TaskID     string `json:"taskId"`
		WorkerID   string `json:"workerId"`
		CurrentURL string `json:"currentUrl"`
		Version    string `json:"version"`
	}
	if err := readJSON(request, &body); err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	if body.WorkerID == "" {
		writeError(writer, http.StatusBadRequest, "缺少 Worker ID")
		return
	}
	if err := s.store.Heartbeat(request.Context(), body.TaskID, body.WorkerID, body.CurrentURL, body.Version); err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (s *Server) collectorStatus(writer http.ResponseWriter, request *http.Request) {
	status, err := s.store.CollectorStatus(request.Context())
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(writer, http.StatusOK, status)
}

func (s *Server) recordListing(writer http.ResponseWriter, request *http.Request) {
	var body struct {
		TaskID     string             `json:"taskId"`
		Page       int                `json:"page"`
		Scanned    int                `json:"scanned"`
		CurrentURL string             `json:"currentUrl"`
		NextURL    string             `json:"nextUrl"`
		Jobs       []job.CollectedJob `json:"jobs"`
	}
	if err := readJSON(request, &body); err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	accepted, err := s.store.RecordListing(request.Context(), body.TaskID, body.Page, body.Scanned, body.CurrentURL, body.NextURL, body.Jobs)
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	updated, err := s.store.GetTask(request.Context(), body.TaskID)
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"accepted": accepted, "scannedJobs": updated.ScannedJobs, "collectedJobs": updated.CollectedJobs, "status": updated.Status})
}

func (s *Server) nextDetail(writer http.ResponseWriter, request *http.Request) {
	item, err := s.store.NextDetail(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	if item == nil {
		task, taskErr := s.store.GetTask(request.Context(), request.PathValue("id"))
		if taskErr != nil {
			writeError(writer, http.StatusInternalServerError, taskErr.Error())
			return
		}
		if task.Status != domain.StatusCompleted {
			writeJSON(writer, http.StatusAccepted, map[string]bool{"waiting": true})
			return
		}
		writer.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(writer, http.StatusOK, item)
}

func (s *Server) completeDetail(writer http.ResponseWriter, request *http.Request) {
	var body struct {
		Job   job.CollectedJob `json:"job"`
		Error string           `json:"error"`
	}
	if err := readJSON(request, &body); err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.CompleteDetail(request.Context(), request.PathValue("id"), request.PathValue("itemId"), body.Job, body.Error); err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (s *Server) collectorPause(writer http.ResponseWriter, request *http.Request) {
	var body struct {
		Reason string `json:"reason"`
	}
	if err := readJSON(request, &body); err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	delay, err := s.store.ScheduleTaskRetry(request.Context(), request.PathValue("id"), body.Reason)
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]int{"retryInSeconds": int(delay.Seconds())})
}
