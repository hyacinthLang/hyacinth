package ast

type ListType struct {
	LBracket int
	Elem     Expr
}

func (x *ListType) Pos() int {
	return x.LBracket
}

func (x *ListType) exprNode() {}

type ArrayType struct {
	LBracket int
	Len      Expr
	Elem     Expr
}

func (x *ArrayType) Pos() int {
	return x.LBracket
}

func (x *ArrayType) exprNode() {}

type OptionalType struct {
	Question int
	Elem     Expr
}

func (x *OptionalType) Pos() int {
	return x.Question
}

func (x *OptionalType) exprNode() {}

type ErrorType struct {
	Set   Expr
	Caret int
	Elem  Expr
}

func (x *ErrorType) Pos() int {
	if x.Set != nil {
		p := x.Set.Pos()
		if p != NoTok {
			return p
		}
	}
	return x.Caret
}

func (x *ErrorType) exprNode() {}

type FnType struct {
	Fn     int
	Params []*Param
	Result Expr
}

func (x *FnType) Pos() int {
	return x.Fn
}

func (x *FnType) exprNode() {}

type QualType struct {
	Kind QualKind
	Kw   int
	Elem Expr
}

func (x *QualType) Pos() int {
	return x.Kw
}

func (x *QualType) exprNode() {}

type PtrType struct {
	Star int
	Mut  bool
	Elem Expr
}

func (x *PtrType) Pos() int {
	return x.Star
}

func (x *PtrType) exprNode() {}
