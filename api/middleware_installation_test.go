package api_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thegalactiks/giteway/api"
	"github.com/thegalactiks/giteway/github"
	"github.com/thegalactiks/giteway/internal/config"
)

func TestInstallationIsReadOnlyWithoutToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	keyPath := filepath.Join(t.TempDir(), "key.pem")
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	require.NoError(t, os.WriteFile(keyPath, keyPEM, 0o600))

	service, err := github.NewGithubService(&config.Config{GithubConfig: config.GithubConfig{
		PrivateKeyPath: keyPath,
		AppID:          1,
		Installations:  map[string]config.GithubInstallation{"acme": {ID: 7}},
	}})
	require.NoError(t, err)

	reached := false
	router := gin.New()
	router.Any("/repos/:hosting/:owner", api.HostingMiddleware(service), func(c *gin.Context) {
		reached = true
		c.Status(http.StatusOK)
	})

	for method, want := range map[string]int{
		http.MethodGet:    http.StatusOK,
		http.MethodPost:   http.StatusUnauthorized,
		http.MethodPut:    http.StatusUnauthorized,
		http.MethodPatch:  http.StatusUnauthorized,
		http.MethodDelete: http.StatusUnauthorized,
	} {
		for _, owner := range []string{"acme", "Acme"} {
			t.Run(method+" "+owner, func(t *testing.T) {
				reached = false
				w := httptest.NewRecorder()
				router.ServeHTTP(w, httptest.NewRequest(method, "/repos/github.com/"+owner, nil))

				assert.Equal(t, want, w.Code)
				assert.Equal(t, want == http.StatusOK, reached)
			})
		}
	}
}
