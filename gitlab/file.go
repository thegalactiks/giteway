package gitlab

import (
	"context"
	"net/http"
	"strings"

	"github.com/thegalactiks/giteway/hosting"
	gitlab "gitlab.com/gitlab-org/api/client-go/v2"
)

// mapTreeType maps a Git object type to the type used by GitHub.
func mapTreeType(t string) string {
	switch t {
	case "blob":
		return "file"
	case "tree":
		return "dir"
	case "commit":
		return "submodule"
	default:
		return t
	}
}

func mapTreeNode(n *gitlab.TreeNode) *hosting.File {
	file := hosting.File{
		ID:   n.ID,
		Type: mapTreeType(n.Type),
		Name: n.Name,
		Path: n.Path,
	}

	return &file
}

func mapFile(f *gitlab.File) *hosting.File {
	var encoding hosting.Encoding
	switch f.Encoding {
	case "base64":
		encoding = hosting.Base64Encoding
	default:
		encoding = hosting.TextEncoding
	}

	file := hosting.File{
		ID:       f.BlobID,
		Type:     "file",
		Content:  &f.Content,
		Encoding: &encoding,
		Size:     &f.Size,
		Name:     f.FileName,
		Path:     f.FilePath,
	}

	return &file
}

func formatPath(path string) string {
	return strings.TrimLeft(path, "/")
}

// readRef returns the ref to read from. HEAD is the default branch.
func readRef(opts *hosting.GetFileOpts) string {
	if opts.Ref != nil && *opts.Ref != "" {
		return *opts.Ref
	}

	return "HEAD"
}

// writeBranch returns the branch to commit to. GitLab requires one for writes.
func (h *GitlabService) writeBranch(ctx context.Context, repo *hosting.Repository, branch, ref *string) (*string, error) {
	if target := hosting.TargetBranch(branch, ref); target != nil {
		return target, nil
	}

	project, _, err := h.client.Projects.GetProject(createPid(repo), &gitlab.GetProjectOptions{}, gitlab.WithContext(ctx))
	if err != nil {
		return nil, err
	}

	return &project.DefaultBranch, nil
}

func (h *GitlabService) GetFiles(ctx context.Context, repo *hosting.Repository, path string, opts *hosting.GetFileOpts) (*hosting.File, []hosting.File, error) {
	pid := createPid(repo)
	pathWithoutSlash := strings.TrimLeft(path, "/")
	ref := readRef(opts)

	fileContent, resp, err := h.client.RepositoryFiles.GetFile(pid, pathWithoutSlash, &gitlab.GetFileOptions{
		Ref: &ref,
	})
	if err == nil {
		return mapFile(fileContent), nil, nil
	}
	// resp is nil when GitLab cannot be reached
	if resp == nil || resp.StatusCode != http.StatusNotFound {
		return nil, nil, err
	}

	treeNodes, _, err := h.client.Repositories.ListTree(pid, &gitlab.ListTreeOptions{
		Path:      &pathWithoutSlash,
		Ref:       &ref,
		Recursive: newFalse(),
	})
	if err != nil {
		return nil, nil, err
	}

	var files []hosting.File
	for _, n := range treeNodes {
		hostingFile := mapTreeNode(n)
		files = append(files, *hostingFile)
	}

	return nil, files, nil
}

func (h *GitlabService) GetRawFile(ctx context.Context, repo *hosting.Repository, path string, opts *hosting.GetFileOpts) ([]byte, error) {
	pid := createPid(repo)
	ref := readRef(opts)

	file, _, err := h.client.RepositoryFiles.GetRawFile(pid, formatPath(path), &gitlab.GetRawFileOptions{
		Ref: &ref,
	})

	return file, err
}

// commitFile applies the action with the commits API, which returns the commit it creates.
func (h *GitlabService) commitFile(ctx context.Context, repo *hosting.Repository, branch, message *string, action *gitlab.CommitActionOptions) (*hosting.Commit, error) {
	commit, _, err := h.client.Commits.CreateCommit(createPid(repo), &gitlab.CreateCommitOptions{
		Branch:        branch,
		CommitMessage: message,
		Actions:       []*gitlab.CommitActionOptions{action},
	}, gitlab.WithContext(ctx))
	if err != nil {
		return nil, err
	}

	return mapCommit(commit), nil
}

func (h *GitlabService) CreateFile(ctx context.Context, repo *hosting.Repository, file *hosting.File, opts *hosting.CreateFileOpts) (*hosting.File, *hosting.Commit, error) {
	branch, err := h.writeBranch(ctx, repo, opts.Branch, opts.Ref)
	if err != nil {
		return nil, nil, err
	}

	commit, err := h.commitFile(ctx, repo, branch, opts.Message, &gitlab.CommitActionOptions{
		Action:   gitlab.Ptr(gitlab.FileCreate),
		FilePath: gitlab.Ptr(formatPath(file.Path)),
		Content:  file.Content,
		Encoding: file.GetEncoding(),
	})
	if err != nil {
		return nil, nil, err
	}

	return &hosting.File{Path: formatPath(file.Path)}, commit, nil
}

func (h *GitlabService) UpdateFile(ctx context.Context, repo *hosting.Repository, file *hosting.File, opts *hosting.UpdateFileOpts) (*hosting.File, *hosting.Commit, error) {
	branch, err := h.writeBranch(ctx, repo, opts.Branch, opts.Ref)
	if err != nil {
		return nil, nil, err
	}

	commit, err := h.commitFile(ctx, repo, branch, opts.Message, &gitlab.CommitActionOptions{
		Action:   gitlab.Ptr(gitlab.FileUpdate),
		FilePath: gitlab.Ptr(formatPath(file.Path)),
		Content:  file.Content,
		Encoding: file.GetEncoding(),
	})
	if err != nil {
		return nil, nil, err
	}

	return &hosting.File{Path: formatPath(file.Path)}, commit, nil
}

func (h *GitlabService) DeleteFile(ctx context.Context, repo *hosting.Repository, path string, opts *hosting.DeleteFileOpts) (*hosting.Commit, error) {
	branch, err := h.writeBranch(ctx, repo, opts.Branch, opts.Ref)
	if err != nil {
		return nil, err
	}

	return h.commitFile(ctx, repo, branch, opts.Message, &gitlab.CommitActionOptions{
		Action:   gitlab.Ptr(gitlab.FileDelete),
		FilePath: gitlab.Ptr(formatPath(path)),
	})
}
