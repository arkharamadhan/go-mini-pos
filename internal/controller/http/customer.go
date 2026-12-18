package http

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/arkharamadhan/go-mini-pos/internal/entity"
	"github.com/arkharamadhan/go-mini-pos/utils/httpresponse"
	"github.com/gin-gonic/gin"
)

func (r *Router) initCustomerRoutes(app *gin.RouterGroup) {
	customers := app.Group("/customers")
	{
		customers.POST("", r.createCustomer)
		customers.GET("", r.getCustomers)
		customers.GET("/:id", r.getCustomerByID)
		customers.PUT("/:id", r.updateCustomer)
		customers.DELETE("/:id", r.deleteCustomer)
	}
}

func (r *Router) createCustomer(ctx *gin.Context) {
	var req entity.CreateCustomerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		r.httpErrorHandler(ctx, httpresponse.
			NewHTTPError().
			WithCode(http.StatusBadRequest).
			WithErrorCode("VALIDATION_ERROR").
			WithMessage(err),
		)
		return
	}

	res, err := r.customerService.Create(ctx.Request.Context(), req)
	if err != nil {
		r.httpErrorHandler(ctx, err)
		return
	}

	httpresponse.Created(ctx, httpresponse.
		NewHttpResponse().
		WithMessage("customer created").
		WithData(res),
	)
}

func (r *Router) getCustomers(ctx *gin.Context) {
	res, err := r.customerService.FindAll(ctx.Request.Context())
	if err != nil {
		r.httpErrorHandler(ctx, err)
		return
	}

	httpresponse.OK(ctx, httpresponse.
		NewHttpResponse().
		WithMessage("success get customers").
		WithData(res),
	)
}

func (r *Router) getCustomerByID(ctx *gin.Context) {
	id, err := parseUintID(ctx)
	if err != nil {
		r.httpErrorHandler(ctx, err)
		return
	}

	res, err := r.customerService.FindByID(ctx.Request.Context(), id)
	if err != nil {
		r.httpErrorHandler(ctx, err)
		return
	}

	httpresponse.OK(ctx, httpresponse.
		NewHttpResponse().
		WithMessage("success get customer").
		WithData(res),
	)
}

func (r *Router) updateCustomer(ctx *gin.Context) {
	id, err := parseUintID(ctx)
	if err != nil {
		r.httpErrorHandler(ctx, err)
		return
	}

	var req entity.UpdateCustomerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		r.httpErrorHandler(ctx, httpresponse.
			NewHTTPError().
			WithCode(http.StatusBadRequest).
			WithErrorCode("VALIDATION_ERROR").
			WithMessage(err),
		)
		return
	}

	res, err := r.customerService.Update(ctx.Request.Context(), id, req)
	if err != nil {
		r.httpErrorHandler(ctx, err)
		return
	}

	httpresponse.OK(ctx, httpresponse.
		NewHttpResponse().
		WithMessage("customer updated").
		WithData(res),
	)
}

func (r *Router) deleteCustomer(ctx *gin.Context) {
	id, err := parseUintID(ctx)
	if err != nil {
		r.httpErrorHandler(ctx, err)
		return
	}

	if err := r.customerService.Delete(ctx.Request.Context(), id); err != nil {
		r.httpErrorHandler(ctx, err)
		return
	}

	httpresponse.OK(ctx, httpresponse.
		NewHttpResponse().
		WithMessage("customer deleted"),
	)
}

func parseUintID(ctx *gin.Context) (uint, error) {
	rawID := ctx.Param("id")
	parsed, err := strconv.ParseUint(rawID, 10, 64)
	if err != nil || parsed == 0 {
		return 0, fmt.Errorf("invalid id %q: %w", rawID, entity.ErrInvalidInput)
	}
	return uint(parsed), nil
}
