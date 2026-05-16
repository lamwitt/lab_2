package controller

import (
	"net/http"

	"books-api/internal/dto"
	"books-api/internal/service"

	"github.com/gin-gonic/gin"
)

type PublisherController struct {
	svc *service.PublisherService
}

func NewPublisherController(svc *service.PublisherService) *PublisherController {
	return &PublisherController{svc: svc}
}

func (c *PublisherController) RegisterRoutes(r *gin.Engine) {
	publishers := r.Group("/publishers")
	{
		publishers.GET("", c.GetAll)
		publishers.GET("/:id", c.GetByID)
		publishers.POST("", c.Create)
		publishers.PUT("/:id", c.Update)
		publishers.PATCH("/:id", c.Patch)
		publishers.DELETE("/:id", c.Delete)
	}
}

func (c *PublisherController) GetAll(ctx *gin.Context) {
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

func (c *PublisherController) GetByID(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	publisher, err := c.svc.GetByID(id)
	if err != nil {
		handleError(ctx, err, service.ErrPublisherNotFound, "publisher")
		return
	}
	ctx.JSON(http.StatusOK, publisher)
}

func (c *PublisherController) Create(ctx *gin.Context) {
	var body dto.CreatePublisherDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	publisher, err := c.svc.Create(&body)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusCreated, publisher)
}

func (c *PublisherController) Update(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	var body dto.UpdatePublisherDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	publisher, err := c.svc.Update(id, &body)
	if err != nil {
		handleError(ctx, err, service.ErrPublisherNotFound, "publisher")
		return
	}
	ctx.JSON(http.StatusOK, publisher)
}

func (c *PublisherController) Patch(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	var body dto.PatchPublisherDTO
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	publisher, err := c.svc.Patch(id, &body)
	if err != nil {
		handleError(ctx, err, service.ErrPublisherNotFound, "publisher")
		return
	}
	ctx.JSON(http.StatusOK, publisher)
}

func (c *PublisherController) Delete(ctx *gin.Context) {
	id, err := parseID(ctx)
	if err != nil {
		return
	}

	if err := c.svc.Delete(id); err != nil {
		handleError(ctx, err, service.ErrPublisherNotFound, "publisher")
		return
	}
	ctx.Status(http.StatusNoContent)
}
