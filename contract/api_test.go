//go:build contract

// Package contract verifies that the API honors the contract its consumers rely on.
package contract

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/pact-foundation/pact-go/v2/matchers"
	"github.com/pact-foundation/pact-go/v2/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/thegalactiks/giteway/api"
	"github.com/thegalactiks/giteway/github"
	"github.com/thegalactiks/giteway/internal/config"
)

const (
	consumerName = "giteway-client"
	providerName = "giteway"
)

// sha matches a commit or blob SHA, as Like also accepts an empty string.
func sha(example string) matchers.Matcher {
	return matchers.Regex(example, "^[0-9a-f]{7,64}$")
}

// date matches a timestamp, but not the zero time.
func date(example string) matchers.Matcher {
	return matchers.Regex(example, "^[12][0-9]{3}-[0-9]{2}-[0-9]{2}T[0-9:]{8}(Z|[+-][0-9:]{5})$")
}

type interaction struct {
	description string
	path        string
	query       url.Values
	status      int
	contentType string
	body        any
}

var interactions = []interaction{
	{
		description: "a request for a repository",
		path:        "/repos/github.com/octocat/hello-world",
		status:      http.StatusOK,
		body: matchers.Map{
			"owner":          matchers.Like("octocat"),
			"name":           matchers.Like("hello-world"),
			"default_branch": matchers.Like("main"),
			"clone_url":      matchers.Like("https://github.com/octocat/hello-world.git"),
			"git_url":        matchers.Like("git://github.com/octocat/hello-world.git"),
			"created_at":     date("2026-01-01T00:00:00Z"),
			"updated_at":     date("2026-01-01T00:00:00Z"),
		},
	},
	{
		description: "a request for the branches",
		path:        "/repos/github.com/octocat/hello-world/branches",
		status:      http.StatusOK,
		body: matchers.EachLike(matchers.Map{
			"name":   matchers.Like("main"),
			"commit": matchers.StructMatcher{"sha": sha("7fd1a60")},
		}, 1),
	},
	{
		description: "a request for the commits of a ref",
		path:        "/repos/github.com/octocat/hello-world/commits",
		query:       url.Values{"ref": {"main"}},
		status:      http.StatusOK,
		body: matchers.EachLike(matchers.Map{
			"sha":     sha("7fd1a60"),
			"message": matchers.Like("initial commit"),
			"date":    date("2026-01-01T00:00:00Z"),
		}, 1),
	},
	{
		description: "a request for a file",
		path:        "/repos/github.com/octocat/hello-world/files/README.md",
		status:      http.StatusOK,
		body: matchers.Map{
			"id":       sha("980a0d5"),
			"type":     matchers.Like("file"),
			"name":     matchers.Like("README.md"),
			"path":     matchers.Like("README.md"),
			"size":     matchers.Like(13),
			"encoding": matchers.Like("base64"),
			"content":  matchers.Like("SGVsbG8gV29ybGQhCg=="),
		},
	},
	{
		description: "a request for an unknown git provider",
		path:        "/repos/example.com/octocat/hello-world",
		status:      http.StatusBadRequest,
		contentType: "application/problem+json",
		body:        matchers.Map{"error": matchers.Like("unknown git provider")},
	},
}

// writePact records the expectations of the consumer in a pact file.
func writePact(t *testing.T, dir string) string {
	t.Helper()

	for _, i := range interactions {
		pact, err := consumer.NewV4Pact(consumer.MockHTTPProviderConfig{
			Consumer: consumerName,
			Provider: providerName,
			PactDir:  dir,
		})
		require.NoError(t, err)

		err = pact.AddInteraction().
			UponReceiving(i.description).
			WithRequest(http.MethodGet, i.path, func(b *consumer.V4RequestBuilder) {
				for key, values := range i.query {
					b.Query(key, matchers.String(values[0]))
				}
			}).
			WillRespondWith(i.status, func(b *consumer.V4ResponseBuilder) {
				b.JSONBody(i.body)
				if i.contentType != "" {
					b.Header("Content-Type", matchers.String(i.contentType))
				}
			}).
			ExecuteTest(t, func(server consumer.MockServerConfig) error {
				res, err := http.Get(fmt.Sprintf("http://%s:%d%s?%s", server.Host, server.Port, i.path, i.query.Encode()))
				if err != nil {
					return err
				}
				defer res.Body.Close()
				assert.Equal(t, i.status, res.StatusCode)

				return nil
			})
		require.NoError(t, err)
	}

	return filepath.Join(dir, consumerName+"-"+providerName+".json")
}

var githubResponses = map[string]string{
	"/repos/octocat/hello-world": `{"name":"hello-world","default_branch":"main",
		"clone_url":"https://github.com/octocat/hello-world.git","git_url":"git://github.com/octocat/hello-world.git",
		"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`,
	"/repos/octocat/hello-world/branches": `[{"name":"main","commit":{"sha":"7fd1a60"}}]`,
	"/repos/octocat/hello-world/commits": `[{"sha":"7fd1a60","commit":{"message":"initial commit",
		"committer":{"date":"2026-01-01T00:00:00Z"}}}]`,
	"/repos/octocat/hello-world/contents/README.md": `{"type":"file","sha":"980a0d5","name":"README.md",
		"path":"README.md","size":13,"encoding":"base64","content":"SGVsbG8gV29ybGQhCg=="}`,
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// fakeGithub redirects the calls made to the GitHub API to canned responses.
func fakeGithub(t *testing.T) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// the client doubles the slash before file paths, which GitHub accepts
		body, ok := githubResponses[path.Clean(r.URL.Path)]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.Copy(w, strings.NewReader(body))
	}))
	t.Cleanup(server.Close)

	target, err := url.Parse(server.URL)
	require.NoError(t, err)

	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = roundTripper(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "api.github.com" {
			r = r.Clone(r.Context())
			r.URL.Scheme, r.URL.Host = target.Scheme, target.Host
		}

		return transport.RoundTrip(r)
	})
}

func startGiteway(t *testing.T) string {
	t.Helper()

	fakeGithub(t)
	githubService, err := github.NewGithubService(&config.Config{})
	require.NoError(t, err)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	api.Routes(router, api.NewHandler(&config.Config{}, router), githubService)

	server := httptest.NewServer(router)
	t.Cleanup(server.Close)

	return server.URL
}

func TestContract(t *testing.T) {
	pactFile := writePact(t, t.TempDir())

	err := provider.NewVerifier().VerifyProvider(t, provider.VerifyRequest{
		Provider:        providerName,
		ProviderBaseURL: startGiteway(t),
		PactFiles:       []string{filepath.ToSlash(pactFile)},
	})

	assert.NoError(t, err)
}
