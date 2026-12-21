package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
)

// Do executes http request
// Returns response and error
func Do(ctx context.Context, client *http.Client, req *http.Request) (*http.Response, error) {
	if client == nil {
		return nil, errors.New("httptracer: nil client")
	}
	if req == nil {
		return nil, errors.New("httptracer: nil request")
	}
	if requestID, ok := ctx.Value(echo.HeaderXRequestID).(string); ok && requestID != "" {
		req.Header.Set(echo.HeaderXRequestID, requestID)
	}
	req = req.WithContext(ctx)
	return client.Do(req)
}
