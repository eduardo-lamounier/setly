// Package native Defines the native functions and types for Setly
package native

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/eduardo-lamounier/setly/internal/runtime"
	"github.com/eduardo-lamounier/setly/internal/types"
)

type Func struct {
	Name  string
	Type  types.Type
	Value runtime.Value
}

type Type struct {
	Name string
	Type types.Type
}

func Define(env *runtime.Environment) {
	for _, function := range Functions {
		env.Define(function.Name, function.Type, function.Value)
	}
}

var Functions = []Func{
	newNativeFunc(
		"print",
		[]string{"s"},
		[]types.Type{
			types.Any{},
		},
		nil,

		func(
			_ int, args []runtime.Value, _ []types.Type,
		) (runtime.Value, types.Type, *runtime.Error) {
			fmt.Println(args[0].Stringify())
			return nil, nil, nil
		},
	),
	newNativeFunc(
		"tonum",
		[]string{"s"},
		[]types.Type{
			types.String{},
		},
		types.Number{},

		func(
			line int, args []runtime.Value, _ []types.Type,
		) (runtime.Value, types.Type, *runtime.Error) {
			s := args[0].(runtime.String)
			var n runtime.Number

			f, err := strconv.ParseFloat(string(s), 64)
			if err != nil {
				return nil, nil, &runtime.Error{
					Line: line,
					Message: fmt.Sprintf(
						"Could not convert %s to a number.", s,
					),
				}
			}

			n = runtime.Number(f)
			return n, types.Number{}, nil
		},
	),
	newNativeFunc(
		"tostr",
		[]string{"n"},
		[]types.Type{
			types.Number{},
		},
		types.String{},

		func(
			_ int, args []runtime.Value, _ []types.Type,
		) (runtime.Value, types.Type, *runtime.Error) {
			s := runtime.String(args[0].String())

			return s, types.String{}, nil
		},
	),
	newNativeFunc(
		"input",
		[]string{},
		[]types.Type{},
		types.String{},

		func(
			line int, _ []runtime.Value, _ []types.Type,
		) (runtime.Value, types.Type, *runtime.Error) {
			s := runtime.String("")

			scanner := runtime.StdScanner
			if scanner.Scan() {
				s = runtime.String(scanner.Text())
			}

			if scanner.Err() != nil {
				return nil, nil, &runtime.Error{
					Line:    line,
					Message: "Something went wrong when reading from the user.",
				}
			}

			return s, types.String{}, nil
		},
	),
	newNativeFunc(
		"len",
		[]string{"l"},
		[]types.Type{
			types.NewList(types.Any{}),
		},
		types.Number{},

		func(
			_ int, args []runtime.Value, _ []types.Type,
		) (runtime.Value, types.Type, *runtime.Error) {
			l := args[0].(runtime.List)
			return runtime.Number(l.Len()), types.Number{}, nil
		},
	),
	newNativeFunc(
		"append",
		[]string{"l", "v"},
		[]types.Type{
			types.NewList(types.Any{}),
			types.Any{},
		},
		types.NewList(types.Any{}),

		func(
			line int, args []runtime.Value, argTypes []types.Type,
		) (runtime.Value, types.Type, *runtime.Error) {
			l := args[0].(runtime.List)
			v := args[1]

			lty := argTypes[0].(types.List)
			vty := argTypes[1]

			if !lty.ElementType.Equals(vty) {
				return nil, nil, &runtime.Error{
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
	),
	newNativeFunc(
		"remove",
		[]string{"l", "i"},
		[]types.Type{
			types.NewList(types.Any{}),
			types.Number{},
		},
		types.NewList(types.Any{}),

		func(
			line int, args []runtime.Value, argTypes []types.Type,
		) (runtime.Value, types.Type, *runtime.Error) {
			l := args[0].(runtime.List)
			v := args[1].(runtime.Number)

			var list runtime.List
			list.Values = make([]runtime.Value, len(l.Values))
			list.Types = make([]types.Type, len(l.Types))

			copy(list.Values, l.Values)
			copy(list.Types, l.Types)

			lty := argTypes[0].(types.List)

			idx := int(v)

			list.Values = slices.Delete(list.Values, idx, idx+1)
			list.Types = slices.Delete(list.Types, idx, idx+1)

			return list, lty, nil
		},
	),
}

var Types = []Type{
	newNativeType("any", types.Any{}),
	newNativeType("never", types.Never{}),
	newNativeType("unknown", types.Unknown{}),
	newNativeType("number", types.Number{}),
	newNativeType("string", types.String{}),
	newNativeType("bool", types.Bool{}),
	newNativeType("nil", types.Nil{}),
}

func newNativeFunc(
	name string,
	params []string,
	paramsType []types.Type,
	ret types.Type,
	call func(
		line int, args []runtime.Value, argTypes []types.Type,
	) (runtime.Value, types.Type, *runtime.Error),
) Func {
	if len(params) != len(paramsType) {
		panic(
			"Expected the same amount of parameter names and types in " +
				"native function.",
		)
	}

	return Func{
		Name: name,
		Type: types.NewFunc(paramsType, ret),
		Value: runtime.NativeFunc{
			Name:           name,
			ParameterTypes: paramsType,
			ParameterNames: params,
			ReturnType:     ret,
			Call:           call,
		},
	}
}

func newNativeType(name string, typ types.Type) Type {
	return Type{
		Name: name,
		Type: typ,
	}
}
