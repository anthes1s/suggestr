package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/package/helper"
)

type Handler struct {
	Service *Service
}

type SignUpRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type SignUpResponse struct {
	SID string `json:"sid"`
}

type SignInRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type SignInResponse struct {
	SID string `json:"sid"`
}

func (h *Handler) SignIn(ctx *gin.Context) {
	data, err := helper.GetJSON[SignInRequest](ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.Service.SignIn(ctx, data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cookie := &http.Cookie{
		Name:     "sid",
		Value:    res.SID,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	ctx.SetCookieData(cookie)

	ctx.JSON(http.StatusOK, gin.H{"data": &res})
}

func (h *Handler) SignUp(ctx *gin.Context) {
	data, err := helper.GetJSON[SignUpRequest](ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.Service.SignUp(ctx, data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"data": &res})
}

func (h *Handler) CheckUniqueEmail(ctx *gin.Context) {
	email := ctx.Query("email")

	unique, err := h.Service.CheckUniqueEmail(ctx, email)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": gin.H{"unique": unique}})
}
