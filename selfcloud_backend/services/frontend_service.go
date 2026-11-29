package services

import (
	"net/http"
	"os"
	"strings"
)

type IFrontendService interface {
	Middleware(next http.Handler) http.Handler
}
type FrontendService struct {
	frontendDir string
}

func NewFrontendService(frontendDir string) *FrontendService {
	return &FrontendService{
		frontendDir: frontendDir,
	}
}

func (f *FrontendService) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			filePath := f.frontendDir + r.URL.Path
			if file, err := os.Stat(filePath); err != nil || file.IsDir() {
				filePath = f.frontendDir + "/index.html"
			}

			http.ServeFile(w, r, filePath)
			return
		}
		next.ServeHTTP(w, r)
	})
}
