package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDocumentedEnvironmentVariables(t *testing.T) {
	for name, value := range map[string]string{
		"GITEWAY_SERVE_BASE_URL":               "https://giteway.example",
		"GITEWAY_SERVE_PORT":                   "4000",
		"GITEWAY_SERVE_CORS_ENABLED":           "true",
		"GITEWAY_SERVE_CORS_ALLOWED_ORIGINS":   "https://a.example, https://b.example",
		"GITEWAY_SERVE_CORS_ALLOWED_METHODS":   "GET,PUT",
		"GITEWAY_SERVE_CORS_ALLOW_HEADERS":     "Authorization",
		"GITEWAY_SERVE_CORS_EXPOSE_HEADERS":    "Content-Type",
		"GITEWAY_SERVE_CORS_ALLOW_CREDENTIALS": "false",
		"GITEWAY_SERVE_TIMEOUT":                "1000",
		"GITEWAY_LOGGING_LEVEL":                "1",
		"GITEWAY_LOGGING_ENCODING":             "json",
		"GITEWAY_LOGGING_DEVELOPMENT":          "false",
		"GITEWAY_GITHUB_PRIVATE_KEY_PATH":      "/key.pem",
		"GITEWAY_GITHUB_APP_ID":                "42",
		"GITEWAY_GITHUB_INSTALLATIONS_ACME_ID": "7",
	} {
		t.Setenv(name, value)
	}

	cfg, err := New("")
	require.NoError(t, err)

	cors := cfg.ServeConfig.Cors
	assert.Equal(t, "https://giteway.example", cfg.ServeConfig.BaseUrl)
	assert.Equal(t, 4000, cfg.ServeConfig.Port)
	assert.True(t, cors.Enabled)
	assert.Equal(t, []string{"https://a.example", "https://b.example"}, cors.AllowOrigins)
	assert.Equal(t, []string{"GET", "PUT"}, cors.AllowedMethods)
	assert.Equal(t, []string{"Authorization"}, cors.AllowHeaders)
	assert.Equal(t, []string{"Content-Type"}, cors.ExposeHeaders)
	assert.False(t, cors.AllowCredentials)
	assert.Equal(t, int64(1000), cfg.ServeConfig.Timeout)
	assert.Equal(t, int8(1), cfg.LoggingConfig.Level)
	assert.Equal(t, "json", cfg.LoggingConfig.Encoding)
	assert.False(t, cfg.LoggingConfig.Development)
	assert.Equal(t, "/key.pem", cfg.GithubConfig.PrivateKeyPath)
	assert.Equal(t, int64(42), cfg.GithubConfig.AppID)
	assert.Equal(t, map[string]GithubInstallation{"acme": {ID: 7}}, cfg.GithubConfig.Installations)
}

func TestTimeoutRejectsDuration(t *testing.T) {
	t.Setenv("GITEWAY_SERVE_TIMEOUT", "5s")

	_, err := New("")

	assert.Error(t, err)
}

func TestTimeoutMustBePositive(t *testing.T) {
	for _, value := range []string{"0", "-5", ""} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("GITEWAY_SERVE_TIMEOUT", value)

			_, err := New("")

			assert.ErrorContains(t, err, "serve.timeout")
		})
	}
}

func TestInstallationOwners(t *testing.T) {
	for name, owner := range map[string]string{
		"GITEWAY_GITHUB_INSTALLATIONS_MY_ORG_ID": "my_org",
		"GITEWAY_GITHUB_INSTALLATIONS_MY-ORG_ID": "my-org",
		"GITEWAY_GITHUB_INSTALLATIONS_MyOrg_ID":  "myorg",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, "7")

			cfg, err := New("")

			require.NoError(t, err)
			assert.Equal(t, map[string]GithubInstallation{owner: {ID: 7}}, cfg.GithubConfig.Installations)
		})
	}
}
