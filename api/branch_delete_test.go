package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/api"
	"github.com/thegalactiks/giteway/hosting"
)

type branchRecorder struct {
	hosting.GitHostingService
	deleted string
}

func (s *branchRecorder) DeleteBranch(_ context.Context, _ *hosting.Repository, branch *hosting.Branch) error {
	s.deleted = branch.Name
	return nil
}

// deleteBranchPath returns the pattern registered by api.Routes.
func deleteBranchPath(t *testing.T) string {
	t.Helper()

	router := gin.New()
	api.Routes(router, api.NewHandler(nil, router), nil)
	for _, route := range router.Routes() {
		if route.Method == http.MethodDelete && strings.Contains(route.Path, "/branches/") {
			return route.Path
		}
	}
	require.Fail(t, "no route to delete a branch")

	return ""
}

func TestDeleteBranchWithSlash(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := &branchRecorder{}
	h := api.NewHandler(nil, nil)
	router := gin.New()
	router.DELETE(deleteBranchPath(t), func(c *gin.Context) {
		c.Set("hosting", service)
		c.Set("repo", &hosting.Repository{})
	}, h.DeleteBranch)

	for name, want := range map[string]string{"main": "main", "feat/x": "feat/x", "feat%2Fx": "feat/x"} {
		t.Run(name, func(t *testing.T) {
			service.deleted = ""
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/repos/github.com/o/r/branches/"+name, nil))

			assert.Equal(t, http.StatusNoContent, w.Code)
			assert.Equal(t, want, service.deleted)
		})
	}
}

func TestDeleteBranchWithoutName(t *testing.T) {
	gin.SetMode(gin.TestMode)

	service := &branchRecorder{deleted: "untouched"}
	h := api.NewHandler(nil, nil)
	router := gin.New()
	router.DELETE(deleteBranchPath(t), func(c *gin.Context) {
		c.Set("hosting", service)
		c.Set("repo", &hosting.Repository{})
	}, h.DeleteBranch)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/repos/github.com/o/r/branches/", nil))

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "untouched", service.deleted)
}
