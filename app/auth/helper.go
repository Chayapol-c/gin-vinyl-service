package auth

import "github.com/gin-gonic/gin"

func AuthMiddleware(handler *Handler) gin.HandlerFunc {
	return handler.Authenticate()
}

func AdminOnly(handler *Handler) gin.HandlerFunc {
	return gin.HandlerFunc(func(ctx *gin.Context) {
		handler.Authenticate()(ctx)

		if ctx.IsAborted() {
			return
		}
		handler.RequireRole("admin")(ctx)
	})
}

func ProtectRoute(handler *Handler) (authenticate gin.HandlerFunc, adminOnly gin.HandlerFunc) {
	return handler.Authenticate(), handler.RequireRole("admin")
}
