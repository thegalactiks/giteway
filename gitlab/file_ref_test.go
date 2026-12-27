package gitlab

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/hosting"
)

func TestReadFileRef(t *testing.T) {
	dev := "dev"

	for name, tc := range map[string]struct {
		ref  *string
		want string
	}{
		"default branch": {ref: nil, want: "HEAD"},
		"ref":            {ref: &dev, want: "dev"},
	} {
		t.Run(name, func(t *testing.T) {
			service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.want, r.URL.Query().Get("ref"))
				if strings.Contains(r.URL.Path, "/tree") {
					_, _ = w.Write([]byte(`[]`))
					return
				}
				w.WriteHeader(http.StatusNotFound)
			})
			repo := &hosting.Repository{Owner: "o", Name: "r"}
			opts := &hosting.GetFileOpts{Ref: tc.ref}

			_, _, err := service.GetFiles(context.Background(), repo, "dir", opts)
			require.NoError(t, err)

			_, err = service.GetRawFile(context.Background(), repo, "a.txt", opts)
			require.Error(t, err)
		})
	}
}

func TestWriteBranch(t *testing.T) {
	service := newTestService(t, func(w http.ResponseWriter, _ *http.Request) {
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"default_branch": "trunk"}))
	})
	repo := &hosting.Repository{Owner: "o", Name: "r"}
	dev := "dev"

	branch, err := service.writeBranch(context.Background(), repo, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "trunk", *branch)

	branch, err = service.writeBranch(context.Background(), repo, &dev, nil)
	require.NoError(t, err)
	assert.Equal(t, "dev", *branch)
}
