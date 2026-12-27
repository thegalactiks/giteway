package github

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/hosting"
)

func TestUpdateFileBase64OnBranch(t *testing.T) {
	encoded := base64.StdEncoding.EncodeToString([]byte("hello"))
	service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			assert.Equal(t, "dev", r.URL.Query().Get("ref"))
			_, _ = w.Write([]byte(`{"type":"file","sha":"dev-sha"}`))
			return
		}

		var body map[string]any
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, encoded, body["content"])
		assert.Equal(t, "dev-sha", body["sha"])
		_, _ = w.Write([]byte(`{"content":{},"commit":{"sha":"abc","committer":{"date":"2026-01-01T00:00:00Z"}}}`))
	})

	file := &hosting.File{Path: "a.txt", Content: &encoded}
	_, err := file.SetEncoding("base64")
	require.NoError(t, err)
	branch := "dev"

	_, commit, err := service.UpdateFile(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, file, &hosting.UpdateFileOpts{Branch: &branch})

	require.NoError(t, err)
	assert.Equal(t, "abc", commit.SHA)
}

func TestCreateFileInvalidBase64(t *testing.T) {
	service := newTestService(t, func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL)
	})

	content := "not base64!"
	file := &hosting.File{Path: "a.txt", Content: &content}
	_, err := file.SetEncoding("base64")
	require.NoError(t, err)

	_, _, err = service.CreateFile(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, file, &hosting.CreateFileOpts{})

	assert.ErrorIs(t, err, hosting.ErrInvalidBase64)
}

func TestDeleteDirectory(t *testing.T) {
	service := newTestService(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"type":"file","name":"a.txt"}]`))
	})

	_, err := service.DeleteFile(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, "dir", &hosting.DeleteFileOpts{})

	assert.ErrorIs(t, err, hosting.ErrPathIsDirectory)
}
