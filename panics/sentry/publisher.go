package sentry

import (
	"github.com/getsentry/sentry-go"
	"github.com/roysitumorang/platform/panics"
)

// Publisher publish error messages to sentry
func Publisher(dsn string) panics.PublishFunc {
	if err := sentry.Init(sentry.ClientOptions{Dsn: dsn}); err != nil {
		return nil
	}
	return func(env string, errs error, text, snip string) {
		go func() {
			excep := sentry.Exception{
				Type:       errs.Error(),
				Value:      snip,
				Stacktrace: sentry.ExtractStacktrace(errs),
			}
			event := sentry.NewEvent()
			event.Message = errs.Error()
			event.Exception = append(event.Exception, excep)
			event.Environment = env
			event.Contexts = map[string]sentry.Context{
				"panic": {
					"env":   env,
					"error": errs.Error(),
				},
			}
			sentry.CaptureEvent(event)
		}()
	}
}
