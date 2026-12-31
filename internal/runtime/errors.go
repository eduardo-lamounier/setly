// Package runtime Defines runtime error, value types and the runtime's
// environment structure
package runtime

import (
	"fmt"
	"os"
)

type Error struct {
	Line    int
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("setly: %s [line %d]", e.Message, e.Line)
}

func (e *Error) Report() {
	fmt.Fprintln(os.Stderr, e)
}

func DivisionByZeroError(line int) *Error {
	return &Error{
		Line:    line,
		Message: "Attempted division by zero.",
	}
}
