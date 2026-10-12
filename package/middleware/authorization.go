package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/anthes1s/suggestr/package/cache"
)

func Authorization(cache *cache.Cache) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		sid, err := ctx.Cookie("sid")
		if err != nil {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		session, err := cache.GetSession(ctx, sid)
		if err != nil {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		ctx.Set("user_id", session.UserID)
		ctx.Next()
	}
}
