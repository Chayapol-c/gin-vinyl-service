package auth

import (
	"gin-vinyl-service/app/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func (h *Handler) Authenticate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")

		if authHeader == "" {
			response.Fail(ctx, http.StatusUnauthorized, "UNAUTHORIZED", "missing authorization header")
			ctx.Abort()
			return
		}

		fields := strings.Fields(authHeader)

		if fields[0] != "Bearer" {
			response.Fail(ctx, http.StatusUnauthorized, "UNAUTHORIZED", "")
			ctx.Abort()
			return
		}

		accessToken := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := h.svc.ParseAccessToken(accessToken)

		if err != nil {
			response.Fail(ctx, http.StatusUnauthorized, "UNAUTHORIZED", "")
			ctx.Abort()
			return
		}

		ctx.Set("claims", claims)
		ctx.Next()

	}
}

func (h *Handler) RequireRole(roles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		claims, ok := ctx.Get("claims")
		if !ok {
			response.Fail(ctx, http.StatusUnauthorized, "UNAUTHORIZED", "missing authorization header")
			ctx.Abort()
			return
		}

		c, ok := claims.(*Claims)

		if !ok {
			response.Fail(ctx, http.StatusInternalServerError, "ERROR", "invalid claims type")
			ctx.Abort()
			return
		}

		for _, role := range roles {
			if c.Role == role {
				ctx.Next()
				return
			}
		}

		response.Fail(ctx, http.StatusForbidden, "FORBIDDEN", "insufficient permissions")
		ctx.Abort()
	}
}
