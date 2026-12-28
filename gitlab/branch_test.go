package gitlab

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/hosting"
	gitlab "gitlab.com/gitlab-org/api/client-go/v2"
)

func TestCreateBranchWithSource(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		useSHA       bool
	}{
		{"branch ref", "feat/x", false},
		{"tag ref", "v1", false},
		{"commit SHA", "abc123", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const name = "new/branch"
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/api/v4/projects/o/r/repository/branches", r.URL.Path)
				var req map[string]string
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&req))
				assert.Equal(t, name, req["branch"])
				assert.Equal(t, tc.source, req["ref"])
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"name":"new/branch","commit":{"id":"abc123","authored_date":"2026-01-01T00:00:00Z","committed_date":"2026-01-01T00:00:00Z"}}`))
			}))
			t.Cleanup(server.Close)
			service, err := NewGitlabService(nil)
			require.NoError(t, err)
			require.NoError(t, gitlab.WithBaseURL(server.URL)(service.client))

			branch := name
			opts := &hosting.CreateBranchOpts{Branch: &branch}
			if tc.useSHA {
				opts.SHA = &tc.source
			} else {
				opts.Ref = &tc.source
			}
			got, err := service.CreateBranch(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, opts)
			require.NoError(t, err)
			assert.Equal(t, 1, calls)
			assert.Equal(t, name, got.Name)
			assert.Equal(t, "abc123", got.Commit.SHA)
		})
	}
}
