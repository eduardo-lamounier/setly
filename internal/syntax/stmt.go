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

type LetStmt struct {
	stmt

	Pat         Pattern
	Type        TypeExpr
	Initializer Expr
}

type AssignStmt struct {
	stmt

	LValue Expr
	RValue Expr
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

	Pat   Pattern
	Start Expr
	Limit Expr
	Step  Expr
	Block []Stmt
}

type ForListStmt struct {
	stmt

	IndexPat Pattern
	ValuePat Pattern
	List     Expr
	Block    []Stmt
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

func NewLetStmt(
	pat Pattern,
	valueType TypeExpr,
	initializer Expr,
	loc Location,
) LetStmt {
	return LetStmt{
		stmt: newStmt(loc),

		Pat:         pat,
		Type:        valueType,
		Initializer: initializer,
	}
}

func NewAssignStmt(lvalue Expr, rvalue Expr) AssignStmt {
	return AssignStmt{
		stmt: newStmt(lvalue.Location()),

		LValue: lvalue,
		RValue: rvalue,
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
	pat Pattern,
	start Expr,
	limit Expr,
	step Expr,
	block []Stmt,
	loc Location,
) ForNumStmt {
	return ForNumStmt{
		stmt: newStmt(loc),

		Pat:   pat,
		Start: start,
		Limit: limit,
		Step:  step,
		Block: block,
	}
}

func NewForListStmt(
	indexPat Pattern,
	valuePat Pattern,
	list Expr,
	block []Stmt,
	loc Location,
) ForListStmt {
	return ForListStmt{
		stmt: newStmt(loc),

		IndexPat: indexPat, ValuePat: valuePat,
		List:  list,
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
