package user

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/package/cache"
)

type Handler struct {
	Service *Service
	cache   *cache.Cache
}

func (h *Handler) Get(ctx *gin.Context) {
}

func (h *Handler) Add(ctx *gin.Context) {
	value, ok := ctx.Get("user_id")
	if !ok {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	userID, ok := value.(string)
	if !ok {
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	movieID := ctx.Query("movie_id")

	if err := h.Service.Add(ctx, userID, movieID); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Successfully added movie to a list"})
}

func (h *Handler) Remove(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "idi nahuy"})
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "idi nahuy"})
}

func (h *Handler) MarkAsWatched(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"message": "idi nahuy"})
}
