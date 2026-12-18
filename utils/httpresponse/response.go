package httpresponse

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Error(ctx *gin.Context, httpErr *HTTPError) {
	if httpErr == nil {
		httpErr = NewHTTPError().
			WithCode(http.StatusInternalServerError).
			WithErrorCode("INTERNAL_SERVER_ERROR")
	}

	code := httpErr.StatusCode()
	if code == 0 {
		code = http.StatusInternalServerError
	}

	ctx.JSON(code, httpErr.ToResponseWithContext(ctx.Request.Context()))
}

func OK(ctx *gin.Context, res *HttpResponse) {
	res.ToWrapperResponseDTO(ctx, http.StatusOK)
}

func Created(ctx *gin.Context, res *HttpResponse) {
	res.ToWrapperResponseDTO(ctx, http.StatusCreated)
}

func NoContent(ctx *gin.Context, res *HttpResponse) {
	res.ToWrapperResponseDTO(ctx, http.StatusNoContent)
}

func Accepted(ctx *gin.Context, res *HttpResponse) {
	res.ToWrapperResponseDTO(ctx, http.StatusAccepted)
}

func BadRequest(ctx *gin.Context, res *HttpResponse) {
	res.ToWrapperResponseDTO(ctx, http.StatusBadRequest)
}

func Unauthorized(ctx *gin.Context, res *HttpResponse) {
	res.ToWrapperResponseDTO(ctx, http.StatusUnauthorized)
}

func Forbidden(ctx *gin.Context, res *HttpResponse) {
	res.ToWrapperResponseDTO(ctx, http.StatusForbidden)
}

func NotFound(ctx *gin.Context, res *HttpResponse) {
	res.ToWrapperResponseDTO(ctx, http.StatusNotFound)
}

func InternalServerError(ctx *gin.Context, res *HttpResponse) {
	res.ToWrapperResponseDTO(ctx, http.StatusInternalServerError)
}