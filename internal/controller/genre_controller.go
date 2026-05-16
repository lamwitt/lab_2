package controller

import (
	"net/http"

	"books-api/internal/dto"
	"books-api/internal/service"

	"github.com/gin-gonic/gin"
)

type GenreController struct {
	svc *service.GenreService
}

func NewGenreController(svc *service.GenreService) *GenreController {
	return &GenreController{svc: svc}
}

func (c *GenreController) RegisterRoutes(r *gin.Engine) {
	genres := r.Group("/genres")
	{
		genres.GET("", c.GetAll)
		genres.GET("/:id", c.GetByID)
		genres.POST("", c.Create)
		genres.PUT("/:id", c.Update)
		genres.PATCH("/:id", c.Patch)
		genres.DELETE("/:id", c.Delete)
	}
}

func (c *GenreController) GetAll(ctx *gin.Context) {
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

func (c *GenreController) GetByID(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	genre, err := c.svc.GetByID(id)
	if err != nil {
		handleError(ctx, err, service.ErrGenreNotFound, "genre")
		return
	}
	ctx.JSON(http.StatusOK, genre)
}

func (c *GenreController) Create(ctx *gin.Context) {
	var body dto.CreateGenreDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	genre, err := c.svc.Create(&body)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusCreated, genre)
}

func (c *GenreController) Update(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	var body dto.UpdateGenreDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	genre, err := c.svc.Update(id, &body)
	if err != nil {
		handleError(ctx, err, service.ErrGenreNotFound, "genre")
		return
	}
	ctx.JSON(http.StatusOK, genre)
}

func (c *GenreController) Patch(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	var body dto.PatchGenreDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	genre, err := c.svc.Patch(id, &body)
	if err != nil {
		handleError(ctx, err, service.ErrGenreNotFound, "genre")
		return
	}
	ctx.JSON(http.StatusOK, genre)
}

func (c *GenreController) Delete(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	if err := c.svc.Delete(id); err != nil {
		handleError(ctx, err, service.ErrGenreNotFound, "genre")
		return
	}
	ctx.Status(http.StatusNoContent)
}
