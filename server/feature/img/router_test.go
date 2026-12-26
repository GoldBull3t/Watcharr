package img

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sbondCo/Watcharr/config"
	"github.com/sbondCo/Watcharr/router"
)

func TestImgRouter_RejectsTraversal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldDataPath := config.DataPath
	config.DataPath = t.TempDir()
	defer func() { config.DataPath = oldDataPath }()

	eng := gin.New()
	api := eng.Group("/api")
	NewRouter(&router.BaseRouter{Router: api}).AddRoutes()

	paths := []string{
		"/api/img/..%2f..%2fetc%2fpasswd",
		"/api/img/../../../etc/passwd",
		"/api/img/",
	}

	for _, p := range paths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		w := httptest.NewRecorder()
		eng.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest && w.Code != http.StatusNotFound && w.Code != http.StatusMovedPermanently {
			t.Fatalf("expected traversal rejection for %q, got %d (loc=%q)", p, w.Code, w.Header().Get("Location"))
		}
	}
}
