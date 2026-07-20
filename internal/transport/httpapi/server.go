package httpapi

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"time"

	"boss-ai/internal/aitask"
	"boss-ai/internal/analyzer"
	"boss-ai/internal/repository/sqlite"
)

type Server struct {
	store          *sqlite.Store
	analyzer       *analyzer.Service
	aiRunner       *aitask.Runner
	collectorToken string
	assets         fs.FS
	server         *http.Server
}

func New(address string, store *sqlite.Store, analyzerService *analyzer.Service, collectorToken string, assets fs.FS) *Server {
	runner := aitask.New(store, analyzerService)
	instance := &Server{store: store, analyzer: analyzerService, aiRunner: runner, collectorToken: collectorToken, assets: assets}
	instance.server = &http.Server{
		Addr: address, Handler: instance.routes(), ReadHeaderTimeout: 10 * time.Second,
	}
	return instance
}

func (s *Server) Start() error {
	if err := s.store.PauseRunningAITasks(context.Background()); err != nil {
		return err
	}
	listener, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return err
	}
	go func() {
		if err := s.server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("本地 HTTP 服务异常退出", "error", err)
		}
	}()
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.aiRunner.Shutdown()
	return s.server.Shutdown(ctx)
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", s.health)
	mux.HandleFunc("POST /api/v1/app/open-web", s.openWebApp)
	mux.HandleFunc("GET /api/v1/settings/collector", s.collectorSettings)

	mux.HandleFunc("GET /api/v1/jobs", s.listJobs)
	mux.HandleFunc("GET /api/v1/jobs/{id}", s.getJob)
	mux.HandleFunc("PATCH /api/v1/jobs/{id}", s.updateJob)
	mux.HandleFunc("DELETE /api/v1/collection-results/{jobId}", s.deleteCollectionResult)

	mux.HandleFunc("GET /api/v1/collection-tasks", s.listTasks)
	mux.HandleFunc("POST /api/v1/collection-tasks", s.createTask)
	mux.HandleFunc("GET /api/v1/collection-tasks/{id}", s.getTask)
	mux.HandleFunc("POST /api/v1/collection-tasks/{id}/pause", s.pauseTask)
	mux.HandleFunc("POST /api/v1/collection-tasks/{id}/resume", s.resumeTask)
	mux.HandleFunc("POST /api/v1/collection-tasks/{id}/stop", s.stopTask)
	mux.HandleFunc("POST /api/v1/collection-tasks/{id}/open-browser", s.openTaskBrowser)
	mux.HandleFunc("DELETE /api/v1/collection-tasks/{id}", s.deleteTask)

	mux.Handle("GET /api/v1/collector/active-task", s.requireCollector(http.HandlerFunc(s.activeTask)))
	mux.Handle("POST /api/v1/collector/heartbeat", s.requireCollector(http.HandlerFunc(s.heartbeat)))
	mux.HandleFunc("GET /api/v1/collector/status", s.collectorStatus)
	mux.Handle("POST /api/v1/collector/listing", s.requireCollector(http.HandlerFunc(s.recordListing)))
	mux.Handle("GET /api/v1/collector/tasks/{id}/next-detail", s.requireCollector(http.HandlerFunc(s.nextDetail)))
	mux.Handle("POST /api/v1/collector/tasks/{id}/details/{itemId}", s.requireCollector(http.HandlerFunc(s.completeDetail)))
	mux.Handle("POST /api/v1/collector/tasks/{id}/pause", s.requireCollector(http.HandlerFunc(s.collectorPause)))

	mux.HandleFunc("GET /api/v1/ai/settings", s.getAISettings)
	mux.HandleFunc("PUT /api/v1/ai/settings", s.saveAISettings)
	mux.HandleFunc("POST /api/v1/ai/test", s.testAI)
	mux.HandleFunc("POST /api/v1/ai/analyze", s.analyzeJobs)
	mux.HandleFunc("GET /api/v1/ai/tasks", s.listAITasks)
	mux.HandleFunc("POST /api/v1/ai/tasks", s.createAITask)
	mux.HandleFunc("GET /api/v1/ai/tasks/{id}", s.getAITask)
	mux.HandleFunc("GET /api/v1/ai/tasks/{id}/items", s.listAITaskItems)
	mux.HandleFunc("POST /api/v1/ai/tasks/{id}/pause", s.pauseAITask)
	mux.HandleFunc("POST /api/v1/ai/tasks/{id}/resume", s.resumeAITask)
	mux.HandleFunc("POST /api/v1/ai/tasks/{id}/stop", s.stopAITask)
	mux.HandleFunc("POST /api/v1/ai/tasks/{id}/retry", s.retryAITask)
	mux.HandleFunc("DELETE /api/v1/ai/tasks/{id}", s.deleteAITask)

	if s.assets != nil {
		mux.Handle("/", http.FileServer(http.FS(s.assets)))
	}
	return s.cors(mux)
}
