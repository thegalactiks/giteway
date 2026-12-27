package github

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v94/github"
	"github.com/thegalactiks/giteway/hosting"
	"github.com/thegalactiks/giteway/internal/config"
	internalhttp "github.com/thegalactiks/giteway/internal/http"
)

type GithubService struct {
	cfg    *config.GithubConfig
	client *github.Client
	user   *github.User
}

var _ hosting.GitHostingService = (*GithubService)(nil)

func NewGithubService(cfg *config.Config) (*GithubService, error) {
	client, err := github.NewClient(github.WithTransport(internalhttp.NewHttpClient(nil).Transport))
	if err != nil {
		return nil, err
	}

	return &GithubService{
		cfg:    &cfg.GithubConfig,
		client: client,
	}, nil
}

// installation returns the installation of an owner. GitHub logins are case-insensitive.
func (s *GithubService) installation(owner string) (config.GithubInstallation, bool) {
	if installation, ok := s.cfg.Installations[owner]; ok {
		return installation, true
	}
	for name, installation := range s.cfg.Installations {
		if strings.EqualFold(name, owner) {
			return installation, true
		}
	}

	return config.GithubInstallation{}, false
}

func (s *GithubService) IsKnownInstallation(owner string) bool {
	_, ok := s.installation(owner)
	return ok
}

func (s *GithubService) WithInstallationOwner(owner string) (*GithubService, error) {
	installation, ok := s.installation(owner)
	if !ok {
		return nil, fmt.Errorf("unknown installation owner: %s", owner)
	}

	return s.WithInstallation(installation.ID)
}

func (s *GithubService) WithInstallation(installationID int64) (*GithubService, error) {
	// load private key file from path
	privateKey, err := os.ReadFile(s.cfg.PrivateKeyPath)
	if err != nil {
		return nil, err
	}

	var httpTransport http.RoundTripper
	itr, err := ghinstallation.New(http.DefaultTransport, s.cfg.AppID, installationID, privateKey)
	if err != nil {
		return nil, err
	}
	httpTransport = itr

	client, err := github.NewClient(github.WithTransport(internalhttp.NewHttpClient(&httpTransport).Transport))
	if err != nil {
		return nil, err
	}

	return &GithubService{client: client}, nil
}

func (s *GithubService) WithAuthToken(ctx context.Context, token string) (*GithubService, error) {
	client, err := s.client.Clone(github.WithAuthToken(token))
	if err != nil {
		return nil, err
	}

	user, _, err := client.Users.Get(ctx, "")
	if err != nil {
		return nil, err
	}

	return &GithubService{
		client: client,
		user:   user,
	}, nil
}
