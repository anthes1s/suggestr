package reviews

import "github.com/gin-gonic/gin"

type Router struct {
	Group      *gin.RouterGroup
	Handler    *Handler
	Service    *Service
	Repository *Repository
}

func New() {}

func (r *Router) Register() error {
	return nil
}
