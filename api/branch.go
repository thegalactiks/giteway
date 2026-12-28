package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/thegalactiks/giteway/hosting"
)

func (h *Handler) GetBranches(ctx *gin.Context) {
	hostingService := ctx.MustGet("hosting").(hosting.GitHostingService)
	repo := ctx.MustGet("repo").(*hosting.Repository)

	branches, err := hostingService.GetBranches(ctx.Request.Context(), repo)
	if err != nil {
		RespondError(ctx, http.StatusBadRequest, "failed to get branches", err)
		return
	}

	RespondJSON(ctx, http.StatusOK, branches)
}

type CreateBranchForm struct {
	Name string  `json:"name" form:"name" binding:"required"`
	Ref  *string `json:"ref" form:"ref" binding:"omitempty,min=1"`
	SHA  *string `json:"sha" form:"sha" binding:"omitempty,min=1"`
}

func (h *Handler) CreateBranch(ctx *gin.Context) {
	hostingService := ctx.MustGet("hosting").(hosting.GitHostingService)
	repo := ctx.MustGet("repo").(*hosting.Repository)

	var form CreateBranchForm
	if err := ctx.ShouldBind(&form); err != nil {
		RespondError(ctx, http.StatusBadRequest, HTTPRequestValidationFailed, err)
		return
	}

	if form.Ref != nil && form.SHA != nil {
		RespondError(ctx, http.StatusBadRequest, "provide either ref or sha, not both")
		return
	}

	branch, err := hostingService.CreateBranch(
		ctx.Request.Context(),
		repo,
		&hosting.CreateBranchOpts{
			Branch: &form.Name,
			Ref:    form.Ref,
			SHA:    form.SHA,
		},
	)
	if err != nil {
		RespondError(ctx, http.StatusBadRequest, "failed to create branch", err)
		return
	}

	RespondJSON(ctx, http.StatusCreated, branch)
}

type DeleteBranchUri struct {
	Branch string `uri:"branch" binding:"required"`
}

func (h *Handler) DeleteBranch(ctx *gin.Context) {
	var uri DeleteBranchUri
	if err := ctx.ShouldBindUri(&uri); err != nil {
		RespondError(ctx, http.StatusBadRequest, HTTPRequestValidationFailed, err)
		return
	}

	// the catch-all parameter keeps its leading slash, so "required" accepts an empty name
	name := strings.TrimPrefix(uri.Branch, "/")
	if name == "" {
		RespondError(ctx, http.StatusBadRequest, HTTPRequestValidationFailed)
		return
	}

	hostingService := ctx.MustGet("hosting").(hosting.GitHostingService)
	repo := ctx.MustGet("repo").(*hosting.Repository)

	err := hostingService.DeleteBranch(
		ctx.Request.Context(),
		repo,
		&hosting.Branch{
			Name: name,
		},
	)
	if err != nil {
		RespondError(ctx, http.StatusBadRequest, "failed to delete branch", err)
		return
	}

	RespondJSON(ctx, http.StatusNoContent, nil)
}
