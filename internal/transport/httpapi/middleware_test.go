package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORSAllowsDeletePreflight(t *testing.T) {
	server := &Server{}
	handler := server.cors(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("预检请求不应进入业务处理器")
	}))
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/collection-tasks/example", nil)
	request.Header.Set("Origin", "http://127.0.0.1:34115")
	request.Header.Set("Access-Control-Request-Method", http.MethodDelete)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("预检状态码 = %d，期望 %d", recorder.Code, http.StatusNoContent)
	}
	allowed := recorder.Header().Get("Access-Control-Allow-Methods")
	if !strings.Contains(allowed, http.MethodDelete) {
		t.Fatalf("允许方法 %q 中缺少 DELETE", allowed)
	}
}
