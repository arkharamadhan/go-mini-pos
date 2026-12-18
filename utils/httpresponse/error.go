package httpresponse

import (
	"context"

	"github.com/arkharamadhan/go-mini-pos/utils"
	"github.com/sirupsen/logrus"
)

type WrapperErrorResponseDTO struct {
	WrapperResponseDTO
	ErrorCode string `json:"errorCode,omitempty"`
}

type HTTPError struct {
	Code      int
	Message   string
	ErrorCode string
	Data      any
}

func NewHTTPError() *HTTPError {
	return &HTTPError{}
}

func (h *HTTPError) Error() string {
	if h == nil {
		return ""
	}
	return h.Message
}

func (h *HTTPError) StatusCode() int {
	if h == nil {
		return 0
	}
	return h.Code
}

func (h *HTTPError) GetErrorCode() string {
	if h == nil {
		return ""
	}
	return h.ErrorCode
}

func (h *HTTPError) WithCode(code int) *HTTPError {
	h.Code = code
	return h
}

func (h *HTTPError) WithErrorCode(errorCode string) *HTTPError {
	h.ErrorCode = errorCode
	return h
}

func (h *HTTPError) WithMessage(err error) *HTTPError {
	if err != nil {
		h.Message = err.Error()
	}
	return h
}

func (h *HTTPError) WithData(data any) *HTTPError {
	h.Data = data
	return h
}

func (h *HTTPError) ToResponseWithContext(ctx context.Context) WrapperErrorResponseDTO {
	logrus.WithContext(ctx).WithFields(logrus.Fields{
		"code":      h.Code,
		"errorCode": h.ErrorCode,
	}).Error(h.Error())

	var res WrapperErrorResponseDTO
	res.ID = utils.GetTraceID(ctx)
	res.AppName = meta.AppName
	res.Version = meta.Version
	res.Build = meta.Build
	res.Message = h.Message
	res.Data = h.Data
	res.ErrorCode = h.ErrorCode

	return res
}