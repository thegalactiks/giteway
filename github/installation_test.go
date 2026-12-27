package github

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/thegalactiks/giteway/internal/config"
)

func TestInstallationOwnerCase(t *testing.T) {
	service := &GithubService{cfg: &config.GithubConfig{
		Installations: map[string]config.GithubInstallation{"myorg": {ID: 7}},
	}}

	for _, owner := range []string{"myorg", "MyOrg"} {
		installation, ok := service.installation(owner)
		assert.True(t, ok, owner)
		assert.Equal(t, int64(7), installation.ID)
		assert.True(t, service.IsKnownInstallation(owner))
	}

	assert.False(t, service.IsKnownInstallation("other"))
}
