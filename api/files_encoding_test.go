package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/thegalactiks/giteway/api"
	"github.com/thegalactiks/giteway/hosting"
)

type encodingRecorder struct {
	hosting.GitHostingService
	encoding hosting.Encoding
}

func (s *encodingRecorder) CreateFile(_ context.Context, _ *hosting.Repository, file *hosting.File, _ *hosting.CreateFileOpts) (*hosting.File, *hosting.Commit, error) {
	s.encoding = *file.Encoding
	return nil, &hosting.Commit{}, nil
}

func (s *encodingRecorder) UpdateFile(_ context.Context, _ *hosting.Repository, file *hosting.File, _ *hosting.UpdateFileOpts) (*hosting.File, *hosting.Commit, error) {
	s.encoding = *file.Encoding
	return nil, &hosting.Commit{}, nil
}

func TestFileWriteDefaultEncoding(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := &encodingRecorder{}
	h := api.NewHandler(nil, nil)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("hosting", service)
		c.Set("repo", &hosting.Repository{})
	})
	router.POST("/files/*path", h.CreateFile)
	router.PUT("/files/*path", h.UpdateFile)

	for method, status := range map[string]int{http.MethodPost: http.StatusCreated, http.MethodPut: http.StatusOK} {
		for body, want := range map[string]hosting.Encoding{
			`{"content":"x"}`:                     hosting.TextEncoding,
			`{"content":"x","encoding":"base64"}`: hosting.Base64Encoding,
		} {
			t.Run(method+" "+string(want), func(t *testing.T) {
				req := httptest.NewRequest(method, "/files/a.txt", strings.NewReader(body))
				req.Header.Set("Content-Type", gin.MIMEJSON)
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				assert.Equal(t, status, w.Code)
				assert.Equal(t, want, service.encoding)
			})
		}
	}
}
