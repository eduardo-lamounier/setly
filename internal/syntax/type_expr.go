package syntax

type TypeExpr interface {
	aTypeExpr()
	Locatable
}

type UnionTypeExpr struct {
	Located

	Types []TypeExpr
}

type NamedTypeExpr struct {
	Located

	Name Token
}

type FuncTypeExpr struct {
	Located

	ParamsType []TypeExpr
	ReturnType TypeExpr
}

func (e UnionTypeExpr) aTypeExpr() {}
func (e NamedTypeExpr) aTypeExpr() {}
func (e FuncTypeExpr) aTypeExpr()  {}

////////////////////////////////////////////////////////////////////////////////

func NewUnionTypeExpr(types []TypeExpr) UnionTypeExpr {
	return UnionTypeExpr{
		Located: NewLocated(types[0].Location()),

		Types: types,
	}
}

func NewNamedTypeExpr(name Token) NamedTypeExpr {
	return NamedTypeExpr{
		Located: NewLocated(LocationFromToken(name)),

		Name: name,
	}
}

func NewFuncTypeExpr(
	paramsType []TypeExpr,
	returnType TypeExpr,
	loc Location,
) FuncTypeExpr {
	return FuncTypeExpr{
		Located: NewLocated(loc),

		ParamsType: paramsType,
		ReturnType: returnType,
	}
}
