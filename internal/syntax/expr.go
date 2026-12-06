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

func (e expr) ID() ExprID {
	return e.id
}

func (e expr) anExpr() {}

func (id ExprID) String() string {
	return fmt.Sprintf("EXPR:%v", int(id))
}

////////////////////////////////////////////////////////////////////////////////

func newExpr(id ExprID, loc Location) expr {
	return expr{
		Located: NewLocated(loc),
		id:      id,
	}
}

func (e LiteralExpr) Value() any {
	return e.Literal.LiteralValue
}

func NewUnaryExpr(id ExprID, operator Token, operand Expr, loc Location) UnaryExpr {
	return UnaryExpr{
		expr: newExpr(id, loc),

		Operator: operator,
		Operand:  operand,
	}
}

func NewBinaryExpr(
	id ExprID,
	operator Token,
	left Expr,
	right Expr,
	loc Location,
) BinaryExpr {
	return BinaryExpr{
		expr: newExpr(id, loc),

		Operator: operator,
		Left:     left,
		Right:    right,
	}
}

func NewGroupingExpr(id ExprID, inner Expr, loc Location) GroupingExpr {
	return GroupingExpr{
		expr: newExpr(id, loc),

		Inner: inner,
	}
}

func NewLiteralExpr(id ExprID, literal Token) (expr LiteralExpr) {
	expr.expr = newExpr(id, literal.Location())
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

func NewVarExpr(id ExprID, name Token) VarExpr {
	return VarExpr{
		expr: newExpr(id, name.Location()),

		Name: name,
	}
}

func NewFuncExpr(
	id ExprID,
	name *Token,
	parameters []Parameter,
	returnType TypeExpr,
	body []Stmt,
	loc Location,
) FuncExpr {
	return FuncExpr{
		expr: newExpr(id, loc),

		Name:       name,
		Parameters: parameters,
		ReturnType: returnType,
		Body:       body,
	}
}

func NewCallExpr(id ExprID, callee Expr, arguments []Expr) CallExpr {
	return CallExpr{
		expr: newExpr(id, callee.Location()),

		Callee:    callee,
		Arguments: arguments,
	}
}
