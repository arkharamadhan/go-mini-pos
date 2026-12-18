package http

import (
	"errors"
	"net/http"

	"github.com/arkharamadhan/go-mini-pos/internal/entity"
	"github.com/arkharamadhan/go-mini-pos/utils/httpresponse"
	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	CustomerService entity.ICustomerService
}

type Router struct {
	customerService entity.ICustomerService
}

func NewRouter(deps RouterDeps) *Router {
	return &Router{
		customerService: deps.CustomerService,
	}
}

func (r *Router) RegisterRoutes(engine *gin.Engine) {
	engine.GET("/health", r.healthCheck)

	v1 := engine.Group("/v1")
	r.initCustomerRoutes(v1)
}

func (r *Router) healthCheck(ctx *gin.Context) {
	httpresponse.OK(ctx, httpresponse.
		NewHttpResponse().
		WithMessage("service is healthy").
		WithData(gin.H{"status": "ok"}),
	)
}

func (r *Router) httpErrorHandler(ctx *gin.Context, err error) {
	var httpErr *httpresponse.HTTPError
	if errors.As(err, &httpErr) {
		httpresponse.Error(ctx, httpErr)
		return
	}

	switch {
	case errors.Is(err, entity.ErrNotFound):
		httpresponse.Error(ctx, httpresponse.NewHTTPError().
			WithCode(http.StatusNotFound).
			WithErrorCode("NOT_FOUND").
			WithMessage(err))
	case errors.Is(err, entity.ErrDuplicate):
		httpresponse.Error(ctx, httpresponse.NewHTTPError().
			WithCode(http.StatusConflict).
			WithErrorCode("CONFLICT").
			WithMessage(err))
	case errors.Is(err, entity.ErrInvalidInput):
		httpresponse.Error(ctx, httpresponse.NewHTTPError().
			WithCode(http.StatusBadRequest).
			WithErrorCode("BAD_REQUEST").
			WithMessage(err))
	default:
		httpresponse.Error(ctx, httpresponse.NewHTTPError().
			WithCode(http.StatusInternalServerError).
			WithErrorCode("INTERNAL_SERVER_ERROR").
			WithMessage(err))
	}
}
