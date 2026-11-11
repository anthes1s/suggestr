package user

import (
	"io"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/internal/movies"
	"github.com/anthes1s/suggestr/package/cache"
	"github.com/anthes1s/suggestr/package/helper"
)

type Handler struct {
	Service *Service
	Cache   *cache.Cache
}

type EditProfileRequest struct {
	Name   *string               `form:"name"`
	Avatar *multipart.FileHeader `form:"avatar"`
}

func (h *Handler) EditProfile(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	req, err := helper.GetFormData[EditProfileRequest](ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to edit users profile", "details": err.Error()})
		return
	}

	var name string
	if req.Name != nil {
		name = *req.Name
	}

	var avatar io.Reader
	if req.Avatar != nil {
		file, err := req.Avatar.Open()
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to edit users profile", "details": err.Error()})
			return
		}
		defer file.Close()
		avatar = file
	}

	res, err := h.Service.EditProfile(ctx, userID, name, avatar)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to edit users profile", "details": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": &res})
}

func (h *Handler) GetUserProfile(ctx *gin.Context) {
	ownID := ctx.GetString("user_id")
	userID := ctx.Query("user_id")
	if userID == "" {
		userID = ownID
	}

	res, err := h.Service.GetUserProfile(ctx, userID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "user was not found", "details": err.Error()})
		return
	}

	isSelf := userID == ownID

	ctx.JSON(http.StatusOK, gin.H{"data": &res, "self": isSelf})
}

func (h *Handler) GetMovies(ctx *gin.Context) {
	ownID := ctx.GetString("user_id")
	userID := ctx.Query("user_id")
	if userID == "" {
		userID = ownID
	}

	res, err := h.Service.GetMovies(ctx, userID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isSelf := userID == ownID

	ctx.JSON(http.StatusOK, gin.H{"data": &res, "self": isSelf})
}

func (h *Handler) AddMovie(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	movieID := ctx.Query("movie_id")

	if err := h.Service.AddMovie(ctx, userID, movieID); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Successfully added movie to a list"})
}

func (h *Handler) RemoveMovie(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	movieID := ctx.Query("movie_id")

	removed, err := h.Service.RemoveMovie(ctx, userID, movieID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"data": &removed,
		},
	})
}

func (h *Handler) UpdateStatus(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	movieID := ctx.Query("movie_id")
	status := movies.WatchStatus(ctx.Query("status"))

	updated, err := h.Service.UpdateMovieStatus(ctx, userID, movieID, status)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"data": &updated,
		},
	})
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
