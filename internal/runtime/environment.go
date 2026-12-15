package runtime

import (
	"fmt"

	"github.com/eduardo-lamounier/setly/internal/types"
)

type Environment struct {
	enclosing *Environment
	values    map[string]Value      // Values assigned to some variable
	types     map[string]types.Type // Type of the value assigned to some variable
}

var globalEnvironment *Environment

func GlobalEnvironment() *Environment {
	if globalEnvironment == nil {
		globalEnvironment = NewEnvironment(nil)

		// NOTE:
		// Types and variables defined here should be also defined in the type
		// checker's context and in the resolver.

		globalEnvironment.Define("native_print", types.NativePrint, NativePrint)
	}

	return globalEnvironment
}

func NewEnvironment(enclosing *Environment) *Environment {
	return &Environment{
		enclosing: enclosing,
		values:    make(map[string]Value),
		types:     make(map[string]types.Type),
	}
}

func (e Environment) ancestor(distance int) *Environment {
	env := &e
	for range distance {
		env = env.enclosing

		if env == nil {
			panic("Tried accesing an undefined environment. Invalid distance.")
		}
	}

	return env
}

func (e *Environment) Define(name string, typ types.Type, value Value) {
	e.values[name] = value
	e.types[name] = typ
}

func (e *Environment) Assign(name string, typ types.Type, value Value) {
	if _, ok := e.values[name]; !ok {
		panic(fmt.Sprintf("Undefined variable '%s' to assign a value to.", name))
	}

	e.values[name] = value
	e.types[name] = typ
}

func (e *Environment) AssignAt(
	name string,
	typ types.Type,
	value Value,
	distance int,
) {
	e.ancestor(distance).Assign(name, typ, value)
}

func (e Environment) Access(name string) (Value, types.Type) {
	if v, ok := e.values[name]; ok {
		return v, e.types[name]
	}

	panic(fmt.Sprintf("Undefined variable '%s'.", name))
}

func (e Environment) AccessAt(
	name string, distance int,
) (Value, types.Type) {
	return e.ancestor(distance).Access(name)
}
