package cli

import (
	"fmt"
	"io"

	"github.com/totocaster/things-cli-go/internal/output"
)

// ExitCoder is implemented by errors that want to control the process exit code.
type ExitCoder interface {
	error
	ExitCode() int
}

type exitError struct {
	err  error
	code int
}

func (e *exitError) Error() string {
	if e.err == nil {
		return ""
	}
	return e.err.Error()
}

func (e *exitError) Unwrap() error {
	return e.err
}

func (e *exitError) ExitCode() int {
	if e.code == 0 {
		return 1
	}
	return e.code
}

func newExitError(code int, err error) error {
	return &exitError{err: err, code: code}
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Message  string `json:"message"`
	ExitCode int    `json:"exit_code"`
}

func exitCodeFor(err error) int {
	if cliErr, ok := err.(interface{ ExitCode() int }); ok {
		return cliErr.ExitCode()
	}
	return 1
}

func reportError(w io.Writer, err error, code int, asJSON bool) error {
	if asJSON {
		return output.JSON(w, errorResponse{
			Error: errorBody{
				Message:  err.Error(),
				ExitCode: code,
			},
		})
	}

	_, writeErr := fmt.Fprintf(w, "Error: %v\n", err)
	return writeErr
}
