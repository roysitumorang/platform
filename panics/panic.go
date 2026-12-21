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
	PublishError(errors.New(err), []byte(strings.Join(message, "\n\n")), true)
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
		snip   string
		buffer bytes.Buffer
	)
	fmt.Fprintf(&buffer, `[%s] *%s*`, env, errs.Error())
	if len(tagString) > 0 {
		fmt.Fprintf(&buffer, " | %s", tagString)
	}
	if customMessage != "" {
		fmt.Fprintf(&buffer, "\n%s\n", customMessage)
	}
	if reqBody != nil {
		fmt.Fprintf(&buffer, " ```%s``` ", reqBody)
	}
	text := buffer.String()
	if withStackTrace {
		snip = fmt.Sprintf("```\n%s```", debug.Stack())
	}
	// Delegate to all registered publisher
	for _, p := range pubs {
		p(env, errs, text, snip)
	}
}
