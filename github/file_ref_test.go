package github

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/hosting"
)

func TestReadFileRef(t *testing.T) {
	service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "dev", r.URL.Query().Get("ref"))
		_, _ = w.Write([]byte(`{"type":"file","encoding":"base64","content":"eA=="}`))
	})
	ref := "dev"
	repo := &hosting.Repository{Owner: "o", Name: "r"}

	_, _, err := service.GetFiles(context.Background(), repo, "a.txt", &hosting.GetFileOpts{Ref: &ref})
	require.NoError(t, err)

	raw, err := service.GetRawFile(context.Background(), repo, "a.txt", &hosting.GetFileOpts{Ref: &ref})
	require.NoError(t, err)
	assert.Equal(t, "x", string(raw))
}

func TestCreateFileOnDefaultBranch(t *testing.T) {
	service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.NotContains(t, body, "branch")
		_, _ = w.Write([]byte(`{"content":{},"commit":{"sha":"abc","committer":{"date":"2026-01-01T00:00:00Z"}}}`))
	})
	content, empty := "x", ""

	_, _, err := service.CreateFile(context.Background(), &hosting.Repository{Owner: "o", Name: "r"},
		&hosting.File{Path: "a.txt", Content: &content},
		&hosting.CreateFileOpts{Branch: &empty})

	require.NoError(t, err)
}
