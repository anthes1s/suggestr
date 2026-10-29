package movies

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Service *Service
}

func (h *Handler) Get(ctx *gin.Context) {
	movieID := ctx.Query("id")

	res, err := h.Service.Get(ctx, movieID)
	if err != nil {
		ctx.JSON(
			http.StatusNotFound,
			gin.H{"error": "movie was not found", "details": err.Error()},
		)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": &res,
	})
}
