package controller

import (
	"net/http"

	"books-api/internal/dto"
	"books-api/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthorController struct {
	svc *service.AuthorService
}

func NewAuthorController(svc *service.AuthorService) *AuthorController {
	return &AuthorController{svc: svc}
}

func (c *AuthorController) RegisterRoutes(r *gin.Engine) {
	authors := r.Group("/authors")
	{
		authors.GET("", c.GetAll)
		authors.GET("/:id", c.GetByID)
		authors.POST("", c.Create)
		authors.PUT("/:id", c.Update)
		authors.PATCH("/:id", c.Patch)
		authors.DELETE("/:id", c.Delete)
	}
}

func (c *AuthorController) GetAll(ctx *gin.Context) {
	var p dto.PaginationDTO
	if err := ctx.ShouldBindQuery(&p); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p.SetDefaults()

	result, err := c.svc.GetAll(&p)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, result)
}

func (c *AuthorController) GetByID(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	author, err := c.svc.GetByID(id)
	if err != nil {
		handleError(ctx, err, service.ErrAuthorNotFound, "author")
		return
	}
	ctx.JSON(http.StatusOK, author)
}

func (c *AuthorController) Create(ctx *gin.Context) {
	var body dto.CreateAuthorDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	author, err := c.svc.Create(&body)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusCreated, author)
}

func (c *AuthorController) Update(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	var body dto.UpdateAuthorDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	author, err := c.svc.Update(id, &body)
	if err != nil {
		handleError(ctx, err, service.ErrAuthorNotFound, "author")
		return
	}
	ctx.JSON(http.StatusOK, author)
}

func (c *AuthorController) Patch(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	var body dto.PatchAuthorDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	author, err := c.svc.Patch(id, &body)
	if err != nil {
		handleError(ctx, err, service.ErrAuthorNotFound, "author")
		return
	}
	ctx.JSON(http.StatusOK, author)
}

func (c *AuthorController) Delete(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	if err := c.svc.Delete(id); err != nil {
		handleError(ctx, err, service.ErrAuthorNotFound, "author")
		return
	}
	ctx.Status(http.StatusNoContent)
}
