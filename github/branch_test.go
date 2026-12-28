package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/hosting"
)

func TestDeleteBranch(t *testing.T) {
	for _, name := range []string{"main", "feat/x", "heads/main"} {
		t.Run(name, func(t *testing.T) {
			var method, path string
			service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
				method, path = r.Method, r.URL.Path
				w.WriteHeader(http.StatusNoContent)
			})

			err := service.DeleteBranch(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, &hosting.Branch{Name: name})

			require.NoError(t, err)
			assert.Equal(t, http.MethodDelete, method)
			assert.Equal(t, "/repos/o/r/git/refs/heads/"+name, path)
		})
	}
}

func TestCreateBranchReturnsName(t *testing.T) {
	for _, name := range []string{"main", "feat/x", "heads/main"} {
		t.Run(name, func(t *testing.T) {
			sha := "abc123"
			service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/repos/o/r/git/refs", r.URL.Path)
				var request map[string]string
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				assert.Equal(t, "refs/heads/"+name, request["ref"])
				assert.Equal(t, sha, request["sha"])
				w.WriteHeader(http.StatusCreated)
				_, _ = fmt.Fprintf(w, `{"ref":"refs/heads/%s","object":{"sha":"%s"}}`, name, sha)
			})
			got, err := service.CreateBranch(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, &hosting.CreateBranchOpts{Branch: &name, SHA: &sha})
			require.NoError(t, err)
			assert.Equal(t, name, got.Name)
			assert.Equal(t, sha, got.Commit.SHA)
		})
	}
}

func TestCreateBranchFromRef(t *testing.T) {
	for _, source := range []string{"refs/heads/dev", "refs/tags/v1", "heads/feat/x"} {
		t.Run(source, func(t *testing.T) {
			var requests []string
			service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
				requests = append(requests, r.Method+" "+r.URL.Path)
				if r.Method == http.MethodGet {
					_, _ = fmt.Fprint(w, `{"object":{"sha":"abc123"}}`)
					return
				}
				var request map[string]string
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				assert.Equal(t, "abc123", request["sha"])
				w.WriteHeader(http.StatusCreated)
				_, _ = fmt.Fprint(w, `{"ref":"refs/heads/new","object":{"sha":"abc123"}}`)
			})
			name := "new"
			got, err := service.CreateBranch(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, &hosting.CreateBranchOpts{Branch: &name, Ref: &source})
			require.NoError(t, err)
			assert.Equal(t, name, got.Name)
			assert.Equal(t, "abc123", got.Commit.SHA)
			assert.Equal(t, []string{"GET /repos/o/r/git/ref/" + strings.TrimPrefix(source, "refs/"), "POST /repos/o/r/git/refs"}, requests)
		})
	}
}
