package httpapi

import (
	"database/sql"
	"net/http"

	domain "boss-ai/internal/domain/analysis"
)

func (s *Server) listAITasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.store.ListAITasks(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (s *Server) createAITask(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name          string   `json:"name"`
		SourceTaskIDs []string `json:"sourceTaskIds"`
		JobIDs        []string `json:"jobIds"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	settings, err := s.store.GetAISettings(r.Context())
	if err != nil || settings.Provider == "" || settings.Model == "" {
		writeError(w, http.StatusBadRequest, "请先保存 AI 配置")
		return
	}
	task, err := s.store.CreateAITask(r.Context(), body.Name, body.SourceTaskIDs, body.JobIDs, settings)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.aiRunner.Start(task.ID)
	writeJSON(w, http.StatusCreated, task)
}

func (s *Server) getAITask(w http.ResponseWriter, r *http.Request) {
	task, err := s.store.GetAITask(r.Context(), r.PathValue("id"))
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "AI 分析任务不存在")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *Server) listAITaskItems(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListAITaskItems(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) pauseAITask(w http.ResponseWriter, r *http.Request) {
	if err := s.aiRunner.Pause(r.PathValue("id")); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) resumeAITask(w http.ResponseWriter, r *http.Request) {
	task, err := s.store.GetAITask(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "AI 分析任务不存在")
		return
	}
	if task.Status != domain.StatusPaused {
		writeError(w, http.StatusConflict, "只有已暂停任务可以继续")
		return
	}
	s.aiRunner.Start(task.ID)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) stopAITask(w http.ResponseWriter, r *http.Request) {
	if err := s.aiRunner.Stop(r.PathValue("id")); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) retryAITask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.RetryFailedAIItems(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.aiRunner.Start(id)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteAITask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = s.aiRunner.Stop(id)
	if err := s.store.DeleteAITask(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
