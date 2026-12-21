package panics

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
)

var (
	env                   string
	tagString             string
	capturedBadDeployment bool
	customMessage         string
	pubs                  []PublishFunc
)

type (
	// Tags type
	Tags map[string]string

	// Options type
	Options struct {
		Env           string
		Tags          Tags
		CustomMessage string
		Publishers    []PublishFunc
	}

	// PublishFunc defines a method that must be returned by publisher
	PublishFunc func(env string, errs error, text, snip string)
)

// SetOptions set Option
func SetOptions(o *Options) {
	env = o.Env
	pubs = o.Publishers
	tmp := []string{}
	for key, val := range o.Tags {
		tmp = append(tmp, fmt.Sprintf("`%s: %s`", key, val))
	}
	tagString = strings.Join(tmp, " | ")
	customMessage = o.CustomMessage
	CaptureBadDeployment()
}

// Capture will publish any errors
func Capture(err string, message ...string) {
	var tmp string
	for i, val := range message {
		if i == 0 {
			tmp += val
		} else {
			tmp += fmt.Sprintf("\n\n%s", val)
		}
	}

	PublishError(errors.New(err), []byte(tmp), true)
}

// CaptureBadDeployment will listen to SIGCHLD signal, and send notification when it's receive one.
func CaptureBadDeployment() {
	if !capturedBadDeployment {
		capturedBadDeployment = true
		go func() {
			term := make(chan os.Signal, 1)
			signal.Notify(term, syscall.SIGUSR1)
			for {
				<-term
				PublishError(errors.New("failed to deploy an application"), nil, false)
			}
		}()
	}
}

// PublishError to publish any kind of error to published channel
func PublishError(errs error, reqBody []byte, withStackTrace bool) {
	var (
		text       string
		snip       string
		buffer     bytes.Buffer
		errorStack = debug.Stack()
	)
	buffer.WriteString(fmt.Sprintf(`[%s] *%s*`, env, errs.Error()))
	if len(tagString) > 0 {
		buffer.WriteString(" | " + tagString)
	}
	if customMessage != "" {
		buffer.WriteString("\n" + customMessage + "\n")
	}
	if reqBody != nil {
		buffer.WriteString(fmt.Sprintf(" ```%s``` ", string(reqBody)))
	}
	text = buffer.String()
	if errorStack != nil && withStackTrace {
		snip = fmt.Sprintf("```\n%s```", string(errorStack))
	}
	// Delegate to all registered publisher
	for _, p := range pubs {
		p(env, errs, text, snip)
	}
}
