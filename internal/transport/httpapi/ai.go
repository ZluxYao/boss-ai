package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"boss-ai/internal/analyzer"
	store "boss-ai/internal/repository/sqlite"
)

func (s *Server) getAISettings(writer http.ResponseWriter, request *http.Request) {
	settings, err := s.store.GetAISettings(request.Context())
	if err == sql.ErrNoRows {
		writeJSON(writer, http.StatusOK, store.AISettings{})
		return
	}
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	// 前端只需要知道密钥是否存在，不回传完整密钥。
	hasKey := settings.APIKey != ""
	settings.APIKey = ""
	writeJSON(writer, http.StatusOK, map[string]any{"settings": settings, "hasApiKey": hasKey})
}

func (s *Server) saveAISettings(writer http.ResponseWriter, request *http.Request) {
	var settings store.AISettings
	if err := readJSON(request, &settings); err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	if settings.APIKey == "" {
		if current, err := s.store.GetAISettings(request.Context()); err == nil {
			settings.APIKey = current.APIKey
		}
	}
	if err := s.store.SaveAISettings(request.Context(), settings); err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (s *Server) testAI(writer http.ResponseWriter, request *http.Request) {
	var settings store.AISettings
	if err := readJSON(request, &settings); err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	if settings.APIKey == "" {
		if current, err := s.store.GetAISettings(request.Context()); err == nil {
			settings.APIKey = current.APIKey
		}
	}
	ctx, cancel := context.WithTimeout(request.Context(), 30*time.Second)
	defer cancel()
	if err := s.analyzer.Test(ctx, analyzer.Config{Provider: settings.Provider, BaseURL: settings.BaseURL, APIKey: settings.APIKey, Model: settings.Model}); err != nil {
		writeError(writer, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) analyzeJobs(writer http.ResponseWriter, request *http.Request) {
	var body struct {
		JobIDs []string `json:"jobIds"`
	}
	if err := readJSON(request, &body); err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	if len(body.JobIDs) == 0 || len(body.JobIDs) > 50 {
		writeError(writer, http.StatusBadRequest, "一次请选择 1 到 50 个岗位")
		return
	}
	settings, err := s.store.GetAISettings(request.Context())
	if err != nil {
		writeError(writer, http.StatusBadRequest, "请先保存 AI 配置")
		return
	}
	config := analyzer.Config{Provider: settings.Provider, BaseURL: settings.BaseURL, APIKey: settings.APIKey, Model: settings.Model}
	type itemResult struct {
		JobID  string `json:"jobId"`
		Cached bool   `json:"cached,omitempty"`
		Error  string `json:"error,omitempty"`
	}
	results := make([]itemResult, 0, len(body.JobIDs))
	for _, id := range body.JobIDs {
		item, err := s.store.GetJob(request.Context(), id)
		if err != nil {
			results = append(results, itemResult{JobID: id, Error: err.Error()})
			continue
		}
		cacheKey := analyzer.CacheKey(config, settings.Preference, item)
		if existing, err := s.store.AnalysisHash(request.Context(), id); err == nil && existing == cacheKey {
			results = append(results, itemResult{JobID: id, Cached: true})
			continue
		}
		ctx, cancel := context.WithTimeout(request.Context(), 90*time.Second)
		analysis, hashValue, err := s.analyzer.Analyze(ctx, config, settings.Preference, item)
		cancel()
		if err == nil {
			err = s.store.SaveAnalysis(request.Context(), analysis, hashValue)
		}
		result := itemResult{JobID: id}
		if err != nil {
			result.Error = err.Error()
		}
		results = append(results, result)
	}
	writeJSON(writer, http.StatusOK, map[string]any{"results": results})
}
