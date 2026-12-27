package github

import (
	"context"

	"github.com/google/go-github/v94/github"
	"github.com/thegalactiks/giteway/hosting"
)

func mapCommitAuthor(a *github.CommitAuthor) *hosting.CommitAuthor {
	if a == nil {
		return nil
	}

	return &hosting.CommitAuthor{
		Date:  a.GetDate().Time,
		Name:  a.GetName(),
		Email: a.GetEmail(),
	}
}

func mapCommit(c *github.Commit) *hosting.Commit {
	commit := hosting.Commit{
		SHA: c.GetSHA(),
		Tree: &hosting.CommitTree{
			SHA: c.GetTree().GetSHA(),
		},
		Author:    mapCommitAuthor(c.GetAuthor()),
		Committer: mapCommitAuthor(c.GetCommitter()),
		Message:   c.Message,
	}
	if date := c.GetCommitter().GetDate(); !date.IsZero() {
		commit.Date = &date.Time
	}

	return &commit
}

// mapRepositoryCommit maps a listed commit, whose SHA is not on the nested git commit.
func mapRepositoryCommit(c *github.RepositoryCommit) *hosting.Commit {
	commit := mapCommit(c.GetCommit())
	commit.SHA = c.GetSHA()

	return commit
}

func (h *GithubService) GetCommits(ctx context.Context, repo *hosting.Repository, opts *hosting.GetCommitsOpts) ([]hosting.Commit, error) {
	listOpts := &github.CommitsListOptions{}
	if opts.Ref != nil {
		listOpts.SHA = *opts.Ref
	}

	githubCommits, _, err := h.client.Repositories.ListCommits(ctx, repo.Owner, repo.Name, listOpts)
	if err != nil {
		return nil, err
	}

	var commits []hosting.Commit
	for _, c := range githubCommits {
		hostingCommit := mapRepositoryCommit(c)
		commits = append(commits, *hostingCommit)
	}

	return commits, nil
}

func (h *GithubService) GetCommit(ctx context.Context, repo *hosting.Repository, opts *hosting.GetCommitsOpts) (*hosting.Commit, error) {
	ref := "HEAD"
	if opts.Ref != nil {
		ref = *opts.Ref
	}

	githubCommit, _, err := h.client.Repositories.GetCommit(ctx, repo.Owner, repo.Name, ref, &github.ListOptions{})
	if err != nil {
		return nil, err
	}

	return mapRepositoryCommit(githubCommit), nil
}
