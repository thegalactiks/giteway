package gitlab

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/hosting"
)

func TestFileWritesReturnCreatedCommit(t *testing.T) {
	repo := &hosting.Repository{Owner: "o", Name: "r"}
	branch, message, content := "dev", "msg", "x"
	file := &hosting.File{Path: "/a.txt", Content: &content}

	for action, write := range map[string]func(*GitlabService) (*hosting.Commit, error){
		"create": func(s *GitlabService) (*hosting.Commit, error) {
			_, commit, err := s.CreateFile(context.Background(), repo, file, &hosting.CreateFileOpts{Branch: &branch, Commit: hosting.Commit{Message: &message}})
			return commit, err
		},
		"update": func(s *GitlabService) (*hosting.Commit, error) {
			_, commit, err := s.UpdateFile(context.Background(), repo, file, &hosting.UpdateFileOpts{Branch: &branch, Commit: hosting.Commit{Message: &message}})
			return commit, err
		},
		"delete": func(s *GitlabService) (*hosting.Commit, error) {
			return s.DeleteFile(context.Background(), repo, file.Path, &hosting.DeleteFileOpts{Branch: &branch, Commit: hosting.Commit{Message: &message}})
		},
	} {
		t.Run(action, func(t *testing.T) {
			service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Contains(t, r.URL.Path, "/repository/commits")

				var body struct {
					Branch  string `json:"branch"`
					Actions []struct {
						Action   string `json:"action"`
						FilePath string `json:"file_path"`
					} `json:"actions"`
				}
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.Equal(t, branch, body.Branch)
				if assert.Len(t, body.Actions, 1) {
					assert.Equal(t, action, body.Actions[0].Action)
					assert.Equal(t, "a.txt", body.Actions[0].FilePath)
				}

				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"new-sha","authored_date":"2026-01-01T00:00:00Z","committed_date":"2026-01-01T00:00:00Z"}`))
			})

			commit, err := write(service)

			require.NoError(t, err)
			assert.Equal(t, "new-sha", commit.SHA)
		})
	}
}
