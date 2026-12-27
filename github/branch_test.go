package github

import (
	"context"
	"net/http"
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
