package utils

import (
	"context"
)

func GetTraceID(ctx context.Context) string {
	traceID, ok := ctx.Value("traceID").(string)

	if !ok {
		return ""
	}

	return traceID
}