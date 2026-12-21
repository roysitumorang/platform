package echohandler

import (
	"errors"
	"net/http"
	"net/http/httputil"

	"github.com/roysitumorang/platform/panics"
	"github.com/labstack/echo/v4"
)

// Capture handle panic on echo handler.
func Capture(h echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		var err error
		request, err := httputil.DumpRequest(c.Request(), true)
		defer func() {
			r := recover()
			if r != nil {
				switch t := r.(type) {
				case string:
					err = errors.New(t)
				case error:
					err = t
				default:
					err = errors.New("unknown error")
				}
				panics.PublishError(err, request, true)
				http.Error(c.Response().Writer, err.Error(), http.StatusInternalServerError)
			}
		}()
		return h(c)
	}
}
