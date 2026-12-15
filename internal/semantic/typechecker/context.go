package typechecker

import (
	"fmt"

	"github.com/eduardo-lamounier/setly/internal/syntax"
	"github.com/eduardo-lamounier/setly/internal/types"
)

type context struct {
	enclosing *context
	types     map[string]types.Type // Defined types
	vars      map[string]types.Type // Types associated with declared variables
}

// Should not be accesed directly. Use [globalContext].
var global *context

func globalContext() *context {
	if global == nil {
		global = newContext(nil)

		// NOTE:
		// * Types and variables defined here should be also defined in the
		// resolver;
		// * Variables should be also defined in the runtime's environment table.

		global.defineType("any", types.Any{})
		global.defineType("number", types.Number{})
		global.defineType("string", types.String{})
		global.defineType("bool", types.Bool{})
		global.defineType("nil", types.Nil{})

		global.defineVar("native_print", types.NativePrint)
	}

	return global
}

func newContext(enclosing *context) *context {
	return &context{
		enclosing: enclosing,
		types:     make(map[string]types.Type),
		vars:      make(map[string]types.Type),
	}
}

func (c *context) ancestor(distance int) *context {
	ctx := c
	for range distance {
		ctx = ctx.enclosing

		if ctx == nil {
			panic("Tried accessing an undefined context. Invalid distance.")
		}
	}

	return ctx
}

func (c *context) defineType(name string, typ types.Type) {
	c.types[name] = typ
}

func (c context) accessType(name string) types.Type {
	if typ, ok := c.types[name]; ok {
		return typ
	}

	panic(fmt.Sprintf("Undefined type '%s'.", name))
}

func (c context) accessTypeAt(name string, distance int) types.Type {
	return c.ancestor(distance).accessType(name)
}

func (c *context) defineVar(name string, typ types.Type) {
	c.vars[name] = typ
}

func (c *context) definePatternVars(pat syntax.Pattern, typ types.Type) {
	switch pat := pat.(type) {
	case syntax.IDPattern:
		c.defineVar(pat.Name.Lexeme, typ)
	case syntax.TuplePattern:
		if t, ok := typ.(types.Named); ok {
			typ = t.BaseType()
		}

		if typ, ok := typ.(types.Tuple); ok {
			for i, pat := range pat.Pats {
				c.definePatternVars(pat, typ.Types[i])
			}
			return
		}

		panic("Can't define variable(s) type(s) from pattern tuple" +
			" if type isn't a tuple type.")
	default:
		panic("Not implemented pattern kind to define variable(s)'s type(s). from")
	}
}

func (c context) accessVar(name string) types.Type {
	if typ, ok := c.vars[name]; ok {
		return typ
	}

	panic(fmt.Sprintf("Undefined type for '%s'.", name))
}

func (c context) accessVarAt(name string, distance int) types.Type {
	return c.ancestor(distance).accessVar(name)
}
