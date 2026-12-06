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

	Name        Token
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

func newStmt(id StmtID, loc Location) stmt {
	return stmt{
		Located: NewLocated(loc),
		id:      id,
	}
}

func NewExprStmt(id StmtID, expr Expr) ExprStmt {
	return ExprStmt{
		stmt: newStmt(id, expr.Location()),

		Expr: expr,
	}
}

func NewPrintStmt(id StmtID, expr Expr, loc Location) PrintStmt {
	return PrintStmt{
		stmt: newStmt(id, loc),

		Expr: expr,
	}
}

func NewVarStmt(
	id StmtID,
	name Token,
	valueType TypeExpr,
	initializer Expr,
	loc Location,
) VarStmt {
	return VarStmt{
		stmt: newStmt(id, loc),

		Name:        name,
		Type:        valueType,
		Initializer: initializer,
	}
}

func NewAssignStmt(id StmtID, name Token, value Expr) AssignStmt {
	return AssignStmt{
		stmt: newStmt(id, name.Location()),

		Name:  name,
		Value: value,
	}
}

func NewBlockStmt(id StmtID, stmts []Stmt, loc Location) BlockStmt {
	return BlockStmt{
		stmt: newStmt(id, loc),

		Stmts: stmts,
	}
}

func NewIfStmt(
	id StmtID,
	condition Expr,
	thenBranch []Stmt,
	elseBranch []Stmt,
	loc Location,
) IfStmt {
	return IfStmt{
		stmt: newStmt(id, loc),

		Condition:  condition,
		ThenBranch: thenBranch,
		ElseBranch: elseBranch,
	}
}

func NewWhileStmt(id StmtID, condition Expr, block []Stmt, loc Location) WhileStmt {
	return WhileStmt{
		stmt: newStmt(id, loc),

		Condition: condition,
		Block:     block,
	}
}

func NewReturnStmtAt(id StmtID, value Expr, loc Location) ReturnStmt {
	return ReturnStmt{
		stmt: newStmt(id, loc),

		Value: value,
	}
}

func NewBreakStmt(id StmtID, loc Location) BreakStmt {
	return BreakStmt{
		stmt: newStmt(id, loc),
	}
}

func NewContinueStmt(id StmtID, loc Location) ContinueStmt {
	return ContinueStmt{
		stmt: newStmt(id, loc),
	}
}

func NewForNumStmt(
	id StmtID,
	varName Token,
	start Expr,
	limit Expr,
	step Expr,
	block []Stmt,
	loc Location,
) ForNumStmt {
	return ForNumStmt{
		stmt: newStmt(id, loc),

		Var:   varName,
		Start: start,
		Limit: limit,
		Step:  step,
		Block: block,
	}
}

func NewTypeStmt(id StmtID, name Token, value TypeExpr, loc Location) TypeStmt {
	return TypeStmt{
		stmt: newStmt(id, loc),

		Name:  name,
		Value: value,
	}
}
