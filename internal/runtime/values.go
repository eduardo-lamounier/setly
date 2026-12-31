package runtime

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/eduardo-lamounier/setly/internal/syntax"
	"github.com/eduardo-lamounier/setly/internal/types"
)

type Value interface {
	aValue()

	fmt.Stringer

	Stringify() string
}

type Number float64

type String string

type Bool bool

type Nil struct{}

type Callable interface {
	Value

	aCallable()

	Arity() int
}

type Func struct {
	Declaration syntax.FuncExpr
	Closure     *Environment
}

type NativeFunc struct {
	name           string
	arity          int
	parameterTypes []types.Type
	parameterNames []string
	returnType     types.Type

	Call func(
		line int, args []Value, argTypes []types.Type,
	) (Value, types.Type, *Error)
}

type Tuple struct {
	Values []Value
	Types  []types.Type
}

type List struct {
	Values []Value
	Types  []types.Type
}

var stdScanner = bufio.NewScanner(os.Stdin)

// NOTE: These should also be defined in internal/types:

var (
	NativePrint = NativeFunc{
		"print",
		1,
		types.NativePrint.ParamsType,
		[]string{"s"},
		types.NativePrint.ReturnType,

		func(
			_ int, args []Value, _ []types.Type,
		) (Value, types.Type, *Error) {
			fmt.Println(args[0].Stringify())
			return nil, nil, nil
		},
	}
	NativeToNum = NativeFunc{
		"tonum",
		1,
		types.NativeToNum.ParamsType,
		[]string{"s"},
		types.NativePrint.ReturnType,

		func(
			line int, args []Value, _ []types.Type,
		) (Value, types.Type, *Error) {
			s := args[0].(String)
			var n Number

			f, err := strconv.ParseFloat(string(s), 64)
			if err != nil {
				return nil, nil, &Error{
					Line: line,
					Message: fmt.Sprintf(
						"Could not convert %s to a number.", s,
					),
				}
			}

			n = Number(f)
			return n, types.Number{}, nil
		},
	}
	NativeToStr = NativeFunc{
		"tostr",
		1,
		types.NativeToStr.ParamsType,
		[]string{"n"},
		types.NativeToStr.ReturnType,

		func(
			_ int, args []Value, _ []types.Type,
		) (Value, types.Type, *Error) {
			s := String(args[0].String())

			return s, types.String{}, nil
		},
	}
	NativeInput = NativeFunc{
		"input",
		0,
		types.NativeInput.ParamsType,
		[]string{},
		types.NativeInput.ReturnType,

		func(
			line int, _ []Value, _ []types.Type,
		) (Value, types.Type, *Error) {
			s := String("")
			if stdScanner.Scan() {
				s = String(stdScanner.Text())
			}

			if stdScanner.Err() != nil {
				return nil, nil, &Error{
					Line:    line,
					Message: "Something went wrong when reading from the user.",
				}
			}

			return s, types.String{}, nil
		},
	}
	NativeLen = NativeFunc{
		"len",
		1,
		types.NativeLen.ParamsType,
		[]string{},
		types.NativeLen.ReturnType,

		func(
			_ int, args []Value, _ []types.Type,
		) (Value, types.Type, *Error) {
			return Number(args[0].(List).Len()), types.Number{}, nil
		},
	}
	NativeAppend = NativeFunc{
		"append",
		2,
		types.NativeAppend.ParamsType,
		[]string{"l", "v"},
		types.NativeAppend.ReturnType,

		func(
			line int, args []Value, argTypes []types.Type,
		) (Value, types.Type, *Error) {
			l := args[0].(List)
			v := args[1]

			lty := argTypes[0].(types.List)
			vty := argTypes[1]

			if !lty.ElementType.Equals(vty) {
				return nil, nil, &Error{
					Line: line,
					Message: fmt.Sprintf(
						"Tried using value of type %s as %s when appending to list.",
						vty, lty.ElementType,
					),
				}
			}

			l.Values = append(l.Values, v)
			l.Types = append(l.Types, vty)

			return l, lty, nil
		},
	}
	NativeRemove = NativeFunc{
		"remove",
		2,
		types.NativeRemove.ParamsType,
		[]string{"l", "i"},
		types.NativeRemove.ReturnType,

		func(
			line int, args []Value, argTypes []types.Type,
		) (Value, types.Type, *Error) {
			l := args[0].(List)
			v := args[1].(Number)

			var list List
			list.Values = make([]Value, len(l.Values))
			list.Types = make([]types.Type, len(l.Types))

			copy(list.Values, l.Values)
			copy(list.Types, l.Types)

			lty := argTypes[0].(types.List)

			idx := int(v)

			list.Values = slices.Delete(list.Values, idx, idx+1)
			list.Types = slices.Delete(list.Types, idx, idx+1)

			return list, lty, nil
		},
	}
)

var NativeFunctions = map[string]struct {
	Value NativeFunc
	Type  types.Func
}{
	"print": {
		Value: NativePrint,
		Type:  types.NativePrint,
	},
	"tonum": {
		Value: NativeToNum,
		Type:  types.NativeToNum,
	},
	"tostr": {
		Value: NativeToStr,
		Type:  types.NativeToStr,
	},
	"input": {
		Value: NativeInput,
		Type:  types.NativeInput,
	},
	"len": {
		Value: NativeLen,
		Type:  types.NativeLen,
	},
	"append": {
		Value: NativeAppend,
		Type:  types.NativeAppend,
	},
	"remove": {
		Value: NativeRemove,
		Type:  types.NativeRemove,
	},
}

func (f Func) aCallable()       {}
func (f NativeFunc) aCallable() {}

func (n Number) aValue()     {}
func (s String) aValue()     {}
func (b Bool) aValue()       {}
func (n Nil) aValue()        {}
func (f Func) aValue()       {}
func (f NativeFunc) aValue() {}
func (t Tuple) aValue()      {}
func (l List) aValue()       {}

func (n Number) String() string {
	return n.Stringify()
}

func (s String) String() string {
	return fmt.Sprintf("\"%s\"", s.Stringify())
}

func (b Bool) String() string {
	return b.Stringify()
}

func (n Nil) String() string {
	return n.Stringify()
}

func (f Func) String() string {
	params := make([]string, f.Arity())

	for i, parameter := range f.Declaration.Parameters {
		params[i] = fmt.Sprintf(
			"%s %s",
			parameter.Name.Lexeme, typeExprToString(parameter.Type),
		)
	}

	if f.Declaration.ReturnType == nil {
		return fmt.Sprintf("func(%s)", strings.Join(params, ","))
	}

	return fmt.Sprintf(
		"func(%s) %s",
		strings.Join(params, ","), typeExprToString(f.Declaration.ReturnType),
	)
}

func (f NativeFunc) String() string {
	params := make([]string, f.Arity())

	for i := range f.arity {
		params[i] = fmt.Sprintf(
			"%s %s",
			f.parameterNames[i], f.parameterTypes[i],
		)
	}

	if f.returnType == nil {
		return fmt.Sprintf("func(%s)", strings.Join(params, ","))
	}

	return fmt.Sprintf(
		"func(%s) -> %s",
		strings.Join(params, ","), f.returnType,
	)
}

func (t Tuple) String() string {
	return t.Stringify()
}

func (l List) String() string {
	return l.Stringify()
}

func (n Number) Stringify() string {
	return strings.TrimSuffix(fmt.Sprint(float64(n)), ".0")
}

func (s String) Stringify() string {
	return string(s)
}

func (b Bool) Stringify() string {
	if bool(b) {
		return "true"
	} else {
		return "false"
	}
}

func (n Nil) Stringify() string {
	return "nil"
}

func (f Func) Stringify() string {
	if f.Declaration.Name != nil {
		return "<function " + f.Declaration.Name.Lexeme + ">"
	}

	return "<function>"
}

func (f NativeFunc) Stringify() string {
	return "<function " + f.name + ">"
}

func (t Tuple) Stringify() string {
	if len(t.Values) == 1 {
		return fmt.Sprintf("(%s,)", t.Values[0])
	}

	values := make([]string, len(t.Values))

	for i, v := range t.Values {
		values[i] = fmt.Sprint(v)
	}

	return fmt.Sprintf("(%s)", strings.Join(values, ","))
}

func (l List) Stringify() string {
	values := make([]string, len(l.Values))

	for i, v := range l.Values {
		values[i] = fmt.Sprint(v)
	}

	return fmt.Sprintf("[%s]", strings.Join(values, ","))
}

func ValueFromLiteral(literal any) Value {
	switch value := literal.(type) {
	case float64:
		return Number(value)
	case string:
		return String(value)
	case bool:
		return Bool(value)
	case nil:
		return Nil{}
	}

	panic("Invalid literal type to convert into a supported value.")
}

// =============================================================================

func (n Number) IsInt() bool {
	return math.Trunc(float64(n)) == float64(n)
}

func (f Func) Arity() int {
	return len(f.Declaration.Parameters)
}

func (f NativeFunc) Arity() int {
	return f.arity
}

func (t Tuple) Get(idx int) (value Value, typ types.Type) {
	return t.Values[idx], t.Types[idx]
}

func (t *Tuple) Set(idx int, value Value, typ types.Type) {
	t.Values[idx] = value
	t.Types[idx] = typ
}

func (l List) idxOutOfBounds(idx int) string {
	return fmt.Sprintf(
		"Index %d is out of bounds for list with %d elements.",
		idx, l.Len(),
	)
}

func (l List) Get(idx int) (value Value, typ types.Type, err error) {
	if idx < 0 || idx >= l.Len() {
		return nil, nil, errors.New(l.idxOutOfBounds(idx))
	}

	return l.Values[idx], l.Types[idx], nil
}

func (l *List) Set(idx int, value Value, typ types.Type) (err error) {
	if idx < 0 || idx >= l.Len() {
		return errors.New(l.idxOutOfBounds(idx))
	}

	l.Values[idx] = value
	l.Types[idx] = typ

	return
}

func (l List) Len() int {
	if len(l.Values) != len(l.Types) {
		panic("The list didn't track some type or value.")
	}

	return len(l.Values)
}

func (l List) Repeated(times int) List {
	var res List

	for range times {
		res.Values = append(res.Values, l.Values...)
		res.Types = append(res.Types, l.Types...)
	}

	return res
}

func (l List) Slice(left int, right int) (List, error) {
	if left < 0 || left > l.Len() {
		return List{}, errors.New(l.idxOutOfBounds(left))
	}

	// non-inclusive
	if right < 0 || right > l.Len() {
		return List{}, errors.New(l.idxOutOfBounds(right))
	}

	res := List{
		Values: []Value{},
		Types:  []types.Type{},
	}

	if left < right {
		res.Values = make([]Value, right-left)
		res.Types = make([]types.Type, right-left)

		copy(res.Values, l.Values[left:right])
		copy(res.Types, l.Types[left:right])
	}

	return res, nil
}

func typeExprToString(typeExpr syntax.TypeExpr) string {
	switch typeExpr := typeExpr.(type) {
	case syntax.UnionTypeExpr:
		var types []string
		for _, _type := range typeExpr.Types {
			types = append(types, typeExprToString(_type))
		}
		return strings.Join(types, " | ")
	case syntax.NamedTypeExpr:
		return typeExpr.Name.Lexeme
	case syntax.FuncTypeExpr:
		var params []string
		for _, param := range typeExpr.ParamsType {
			params = append(params, typeExprToString(param))
		}

		return fmt.Sprintf("func(%s) %s", strings.Join(params, ", "), typeExprToString(typeExpr.ReturnType))
	case syntax.TupleTypeExpr:
		var types []string
		for _, t := range typeExpr.Types {
			types = append(types, typeExprToString(t))
		}

		if len(types) == 1 {
			return fmt.Sprintf("(%s,)", types[0])
		}

		return fmt.Sprintf("(%s)", strings.Join(types, ","))
	default:
		panic("Not implemented type expression to print.")
	}
}

// Mod matches Lua's '%' operator.
//
// Unlike [math.Mod], which truncates the quotient toward zero and preserves
// the sign of the dividend a, Mod floors the quotient toward negative
// infinity so the result always carries the sign of the divisor b.
func Mod(a Number, b Number) Number {
	af, bf := float64(a), float64(b)

	res := math.Mod(af, bf)
	if res != 0 && (res > 0) != (bf > 0) {
		res += bf
	}
	if res == 0 {
		return Number(0) // normalize -0.0 to 0.0
	}

	return Number(res)
}
