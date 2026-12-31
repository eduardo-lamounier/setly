// Package types Defines the structures used to represent types, as well as
// operations on those types.
package types

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

type Type interface {
	aType()

	Equals(other Type) bool
	Accepts(other Type) bool

	fmt.Stringer
}

type Invalid struct{}

type Any struct{}

type Never struct{}

type Unknown struct{}

type Number struct{}

type String struct{}

type Bool struct{}

type Nil struct{}

type Func struct {
	ParamsType []Type
	ReturnType Type
}

type Union struct {
	Types []Type
}

type Tuple struct {
	Types []Type
}

type List struct {
	ElementType Type
}

type Named struct {
	Name       string
	Underlying Type
}

var NativeTypes = map[string]Type{
	"any":     Any{},
	"never":   Never{},
	"unknown": Unknown{},
	"number":  Number{},
	"string":  String{},
	"bool":    Bool{},
	"nil":     Nil{},
}

// NOTE: These should also be defined in internal/runtime:

var (
	NativePrint  = NewFunc([]Type{Any{}}, nil)
	NativeToNum  = NewFunc([]Type{String{}}, Number{})
	NativeToStr  = NewFunc([]Type{Number{}}, String{})
	NativeInput  = NewFunc([]Type{}, String{})
	NativeLen    = NewFunc([]Type{NewList(Any{})}, Number{})
	NativeAppend = NewFunc([]Type{NewList(Any{}), Any{}}, NewList(Any{}))
	NativeRemove = NewFunc([]Type{NewList(Any{}), Number{}}, NewList(Any{}))
)

var NativeFunctions = map[string]Func{
	"print":  NativePrint,
	"tonum":  NativeToNum,
	"tostr":  NativeToStr,
	"input":  NativeInput,
	"len":    NativeLen,
	"append": NativeAppend,
	"remove": NativeRemove,
}

func (t Invalid) aType() {}
func (t Any) aType()     {}
func (t Never) aType()   {}
func (t Unknown) aType() {}
func (t Number) aType()  {}
func (t String) aType()  {}
func (t Bool) aType()    {}
func (t Nil) aType()     {}
func (t Func) aType()    {}
func (t Union) aType()   {}
func (t Tuple) aType()   {}
func (t List) aType()    {}
func (t Named) aType()   {}

func (t Invalid) Equals(other Type) bool {
	return true
}

func (t Any) Equals(other Type) bool {
	_, ok := other.(Any)
	return ok
}

func (t Never) Equals(other Type) bool {
	_, ok := other.(Never)
	return ok
}

func (t Unknown) Equals(other Type) bool {
	_, ok := other.(Unknown)
	return ok
}

func (t Number) Equals(other Type) bool {
	_, ok := other.(Number)
	return ok
}

func (t String) Equals(other Type) bool {
	_, ok := other.(String)
	return ok
}

func (t Bool) Equals(other Type) bool {
	_, ok := other.(Bool)
	return ok
}

func (t Nil) Equals(other Type) bool {
	_, ok := other.(Nil)
	return ok
}

func (t Func) Equals(other Type) bool {
	switch other := other.(type) {
	case Func:
		sameParameters := func() bool {
			for i := range t.ParamsType {
				if !t.ParamsType[i].Equals(other.ParamsType[i]) {
					return false
				}
			}

			return true
		}

		if t.ReturnType == nil || other.ReturnType == nil {
			if t.ReturnType != other.ReturnType {
				return false
			}

			// Both have no return type
			return sameParameters()
		}

		if !t.ReturnType.Equals(other.ReturnType) {
			return false
		}

		if len(t.ParamsType) != len(other.ParamsType) {
			return false
		}

		return sameParameters()
	default:
		return false
	}
}

func (t Union) Equals(other Type) bool {
	switch other := other.(type) {
	case Union:
		if len(t.Types) != len(other.Types) {
			return false
		}

		// Both unions should contain the same types to be considered equal.
		// For instance 'number | string' is equal to 'string | number'. Since the
		// order doesn't matter.

		count := make(map[reflect.Type]int)
		for _, typ := range t.Types {
			count[reflect.TypeOf(typ)]++
		}

		for _, typ := range other.Types {
			t := reflect.TypeOf(typ)

			if count[t] == 0 {
				return false
			}

			count[t]--
		}

		return true
	default:
		return false
	}
}

func (t Tuple) Equals(other Type) bool {
	switch other := other.(type) {
	case Tuple:
		// In a tuple, the order of the types matter.
		// e.g. (number, string) is not the same as (string, number)
		return slices.EqualFunc(t.Types, other.Types, func(a Type, b Type) bool {
			return a.Equals(b)
		})
	default:
		return false
	}
}

func (t List) Equals(other Type) bool {
	switch other := other.(type) {
	case List:
		return t.ElementType.Equals(other.ElementType)
	default:
		return false
	}
}

func (t Named) Equals(other Type) bool {
	switch other := other.(type) {
	case Named:
		res := t.Name == other.Name
		if res && !t.Underlying.Equals(other.Underlying) {
			panic("Two types of same name should have the same underlying types.")
		}

		return res
	default:
		return false
	}
}

func (t Invalid) Accepts(other Type) bool {
	return other.Equals(Never{}) || t.Equals(other)
}

func (t Any) Accepts(other Type) bool {
	return true
}

func (t Never) Accepts(other Type) bool {
	return t.Equals(other)
}

func (t Unknown) Accepts(other Type) bool {
	return true
}

func (t Number) Accepts(other Type) bool {
	return other.Equals(Never{}) || t.Equals(other)
}

func (t String) Accepts(other Type) bool {
	return other.Equals(Never{}) || t.Equals(other)
}

func (t Bool) Accepts(other Type) bool {
	return other.Equals(Never{}) || t.Equals(other)
}

func (t Nil) Accepts(other Type) bool {
	return other.Equals(Never{}) || t.Equals(other)
}

func (t Union) Accepts(other Type) bool {
	if other.Equals(Never{}) {
		return true
	}

	switch other := other.(type) {
	case Union:
		for _, typ := range other.Types {
			if !slices.ContainsFunc(t.Types, func(t Type) bool {
				return t.Equals(typ)
			}) {
				return false
			}
		}

		return true
	default:
		return slices.ContainsFunc(t.Types, func(t Type) bool {
			return t.Equals(other)
		})
	}
}

func (t Func) Accepts(other Type) bool {
	return other.Equals(Never{}) || t.Equals(other)
}

func (t Tuple) Accepts(other Type) bool {
	if other.Equals(Never{}) {
		return true
	}

	switch other := other.(type) {
	case Tuple:
		return slices.EqualFunc(t.Types, other.Types, func(a Type, b Type) bool {
			return a.Accepts(b)
		})
	default:
		return false
	}
}

func (t List) Accepts(other Type) bool {
	if other.Equals(Never{}) {
		return true
	}
  
	switch other := other.(type) {
	case List:
		return t.ElementType.Accepts(other.ElementType)
  default:
    return false
  }
}

func (t Named) Accepts(other Type) bool {
	return other.Equals(Never{}) || t.Equals(other)
}

func (t Invalid) String() string {
	return "|type error|"
}

func (t Any) String() string {
	return "any"
}

func (t Never) String() string {
	return "never"
}

func (t Unknown) String() string {
	return "unknown"
}

func (t Number) String() string {
	return "number"
}

func (t String) String() string {
	return "string"
}

func (t Bool) String() string {
	return "bool"
}

func (t Nil) String() string {
	return "nil"
}

func (t Func) String() string {
	params := make([]string, len(t.ParamsType))
	for i, t := range t.ParamsType {
		params[i] = fmt.Sprint(t)
	}

	return fmt.Sprintf("func(%s) -> %s", strings.Join(params, ", "), t.ReturnType)
}

func (t Union) String() string {
	types := make([]string, len(t.Types))
	for i, t := range t.Types {
		types[i] = fmt.Sprint(t)
	}

	return strings.Join(types, " | ")
}

func (t Tuple) String() string {
	types := make([]string, len(t.Types))
	for i, t := range t.Types {
		types[i] = fmt.Sprint(t)
	}

	if len(types) == 1 {
		return fmt.Sprintf("(%s,)", types[0])
	}

	return fmt.Sprintf("(%s)", strings.Join(types, ","))
}

func (t List) String() string {
	return fmt.Sprintf("[%s]", t.ElementType)
}

func (t Named) String() string {
	return t.Name
}

////////////////////////////////////////////////////////////////////////////////

func NewFunc(params []Type, ret Type) Func {
	return Func{
		ParamsType: params,
		ReturnType: ret,
	}
}

func NewUnion(types ...Type) Union {
	return Union{
		Types: types,
	}
}

func NewTuple(types ...Type) Tuple {
	return Tuple{
		Types: types,
	}
}

func NewList(elem Type) List {
	return List{
		ElementType: elem,
	}
}

func NewNamed(name string, underlying Type) Named {
	return Named{name, underlying}
}

func FromLiteral(literal any) Type {
	switch literal.(type) {
	case float64:
		return Number{}
	case string:
		return String{}
	case bool:
		return Bool{}
	case nil:
		return Nil{}
	}

	panic("Invalid literal type to get a supported type.")
}

func Overlaps(a Type, b Type) bool {
	unionOverlapsWith := func(u Union, typ Type) bool {
		return slices.ContainsFunc(u.Types, func(t Type) bool {
			return Overlaps(t, typ)
		})
	}

	switch a := a.(type) {
	case Any, Unknown:
		return true
	case Never:
		return false
	case Union:
		return unionOverlapsWith(a, b)
	case Tuple:
		switch b := b.(type) {
		case Tuple:
			return slices.EqualFunc(a.Types, b.Types, func(a Type, b Type) bool {
				return Overlaps(a, b)
			})
		default:
			return Overlaps(b, a)
		}
	case List:
		switch b := b.(type) {
		case List:
			return Overlaps(a.ElementType, b.ElementType)
		default:
			return Overlaps(b, a)
		}
	case Named:
		return Overlaps(a.Underlying, b)
	case Invalid:
		return true
	default:
		switch b := b.(type) {
		case Any, Unknown, Never, Union, Named, Tuple, List:
			return Overlaps(b, a)
		default:
			return a.Equals(b)
		}
	}
}

func (t Named) BaseType() (base Type) {
	base = t

	for ok := true; ok && base.(Named).Underlying != nil; _, ok = base.(Named) {
		base = base.(Named).Underlying
	}

	return
}

func IsUnion(typ Type) bool {
	_, ok := typ.(Union)
	return ok
}

func IsFunc(typ Type) bool {
	_, ok := typ.(Func)
	return ok
}

func IsTuple(typ Type) bool {
	_, ok := typ.(Tuple)
	return ok
}

func IsList(typ Type) bool {
	_, ok := typ.(List)
	return ok
}
