package github

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-github/v94/github"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T, handler http.HandlerFunc) *GithubService {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	url := server.URL + "/"
	client, err := github.NewClient(github.WithURLs(&url, &url))
	require.NoError(t, err)

	return &GithubService{client: client}
}
