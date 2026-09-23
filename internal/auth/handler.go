package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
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
	Name  string `json:"name"`
	Email string `json:"email"`
}

func newHandler(s *Service) (*Handler, error) {
	return &Handler{
		Service: s,
	}, nil
}

func (h *Handler) SignIn(ctx *gin.Context) {
	ctx.JSON(http.StatusNotImplemented, gin.H{})
}

func (h *Handler) SignUp(ctx *gin.Context) {
	var data SignUpRequest
	if err := ctx.ShouldBindJSON(&data); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.Service.SignUp(ctx, &data)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"data": &res})
}
