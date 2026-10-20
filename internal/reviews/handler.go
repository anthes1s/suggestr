package reviews

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/package/helper"
)

type Handler struct {
	Service *Service
}

type CreateReviewRequest struct {
	Text   string `json:"text"`
	Rating int    `json:"rating"`
}

type EditReviewRequest struct {
	Text   string `json:"text"`
	Rating int    `json:"rating"`
}

func (h *Handler) Create(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	movieID := ctx.Query("movie_id")
	json, err := helper.GetJSON[CreateReviewRequest](ctx)
	if err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			gin.H{"error": err.Error()},
		)
		return
	}

	res, err := h.Service.CreateReview(ctx, userID, movieID, json.Text, json.Rating)
	if err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			gin.H{"error": err.Error()},
		)
		return

	}

	ctx.JSON(
		http.StatusCreated,
		gin.H{"data": &res},
	)
}

func (h *Handler) Remove(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	movieID := ctx.Query("movie_id")

	res, err := h.Service.RemoveReview(ctx, userID, movieID)
	if err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			gin.H{"error": err.Error()},
		)
	}

	ctx.JSON(
		http.StatusOK, gin.H{"data": &res},
	)
}

func (h *Handler) Edit(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	movieID := ctx.Query("movie_id")
	json, err := helper.GetJSON[EditReviewRequest](ctx)
	ctx.JSON(
		http.StatusBadRequest,
		gin.H{"error": err.Error()},
	)

	res, err := h.Service.EditReview(ctx, userID, movieID, json.Text, json.Rating)
	if err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			gin.H{"error": err.Error()},
		)
	}

	ctx.JSON(
		http.StatusOK, gin.H{"data": &res},
	)
}
