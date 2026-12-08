// Package setly Is responsible for handling source processing and execution
package setly

import (
	"fmt"

	"github.com/eduardo-lamounier/setly/internal/diagnostics"
	"github.com/eduardo-lamounier/setly/internal/interpreter"
	"github.com/eduardo-lamounier/setly/internal/lexer"
	"github.com/eduardo-lamounier/setly/internal/parser"
	"github.com/eduardo-lamounier/setly/internal/semantic"
)

const errorMessage = "errors were found in the source code"

func Run(source string, opts interpreter.Options) error {
	tokens, hadError, ds := lexer.Scan(source)

	reportAll(ds)
	if hadError {
		return fmt.Errorf(errorMessage)
	}

	stmts, hadError, ds := parser.Parse(source, tokens)

	reportAll(ds)
	if hadError {
		return fmt.Errorf(errorMessage)
	}

	vars, elaboratedTypes, hadError, ds := semantic.Analyze(source, stmts)

	reportAll(ds)
	if hadError {
		return fmt.Errorf(errorMessage)
	}

	err := interpreter.Interpret(stmts, vars, elaboratedTypes, opts)
	if err != nil {
		return err
	}

	return nil
}

func reportAll(ds []diagnostics.Diagnostic) {
	for _, d := range ds {
		d.Report()
	}
}
