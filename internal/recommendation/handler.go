package recommendation

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Service *Service
}

func (h *Handler) GetRecommendation(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	rec, err := h.Service.GetRecommendation(ctx, userID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to get recommendation", "details": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": &rec,
	})
}

func (h *Handler) HandleRecommendation(ctx *gin.Context) {
	id := ctx.Param("id")
	status := RecommendationStatus(ctx.Query("status"))

	res, err := h.Service.UpdateRecommendationStatus(ctx, id, status)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to handle recommendation", "details": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": &res,
	})
}
