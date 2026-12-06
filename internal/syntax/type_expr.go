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

func (e typeExpr) ID() TypeExprID {
	return e.id
}

func (e typeExpr) aTypeExpr() {}

func (id TypeExprID) String() string {
	return fmt.Sprintf("TYPE_EXPR:%v", int(id))
}

////////////////////////////////////////////////////////////////////////////////

func newTypeExpr(id TypeExprID, loc Location) typeExpr {
	return typeExpr{
		Located: NewLocated(loc),
		id:      id,
	}
}

func NewUnionTypeExpr(id TypeExprID, types []TypeExpr) UnionTypeExpr {
	return UnionTypeExpr{
		typeExpr: newTypeExpr(id, types[0].Location()),

		Types: types,
	}
}

func NewNamedTypeExpr(id TypeExprID, name Token) NamedTypeExpr {
	return NamedTypeExpr{
		typeExpr: newTypeExpr(id, name.Location()),

		Name: name,
	}
}

func NewFuncTypeExpr(
	id TypeExprID,
	paramsType []TypeExpr,
	returnType TypeExpr,
	loc Location,
) FuncTypeExpr {
	return FuncTypeExpr{
		typeExpr: newTypeExpr(id, loc),

		ParamsType: paramsType,
		ReturnType: returnType,
	}
}
