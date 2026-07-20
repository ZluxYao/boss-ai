package httpapi

import (
	"net/http"
	"time"
)

func (s *Server) health(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{
		"status": "ok", "version": "0.1.0", "protocolVersion": 1, "time": time.Now(),
	})
}

func (s *Server) collectorSettings(writer http.ResponseWriter, request *http.Request) {
	if !allowedOrigin(request.Header.Get("Origin")) {
		writeError(writer, http.StatusForbidden, "不允许的来源")
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"token": s.collectorToken})
}
