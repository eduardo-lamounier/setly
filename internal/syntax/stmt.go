package syntax

import "fmt"

type StmtID int

type Stmt interface {
	aStmt()

	ID() StmtID

	Locatable
}

type stmt struct {
	Located

	id StmtID
}

type ExprStmt struct {
	stmt

	Expr Expr
}

type PrintStmt struct {
	stmt

	Expr Expr
}

type VarStmt struct {
	stmt

	Pat         Pattern
	Type        TypeExpr
	Initializer Expr
}

type AssignStmt struct {
	stmt

	Name  Token
	Value Expr
}

type BlockStmt struct {
	stmt

	Stmts []Stmt
}

type IfStmt struct {
	stmt

	Condition  Expr
	ThenBranch []Stmt
	ElseBranch []Stmt
}

type WhileStmt struct {
	stmt

	Condition Expr
	Block     []Stmt
}

type ForNumStmt struct {
	stmt

	Var   Token
	Start Expr
	Limit Expr
	Step  Expr
	Block []Stmt
}

type ReturnStmt struct {
	stmt

	Value Expr
}

type BreakStmt struct {
	stmt
}

type ContinueStmt struct {
	stmt
}

type TupleSetStmt struct {
	stmt

	Tuple Expr
	Idx   Token
	Value Expr
}

func newStmtID() StmtID {
	currNodeID++
	return StmtID(currNodeID)
}

func (s stmt) ID() StmtID {
	return s.id
}

func (id StmtID) String() string {
	return fmt.Sprintf("STMT:%v", int(id))
}

type TypeStmt struct {
	stmt

	Name  Token
	Value TypeExpr
}

func (s stmt) aStmt() {}

////////////////////////////////////////////////////////////////////////////////

func newStmt(loc Location) stmt {
	return stmt{
		Located: NewLocated(loc),
		id:      newStmtID(),
	}
}

func NewExprStmt(expr Expr) ExprStmt {
	return ExprStmt{
		stmt: newStmt(expr.Location()),

		Expr: expr,
	}
}

func NewPrintStmt(expr Expr, loc Location) PrintStmt {
	return PrintStmt{
		stmt: newStmt(loc),

		Expr: expr,
	}
}

func NewVarStmt(
	pat Pattern,
	valueType TypeExpr,
	initializer Expr,
	loc Location,
) VarStmt {
	return VarStmt{
		stmt: newStmt(loc),

		Pat:         pat,
		Type:        valueType,
		Initializer: initializer,
	}
}

func NewAssignStmt(name Token, value Expr) AssignStmt {
	return AssignStmt{
		stmt: newStmt(name.Location()),

		Name:  name,
		Value: value,
	}
}

func NewBlockStmt(stmts []Stmt, loc Location) BlockStmt {
	return BlockStmt{
		stmt: newStmt(loc),

		Stmts: stmts,
	}
}

func NewIfStmt(
	condition Expr,
	thenBranch []Stmt,
	elseBranch []Stmt,
	loc Location,
) IfStmt {
	return IfStmt{
		stmt: newStmt(loc),

		Condition:  condition,
		ThenBranch: thenBranch,
		ElseBranch: elseBranch,
	}
}

func NewWhileStmt(condition Expr, block []Stmt, loc Location) WhileStmt {
	return WhileStmt{
		stmt: newStmt(loc),

		Condition: condition,
		Block:     block,
	}
}

func NewReturnStmtAt(value Expr, loc Location) ReturnStmt {
	return ReturnStmt{
		stmt: newStmt(loc),

		Value: value,
	}
}

func NewBreakStmt(loc Location) BreakStmt {
	return BreakStmt{
		stmt: newStmt(loc),
	}
}

func NewContinueStmt(loc Location) ContinueStmt {
	return ContinueStmt{
		stmt: newStmt(loc),
	}
}

func NewForNumStmt(
	varName Token,
	start Expr,
	limit Expr,
	step Expr,
	block []Stmt,
	loc Location,
) ForNumStmt {
	return ForNumStmt{
		stmt: newStmt(loc),

		Var:   varName,
		Start: start,
		Limit: limit,
		Step:  step,
		Block: block,
	}
}

func NewTypeStmt(name Token, value TypeExpr, loc Location) TypeStmt {
	return TypeStmt{
		stmt: newStmt(loc),

		Name:  name,
		Value: value,
	}
}

func NewTupleSetStmt(tuple Expr, idx Token, value Expr) TupleSetStmt {
	return TupleSetStmt{
		stmt: newStmt(tuple.Location()),

		Tuple: tuple,
		Idx:   idx,
		Value: value,
	}
}
