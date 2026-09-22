package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Service *AuthService
}

func newHandler(as *AuthService) (*AuthHandler, error) {
	return &AuthHandler{
		Service: as,
	}, nil
}

func (ah *AuthHandler) SignIn(ctx *gin.Context) {
	ctx.JSON(http.StatusNotImplemented, gin.H{})
}

func (ah *AuthHandler) SignUp(ctx *gin.Context) {
	ctx.JSON(http.StatusNotImplemented, gin.H{})
}
