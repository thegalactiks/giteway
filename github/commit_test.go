package github

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/hosting"
)

func TestGetCommits(t *testing.T) {
	ref := "dev"

	for name, tc := range map[string]struct {
		ref  *string
		want string
	}{
		"default branch": {ref: nil, want: ""},
		"ref":            {ref: &ref, want: "dev"},
	} {
		t.Run(name, func(t *testing.T) {
			service := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.want, r.URL.Query().Get("sha"))
				_, _ = w.Write([]byte(`[{"sha":"abc","commit":{"message":"init"}}]`))
			})

			commits, err := service.GetCommits(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, &hosting.GetCommitsOpts{Ref: tc.ref})

			require.NoError(t, err)
			require.Len(t, commits, 1)
			assert.Equal(t, "abc", commits[0].SHA)
			assert.Nil(t, commits[0].Committer)
			assert.Nil(t, commits[0].Date)
		})
	}
}

func TestGetCommit(t *testing.T) {
	service := newTestService(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"sha":"abc","commit":{"committer":{"name":"n"}}}`))
	})

	commit, err := service.GetCommit(context.Background(), &hosting.Repository{Owner: "o", Name: "r"}, &hosting.GetCommitsOpts{})

	require.NoError(t, err)
	assert.Equal(t, "abc", commit.SHA)
	assert.Nil(t, commit.Date)
}
