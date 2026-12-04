package selfcloud_backend

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCorsMiddlewareAllowsFrontendCredentials(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodOptions} {
		t.Run(method, func(t *testing.T) {
			nextCalled := false
			handler := CorsMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				nextCalled = true
			}))
			request := httptest.NewRequest(method, "/api/projects", nil)
			request.Header.Set("Origin", "http://localhost:5173")
			if method == http.MethodOptions {
				request.Header.Set("sec-fetch-mode", "cors")
			}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if got := response.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
				t.Errorf("Access-Control-Allow-Origin = %q", got)
			}
			if got := response.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
				t.Errorf("Access-Control-Allow-Credentials = %q", got)
			}
			if method == http.MethodOptions && response.Code != http.StatusNoContent {
				t.Errorf("OPTIONS status = %d, want %d", response.Code, http.StatusNoContent)
			}
			if method == http.MethodGet && !nextCalled {
				t.Error("GET did not reach next handler")
			}
		})
	}
}
