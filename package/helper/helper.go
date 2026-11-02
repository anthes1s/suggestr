package helper

import (
	"github.com/gin-gonic/gin"
)

func GetJSON[T any](ctx *gin.Context) (*T, error) {
	var data T
	if err := ctx.ShouldBindJSON(&data); err != nil {
		return nil, err
	}

	return &data, nil
}

func GetFormData[T any](ctx *gin.Context) (*T, error) {
	var data T
	if err := ctx.ShouldBind(&data); err != nil {
		return nil, err
	}

	return &data, nil
}
