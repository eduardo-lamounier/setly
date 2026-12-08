// Package diagnostics Defines types and functions to handle reporting
// errors and warnings on locations of the source with messages.
package diagnostics

import (
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/eduardo-lamounier/setly/internal/syntax"
)

type Kind int

const (
	Error Kind = iota
	Warning
)

type Diagnostic struct {
	syntax.Located

	Kind    Kind
	Message string
	Source  string
}

func New(
	kind Kind,
	message string,
	loc syntax.Location,
	source string,
) Diagnostic {
	return Diagnostic{
		Located: syntax.NewLocated(loc),

		Message: message,
		Source:  source,
	}
}

func (d Diagnostic) Report() {
	lineBegin := 0
	for i := d.Pos(); i > 0; i-- {
		if d.Source[i-1] == '\n' {
			lineBegin = i
			break
		}
	}

	lineEnding := len(d.Source)
	for i := d.Pos(); i < len(d.Source)-1; i++ {
		if d.Source[i] == '\n' {
			lineEnding = i
			break
		}
	}

	line := strings.TrimRight(d.Source[lineBegin:lineEnding], "\n")

	// TODO: Show "warning" or "error" in different colors (orange and red,
	// 			 respectively)
	kind := "warning"
	if d.Kind == Error {
		kind = "error"
	}

	// TODO: Add source file name before line and column
	fmt.Fprintf(os.Stderr, "%d:%d: (%s) %s\n", d.Line(), d.Col(), kind, d.Message)
	fmt.Fprintf(os.Stderr, "%d | %s\n", d.Line(), line)

	offset := int(math.Log10(float64(d.Line()))+1) + 3
	fmt.Fprintf(os.Stderr, "%*s\n", offset+d.Pos()-lineBegin+len("^ here!"), "^ here!")
}
