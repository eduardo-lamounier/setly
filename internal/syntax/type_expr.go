package syntax

import "fmt"

type TypeExprID int

type TypeExpr interface {
	aTypeExpr()

	ID() TypeExprID

	Locatable
}

type typeExpr struct {
	Located

	id TypeExprID
}

type UnionTypeExpr struct {
	typeExpr

	Types []TypeExpr
}

type NamedTypeExpr struct {
	typeExpr

	Name Token
}

type FuncTypeExpr struct {
	typeExpr

	ParamsType []TypeExpr
	ReturnType TypeExpr
}

type GroupingTypeExpr struct {
	typeExpr

	Inner TypeExpr
}

type TupleTypeExpr struct {
	typeExpr

	Types []TypeExpr
}

type ListTypeExpr struct {
	typeExpr

	ElementType TypeExpr
}

func newTypeExprID() TypeExprID {
	currNodeID++
	return TypeExprID(currNodeID)
}

func (e typeExpr) ID() TypeExprID {
	return e.id
}

func (e typeExpr) aTypeExpr() {}

func (id TypeExprID) String() string {
	return fmt.Sprintf("TYPE_EXPR:%v", int(id))
}

////////////////////////////////////////////////////////////////////////////////

func newTypeExpr(loc Location) typeExpr {
	return typeExpr{
		Located: NewLocated(loc),
		id:      newTypeExprID(),
	}
}

func NewUnionTypeExpr(types []TypeExpr) UnionTypeExpr {
	return UnionTypeExpr{
		typeExpr: newTypeExpr(types[0].Location()),

		Types: types,
	}
}

func NewNamedTypeExpr(name Token) NamedTypeExpr {
	return NamedTypeExpr{
		typeExpr: newTypeExpr(name.Location()),

		Name: name,
	}
}

func NewFuncTypeExpr(
	paramsType []TypeExpr,
	returnType TypeExpr,
	loc Location,
) FuncTypeExpr {
	return FuncTypeExpr{
		typeExpr: newTypeExpr(loc),

		ParamsType: paramsType,
		ReturnType: returnType,
	}
}

func NewGroupingTypeExpr(inner TypeExpr, loc Location) GroupingTypeExpr {
	return GroupingTypeExpr{
		typeExpr: newTypeExpr(loc),

		Inner: inner,
	}
}

func NewTupleTypeExpr(types []TypeExpr, loc Location) TupleTypeExpr {
	return TupleTypeExpr{
		typeExpr: newTypeExpr(loc),

		Types: types,
	}
}

func NewListTypeExpr(elem TypeExpr, loc Location) ListTypeExpr {
	return ListTypeExpr{
		typeExpr: newTypeExpr(loc),

		ElementType: elem,
	}
}
