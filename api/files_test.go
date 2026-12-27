package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/api"
	"github.com/thegalactiks/giteway/hosting"
)

type fileRecorder struct {
	hosting.GitHostingService
	file *hosting.File
}

func (s *fileRecorder) CreateFile(_ context.Context, _ *hosting.Repository, file *hosting.File, _ *hosting.CreateFileOpts) (*hosting.File, *hosting.Commit, error) {
	s.file = file
	return file, &hosting.Commit{}, nil
}

func (s *fileRecorder) UpdateFile(_ context.Context, _ *hosting.Repository, file *hosting.File, _ *hosting.UpdateFileOpts) (*hosting.File, *hosting.Commit, error) {
	s.file = file
	return file, &hosting.Commit{}, nil
}

func TestFileWriteEncoding(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		for _, tc := range []struct {
			name, contentType, body string
			want                    hosting.Encoding
		}{
			{"omitted", gin.MIMEJSON, `{"content":"x"}`, hosting.TextEncoding},
			{"explicit", gin.MIMEJSON, `{"content":"eA==","encoding":"base64"}`, hosting.Base64Encoding},
			{"form", gin.MIMEPOSTForm, "content=x", hosting.TextEncoding},
			{"empty", gin.MIMEJSON, `{"content":"x","encoding":""}`, ""},
			{"unsupported", gin.MIMEJSON, `{"content":"x","encoding":"unknown"}`, ""},
			{"missing content", gin.MIMEJSON, `{}`, ""},
		} {
			t.Run(method+"/"+tc.name, func(t *testing.T) {
				service := &fileRecorder{}
				router := gin.New()
				router.Use(func(c *gin.Context) {
					c.Set("hosting", service)
					c.Set("repo", &hosting.Repository{})
				})
				h := api.NewHandler(nil, router)
				router.POST("/files/*path", h.CreateFile)
				router.PUT("/files/*path", h.UpdateFile)

				req := httptest.NewRequest(method, "/files/a.txt", strings.NewReader(tc.body))
				req.Header.Set("Content-Type", tc.contentType)
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				if tc.want == "" {
					require.Equal(t, http.StatusBadRequest, w.Code)
					require.Nil(t, service.file)
					return
				}
				if method == http.MethodPost {
					require.Equal(t, http.StatusCreated, w.Code)
				} else {
					require.Equal(t, http.StatusOK, w.Code)
				}
				require.NotNil(t, service.file)
				require.Equal(t, &tc.want, service.file.Encoding)
			})
		}
	}
}
