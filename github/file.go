package github

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/google/go-github/v94/github"
	"github.com/thegalactiks/giteway/hosting"
)

func mapFile(c *github.RepositoryContent) *hosting.File {
	var size *int64
	if c.GetType() != "dir" && c.Size != nil {
		s := int64(*c.Size)
		size = &s
	}

	var encoding hosting.Encoding
	switch c.GetEncoding() {
	case "base64":
		encoding = hosting.Base64Encoding
	case "none":
		encoding = hosting.NoneEncoding
	}

	file := hosting.File{
		ID:       c.GetSHA(),
		Type:     c.GetType(),
		Encoding: &encoding,
		Content:  c.Content,
		Size:     size,
		Name:     c.GetName(),
		Path:     c.GetPath(),
	}

	return &file
}

func formatPath(path string) string {
	return strings.TrimLeft(path, "/")
}

func contentGetOptions(opts *hosting.GetFileOpts) *github.RepositoryContentGetOptions {
	getOpts := &github.RepositoryContentGetOptions{}
	if opts.Ref != nil {
		getOpts.Ref = *opts.Ref
	}

	return getOpts
}

func (h *GithubService) GetFiles(ctx context.Context, repo *hosting.Repository, path string, opts *hosting.GetFileOpts) (*hosting.File, []hosting.File, error) {
	fileContent, dirContent, _, err := h.client.Repositories.GetContents(ctx, repo.Owner, repo.Name, path, contentGetOptions(opts))
	if err != nil {
		return nil, nil, err
	}

	if fileContent != nil {
		return mapFile(fileContent), nil, err
	}

	var files []hosting.File
	for _, f := range dirContent {
		hostingFile := mapFile(f)
		files = append(files, *hostingFile)
	}

	return nil, files, nil
}

func (h *GithubService) GetRawFile(ctx context.Context, repo *hosting.Repository, path string, opts *hosting.GetFileOpts) ([]byte, error) {
	fileContent, _, _, err := h.client.Repositories.GetContents(ctx, repo.Owner, repo.Name, path, contentGetOptions(opts))
	if err != nil {
		return nil, err
	}

	if fileContent == nil {
		return nil, errors.New("the path should be a valid file path")
	}

	c, err := fileContent.GetContent()
	if err != nil {
		return nil, err
	}

	return []byte(c), nil
}

// decodeContent returns the file bytes, which the GitHub client encodes itself.
func decodeContent(file *hosting.File) ([]byte, error) {
	if file.Encoding == nil || *file.Encoding != hosting.Base64Encoding {
		return []byte(*file.Content), nil
	}

	content, err := base64.StdEncoding.DecodeString(*file.Content)
	if err != nil {
		return nil, hosting.ErrInvalidBase64
	}

	return content, nil
}

func (h *GithubService) CreateFile(ctx context.Context, repo *hosting.Repository, file *hosting.File, opts *hosting.CreateFileOpts) (*hosting.File, *hosting.Commit, error) {
	branch := hosting.TargetBranch(opts.Branch, opts.Ref)

	content, err := decodeContent(file)
	if err != nil {
		return nil, nil, err
	}

	githubContentResponse, _, err := h.client.Repositories.CreateFile(ctx, repo.Owner, repo.Name, formatPath(file.Path), &github.RepositoryContentFileOptions{
		Branch:  branch,
		Content: content,
		Message: opts.Message,
	})
	if err != nil {
		return nil, nil, err
	}

	return mapFile(githubContentResponse.GetContent()), mapCommit(&githubContentResponse.Commit), nil
}

func (h *GithubService) getFileSHA(ctx context.Context, repo *hosting.Repository, path string, branch *string) (*string, error) {
	opts := &github.RepositoryContentGetOptions{}
	if branch != nil {
		opts.Ref = *branch
	}

	file, _, _, err := h.client.Repositories.GetContents(ctx, repo.Owner, repo.Name, path, opts)
	if err != nil {
		return nil, err
	}
	if file == nil {
		return nil, hosting.ErrPathIsDirectory
	}

	return file.SHA, nil
}

func (h *GithubService) UpdateFile(ctx context.Context, repo *hosting.Repository, file *hosting.File, opts *hosting.UpdateFileOpts) (*hosting.File, *hosting.Commit, error) {
	path := formatPath(file.Path)

	branch := hosting.TargetBranch(opts.Branch, opts.Ref)

	content, err := decodeContent(file)
	if err != nil {
		return nil, nil, err
	}

	sha, err := h.getFileSHA(ctx, repo, path, branch)
	if err != nil {
		return nil, nil, err
	}

	githubContentResponse, _, err := h.client.Repositories.UpdateFile(ctx, repo.Owner, repo.Name, path, &github.RepositoryContentFileOptions{
		Branch:  branch,
		SHA:     sha,
		Content: content,
		Message: opts.Message,
	})
	if err != nil {
		return nil, nil, err
	}

	return mapFile(githubContentResponse.GetContent()), mapCommit(&githubContentResponse.Commit), nil
}

func (h *GithubService) DeleteFile(ctx context.Context, repo *hosting.Repository, path string, opts *hosting.DeleteFileOpts) (*hosting.Commit, error) {
	path = formatPath(path)

	branch := hosting.TargetBranch(opts.Branch, opts.Ref)

	sha, err := h.getFileSHA(ctx, repo, path, branch)
	if err != nil {
		return nil, err
	}

	githubContentResponse, _, err := h.client.Repositories.DeleteFile(ctx, repo.Owner, repo.Name, formatPath(path), &github.RepositoryContentFileOptions{
		Branch:  branch,
		SHA:     sha,
		Message: opts.Message,
	})
	if err != nil {
		return nil, err
	}

	return mapCommit(&githubContentResponse.Commit), nil
}
