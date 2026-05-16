package controller

import (
	"errors"
	"net/http"

	"books-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func parseID(ctx *gin.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid id format"})
		return uuid.Nil, err
	}
	return id, nil
}

func handleError(ctx *gin.Context, err error, notFoundErr error, resource string) {
	if errors.Is(err, notFoundErr) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": resource + " not found"})
		return
	}
	if errors.Is(err, service.ErrConflict) {
		ctx.JSON(http.StatusConflict, gin.H{"error": resource + " already exists"})
		return
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
