package gitlab

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go/v2"

	"github.com/thegalactiks/giteway/hosting"
)

func TestGetFilesSubfolder(t *testing.T) {
	service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/tree") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		assert.Equal(t, "src/pkg", r.URL.Query().Get("path"))
		_, _ = w.Write([]byte(`[]`))
	})

	_, _, err := service.GetFiles(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, "/src/pkg", &hosting.GetFileOpts{})

	require.NoError(t, err)
}

func TestGetFilesContent(t *testing.T) {
	service := newTestService(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"file_name":"a.txt","blob_id":"abc","encoding":"base64","content":"eA=="}`))
	})

	file, _, err := service.GetFiles(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, "a.txt", &hosting.GetFileOpts{})

	require.NoError(t, err)
	assert.Equal(t, "file", file.Type)
	assert.Equal(t, "eA==", *file.Content)
}

func TestGetFilesUnreachable(t *testing.T) {
	client, err := gitlab.NewClient("token", gitlab.WithBaseURL("http://127.0.0.1:0"), gitlab.WithoutRetries())
	require.NoError(t, err)
	service := &GitlabService{client: client}

	_, _, err = service.GetFiles(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, "a.txt", &hosting.GetFileOpts{})

	assert.Error(t, err)
}

func TestGetFilesListingTypes(t *testing.T) {
	service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/tree") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`[{"name":"a.txt","type":"blob"},{"name":"src","type":"tree"},{"name":"lib","type":"commit"}]`))
	})

	_, files, err := service.GetFiles(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, "/", &hosting.GetFileOpts{})

	require.NoError(t, err)
	types := map[string]string{}
	for _, file := range files {
		types[file.Name] = file.Type
	}
	assert.Equal(t, map[string]string{"a.txt": "file", "src": "dir", "lib": "submodule"}, types)
}
