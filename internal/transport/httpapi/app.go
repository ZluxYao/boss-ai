package httpapi

import (
	"net/http"

	"github.com/pkg/browser"
)

// openWebApp 使用本次实际监听的地址打开网页版，端口回退时也能打开正确页面。
func (s *Server) openWebApp(writer http.ResponseWriter, _ *http.Request) {
	if err := browser.OpenURL("http://" + s.server.Addr); err != nil {
		writeError(writer, http.StatusInternalServerError, err.Error())
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
