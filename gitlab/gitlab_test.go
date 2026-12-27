package gitlab

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go/v2"
)

func TestNewGitlabServiceAuthorization(t *testing.T) {
	token := "secret"

	for name, tc := range map[string]struct {
		token *string
		want  string
	}{
		"anonymous": {token: nil, want: ""},
		"token":     {token: &token, want: "secret"},
	} {
		t.Run(name, func(t *testing.T) {
			var got string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("Private-Token")
				_, _ = w.Write([]byte(`[]`))
			}))
			defer server.Close()

			service, err := NewGitlabService(tc.token)
			require.NoError(t, err)
			require.NoError(t, gitlab.WithBaseURL(server.URL)(service.client))

			_, _, err = service.client.Projects.ListProjects(nil)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
