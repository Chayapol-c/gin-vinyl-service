package middleware

import (
	"errors"
	ae "gin-vinyl-service/app/errors"
	"gin-vinyl-service/app/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()

		if len(ctx.Errors) > 0 {
			err := ctx.Errors.Last().Err

			var appErr *ae.AppError
			if errors.As(err, &appErr) {
				response.Fail(ctx, appErr.Status, appErr.Code, appErr.Message)
				return
			}

			response.Fail(ctx, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
			return
		}
	}
}
