package ast

import "github.com/jerr3n/hyacinth/internal/lexer"

// Block -> {...}
type Block struct {
	LBrace int
	Stmts  []Stmt
	RBrace int
}

func (b *Block) Pos() int {
	return b.LBrace
}

func (b *Block) stmtNode() {}

func (b *Block) exprNode() {}

func (b *Block) elseNode() {}

type ExprStmt struct {
	X Expr
}

func (x *ExprStmt) Pos() int {
	return x.X.Pos()
}

func (x *ExprStmt) stmtNode() {}

type Return struct {
	ReturnTok int
	Value     Expr
}

func (r *Return) Pos() int {
	return r.ReturnTok
}

func (r *Return) stmtNode() {}
func (r *Return) exprNode() {}

type LockItem struct {
	X    Expr
	As   int
	Mut  bool
	Name int
}

func (x *LockItem) Pos() int { return x.X.Pos() }

type VariableStmt struct {
	Tok   int
	Mut   bool
	Pat   Pat
	Type  Expr
	Value Expr
}

func (x *VariableStmt) Pos() int {
	return x.Tok
}

func (x *VariableStmt) stmtNode() {}

type Assign struct {
	Target Expr
	Op     lexer.Kind
	OpTok  int
	Value  Expr
}

func (x *Assign) Pos() int {
	return x.Target.Pos()
}

func (x *Assign) stmtNode() {}

type Break struct {
	Tok   int
	Label int
}

func (x *Break) Pos() int {
	return x.Tok
}

func (x *Break) stmtNode() {}
func (x *Break) exprNode() {}

type Continue struct {
	Tok   int
	Label int
}

func (x *Continue) Pos() int {
	return x.Tok
}
func (x *Continue) exprNode() {}

func (x *Continue) stmtNode() {}

type Throw struct {
	Tok   int
	Value Expr
}

func (x *Throw) Pos() int {
	return x.Tok
}

func (x *Throw) stmtNode() {}
func (x *Throw) exprNode() {}

type Yield struct {
	Tok   int
	Value Expr
}

func (x *Yield) Pos() int {
	return x.Tok
}

func (x *Yield) stmtNode() {}

type Defer struct {
	Tok  int
	Stmt Stmt
}

func (x *Defer) Pos() int {
	return x.Tok
}

func (x *Defer) stmtNode() {}

type Assert struct {
	Tok  int
	Cond Expr
}

func (x *Assert) Pos() int {
	return x.Tok
}

func (x *Assert) stmtNode() {}

type For struct {
	Label    int
	Comptime bool
	For      int
	Mut      bool
	Index    int
	Value    Pat
	In       int
	Iter     Expr
	Body     *Block
}

func (x *For) Pos() int {
	if x.Label != NoTok {
		return x.Label
	}
	return x.For
}

func (x *For) stmtNode() {}

type While struct {
	Label int
	While int
	Cond  Expr
	Body  *Block
}

func (x *While) Pos() int {
	if x.Label != NoTok {
		return x.Label
	}
	return x.While
}

func (x *While) stmtNode() {}

type Lock struct {
	Tok   int
	Items []*LockItem
	Body  *Block
}

func (x *Lock) Pos() int {
	return x.Tok
}

func (x *Lock) stmtNode() {}

type With struct {
	Tok   int
	Key   Expr
	Value Expr
	Body  *Block
}

func (x *With) Pos() int {
	return x.Tok
}

func (x *With) stmtNode() {}
