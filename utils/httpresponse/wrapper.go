package httpresponse

import (
	"github.com/arkharamadhan/go-mini-pos/utils"
	"github.com/gin-gonic/gin"
)

type appMetadata struct {
	AppName string
	Version string
	Build   string
}

var meta appMetadata

func InitMeta(appName, version, build string) {
	meta = appMetadata{
		AppName: appName,
		Version: version,
		Build:   build,
	}
}

type HttpResponse struct {
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

func NewHttpResponse() *HttpResponse {
	return &HttpResponse{}
}

func (h *HttpResponse) WithMessage(message string) *HttpResponse {
	h.Message = message
	return h
}

func (h *HttpResponse) WithData(data any) *HttpResponse {
	h.Data = data
	return h
}

type WrapperResponseDTO struct {
	ID      string `json:"id,omitempty"`
	AppName string `json:"appName,omitempty"`
	Version string `json:"version,omitempty"`
	Build   string `json:"build,omitempty"`
	HttpResponse
}

func (h *HttpResponse) ToWrapperResponseDTO(ctx *gin.Context, httpStatus int) {
	wrapper := WrapperResponseDTO{
		ID:           utils.GetTraceID(ctx.Request.Context()),
		AppName:      meta.AppName,
		Version:      meta.Version,
		Build:        meta.Build,
		HttpResponse: *h,
	}

	ctx.JSON(httpStatus, wrapper)
}