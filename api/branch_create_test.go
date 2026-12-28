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

type branchCreator struct {
	hosting.GitHostingService
	opts *hosting.CreateBranchOpts
}

func (s *branchCreator) CreateBranch(_ context.Context, _ *hosting.Repository, opts *hosting.CreateBranchOpts) (*hosting.Branch, error) {
	s.opts = opts
	return &hosting.Branch{Name: *opts.Branch}, nil
}

func TestCreateBranchSource(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		ref, sha   string
		status     int
	}{
		{"default", `{"name":"feat/x"}`, "", "", http.StatusCreated},
		{"ref", `{"name":"feat/x","ref":"heads/dev"}`, "heads/dev", "", http.StatusCreated},
		{"sha", `{"name":"feat/x","sha":"abc123"}`, "", "abc123", http.StatusCreated},
		{"both", `{"name":"feat/x","ref":"heads/dev","sha":"abc123"}`, "", "", http.StatusBadRequest},
		{"empty ref", `{"name":"feat/x","ref":""}`, "", "", http.StatusBadRequest},
		{"empty sha", `{"name":"feat/x","sha":""}`, "", "", http.StatusBadRequest},
		{"missing name", `{"sha":"abc123"}`, "", "", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			service := &branchCreator{}
			router := gin.New()
			router.Use(func(c *gin.Context) {
				c.Set("hosting", service)
				c.Set("repo", &hosting.Repository{})
			})
			router.POST("/branches", api.NewHandler(nil, nil).CreateBranch)
			req := httptest.NewRequest(http.MethodPost, "/branches", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", gin.MIMEJSON)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.status, w.Code)
			if tc.status != http.StatusCreated {
				assert.Nil(t, service.opts)
				return
			}
			if assert.NotNil(t, service.opts) {
				assert.Equal(t, "feat/x", *service.opts.Branch)
				if tc.ref == "" {
					assert.Nil(t, service.opts.Ref)
				} else if assert.NotNil(t, service.opts.Ref) {
					assert.Equal(t, tc.ref, *service.opts.Ref)
				}
				if tc.sha == "" {
					assert.Nil(t, service.opts.SHA)
				} else if assert.NotNil(t, service.opts.SHA) {
					assert.Equal(t, tc.sha, *service.opts.SHA)
				}
			}
			assert.JSONEq(t, `{"name":"feat/x"}`, w.Body.String())
		})
	}
}
