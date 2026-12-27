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

type refRecorder struct {
	hosting.GitHostingService
	ref, branch *string
}

func (s *refRecorder) GetFiles(_ context.Context, _ *hosting.Repository, _ string, opts *hosting.GetFileOpts) (*hosting.File, []hosting.File, error) {
	s.ref = opts.Ref
	return &hosting.File{}, nil, nil
}

func (s *refRecorder) GetRawFile(_ context.Context, _ *hosting.Repository, _ string, opts *hosting.GetFileOpts) ([]byte, error) {
	s.ref = opts.Ref
	return nil, nil
}

func (s *refRecorder) CreateFile(_ context.Context, _ *hosting.Repository, _ *hosting.File, opts *hosting.CreateFileOpts) (*hosting.File, *hosting.Commit, error) {
	s.branch = opts.Branch
	return nil, &hosting.Commit{}, nil
}

func serveFiles(service hosting.GitHostingService, req *http.Request) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	h := api.NewHandler(nil, nil)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("hosting", service)
		c.Set("repo", &hosting.Repository{})
	})
	router.GET("/files/*path", h.GetFiles)
	router.POST("/files/*path", h.CreateFile)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func TestGetFilesRef(t *testing.T) {
	for name, accept := range map[string]string{"json": gin.MIMEJSON, "raw": api.RawMimeTypes} {
		t.Run(name, func(t *testing.T) {
			service := &refRecorder{}
			req := httptest.NewRequest(http.MethodGet, "/files/a.txt?ref=dev", nil)
			req.Header.Set("Accept", accept)

			w := serveFiles(service, req)

			assert.Equal(t, http.StatusOK, w.Code)
			if assert.NotNil(t, service.ref) {
				assert.Equal(t, "dev", *service.ref)
			}
		})
	}
}

func TestCreateFileWithoutBranch(t *testing.T) {
	service := &refRecorder{}
	req := httptest.NewRequest(http.MethodPost, "/files/a.txt", strings.NewReader(`{"content":"x","encoding":"text"}`))
	req.Header.Set("Content-Type", gin.MIMEJSON)

	w := serveFiles(service, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Nil(t, service.branch)
}
