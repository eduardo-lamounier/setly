package syntax

import "fmt"

type ExprID int

type Expr interface {
	anExpr()

	ID() ExprID

	Locatable
}

type expr struct {
	Located

	id ExprID
}

type UnaryExpr struct {
	expr

	Operator Token
	Operand  Expr
}

type BinaryExpr struct {
	expr

	Operator Token
	Left     Expr
	Right    Expr
}

type GroupingExpr struct {
	expr

	Inner Expr
}

type LiteralExpr struct {
	expr

	Literal Token
}

type VarExpr struct {
	expr

	Name Token
}

type FuncExpr struct {
	expr

	Name       *Token
	Parameters []Parameter
	ReturnType TypeExpr
	Body       []Stmt
}

type CallExpr struct {
	expr

	Callee    Expr
	Arguments []Expr
}

type TypeAssertExpr struct {
	expr

	Value Expr
	Type  TypeExpr
}

type TypeCheckExpr struct {
	expr

	Value Expr
	Type  TypeExpr
}

type TupleExpr struct {
	expr

	Exprs []Expr
}

type TupleIdxExpr struct {
	expr

	Tuple Expr
	Idx   Token
}

type ListExpr struct {
	expr

	Exprs []Expr
}

type ListIdxExpr struct {
	expr

	List Expr
	Idx  Expr
}

type ListSliceExpr struct {
	expr

	List  Expr
	Left  Expr
	Right Expr
}

func newExprID() ExprID {
	currNodeID++
	return ExprID(currNodeID)
}

func (e expr) ID() ExprID {
	return e.id
}

func (e expr) anExpr() {}

func (id ExprID) String() string {
	return fmt.Sprintf("EXPR:%v", int(id))
}

////////////////////////////////////////////////////////////////////////////////

func newExpr(loc Location) expr {
	return expr{
		Located: NewLocated(loc),
		id:      newExprID(),
	}
}

func (e LiteralExpr) Value() any {
	return e.Literal.LiteralValue
}

func NewUnaryExpr(operator Token, operand Expr, loc Location) UnaryExpr {
	return UnaryExpr{
		expr: newExpr(loc),

		Operator: operator,
		Operand:  operand,
	}
}

func NewBinaryExpr(
	operator Token,
	left Expr,
	right Expr,
	loc Location,
) BinaryExpr {
	return BinaryExpr{
		expr: newExpr(loc),

		Operator: operator,
		Left:     left,
		Right:    right,
	}
}

func NewGroupingExpr(inner Expr, loc Location) GroupingExpr {
	return GroupingExpr{
		expr: newExpr(loc),

		Inner: inner,
	}
}

func NewLiteralExpr(literal Token) (expr LiteralExpr) {
	expr.expr = newExpr(literal.Location())
	newLiteral := literal

	switch literal.Kind {
	case TokenString, TokenNumber:
	case TokenNil:
		newLiteral.LiteralValue = nil
	case TokenFalse:
		newLiteral.LiteralValue = false
	case TokenTrue:
		newLiteral.LiteralValue = true
	default:
		panic(fmt.Sprint("Non-literal token ", literal, " passed to the constructor of LiteralExpr."))
	}

	expr.Literal = newLiteral
	return
}

func NewVarExpr(name Token) VarExpr {
	return VarExpr{
		expr: newExpr(name.Location()),

		Name: name,
	}
}

func NewFuncExpr(
	name *Token,
	parameters []Parameter,
	returnType TypeExpr,
	body []Stmt,
	loc Location,
) FuncExpr {
	return FuncExpr{
		expr: newExpr(loc),

		Name:       name,
		Parameters: parameters,
		ReturnType: returnType,
		Body:       body,
	}
}

func NewCallExpr(callee Expr, arguments []Expr) CallExpr {
	return CallExpr{
		expr: newExpr(callee.Location()),

		Callee:    callee,
		Arguments: arguments,
	}
}

func NewTypeAssertExpr(value Expr, typ TypeExpr) TypeAssertExpr {
	return TypeAssertExpr{
		expr: newExpr(value.Location()),

		Value: value,
		Type:  typ,
	}
}

func NewTypeCheckExpr(value Expr, typ TypeExpr) TypeCheckExpr {
	return TypeCheckExpr{
		expr: newExpr(value.Location()),

		Value: value,
		Type:  typ,
	}
}

func NewTupleExpr(exprs []Expr, loc Location) TupleExpr {
	return TupleExpr{
		expr: newExpr(loc),

		Exprs: exprs,
	}
}

func NewTupleIdxExpr(tuple Expr, idx Token) TupleIdxExpr {
	return TupleIdxExpr{
		expr: newExpr(tuple.Location()),

		Tuple: tuple,
		Idx:   idx,
	}
}

func NewListExpr(exprs []Expr, loc Location) ListExpr {
	return ListExpr{
		expr: newExpr(loc),

		Exprs: exprs,
	}
}

func NewListIdxExpr(list Expr, idx Expr) ListIdxExpr {
	return ListIdxExpr{
		expr: newExpr(list.Location()),

		List: list,
		Idx:  idx,
	}
}

func NewListSliceExpr(list Expr, left Expr, right Expr) ListSliceExpr {
	return ListSliceExpr{
		expr: newExpr(list.Location()),

		List:  list,
		Left:  left,
		Right: right,
	}
}
