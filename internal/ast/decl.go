package ast

type File struct {
	PkgTok  int
	Name    int
	Attrs   []*Attr
	Imports []*Import
	Decls   []Decl
}

func (f *File) Pos() int {
	return f.PkgTok
}

type Import struct {
	Alias int
	Path  int
	Attrs []*Attr
}

func (i *Import) Pos() int {
	if i.Alias != NoTok {
		return i.Alias
	}
	return i.Path
}

type ConstDecl struct {
	Vis      Vis
	ConstTok int
	Name     int
	Type     Expr
	Value    Expr
	Attrs    []*Attr
}

func (c *ConstDecl) Pos() int {
	return c.ConstTok
}

func (c *ConstDecl) declNode() {}

type Param struct {
	Name int
	// Mode either `mut` or `take`
	Mode ParamMode
	// nil for self
	Type     Expr
	Variadic bool
	Default  Expr
}

func (p *Param) Pos() int {
	return p.Name
}

type FnDecl struct {
	Vis        Vis
	FnTok      int
	Name       int
	Params     []*Param
	Attrs      []*Attr
	TypeParams []*TypeParam
	ExprBody   Expr
	Result     Expr
	Body       *Block
}

func (f *FnDecl) Pos() int {
	return f.FnTok
}

func (f *FnDecl) declNode() {}

type TypeParam struct {
	Name  int
	Bound Expr
}

func (x *TypeParam) Pos() int { return x.Name }

type Field struct {
	Vis     Vis
	Attrs   []*Attr
	Name    int
	Type    Expr
	Default Expr
}

func (x *Field) Pos() int { return x.Name }

type Variant struct {
	Name int
	//nil when no data
	Fields []*Field
}

func (x *Variant) Pos() int { return x.Name }

type ErrVariant struct {
	Name   int
	Params []*Param
	Msg    Expr
}

func (x *ErrVariant) Pos() int { return x.Name }

type StructDecl struct {
	Struct     int
	Name       int
	TypeParams []*TypeParam
	Fields     []*Field
	Methods    []*FnDecl
	Vis        Vis
	Attrs      []*Attr
}

func (s *StructDecl) Pos() int {
	return s.Struct
}

func (s *StructDecl) declNode() {}

type EnumDecl struct {
	Enum       int
	Name       int
	TypeParams []*TypeParam
	Variants   []*Variant
	Methods    []*FnDecl
	Vis        Vis
	Attrs      []*Attr
}

func (e *EnumDecl) Pos() int {
	return e.Enum
}

func (e *EnumDecl) declNode() {}

type ErrorDecl struct {
	Error    int
	Name     int
	Variants []*ErrVariant
	Methods  []*FnDecl
	Vis      Vis
	Attrs    []*Attr
}

func (e *ErrorDecl) Pos() int {
	return e.Error
}

func (e *ErrorDecl) declNode() {}

type InterfaceDecl struct {
	Interface  int
	Name       int
	TypeParams []*TypeParam
	Methods    []*FnDecl
	Vis        Vis
	Attrs      []*Attr
}

func (i *InterfaceDecl) Pos() int {
	return i.Interface
}

func (i *InterfaceDecl) declNode() {}

type TypeDecl struct {
	Type       int
	Name       int
	TypeParams []*TypeParam
	Base       Expr
	Range      Expr
	Methods    []*FnDecl
	Vis        Vis
	Attrs      []*Attr
}

func (t *TypeDecl) Pos() int {
	return t.Type
}

func (t *TypeDecl) declNode() {}

type AttrDecl struct {
	Attr    int
	Name    int
	Params  []*Param
	Targets []int
	Vis     Vis
	Attrs   []*Attr
}

func (a *AttrDecl) Pos() int {
	return a.Attr
}

func (a *AttrDecl) declNode() {}

type TestDecl struct {
	Test int
	Name int
	Body *Block
}

func (t *TestDecl) Pos() int {
	return t.Test
}

func (t *TestDecl) declNode() {}

type BenchDecl struct {
	Bench int
	Name  int
	Param int
	Body  *Block
}

func (b *BenchDecl) Pos() int {
	return b.Bench
}

func (b *BenchDecl) declNode() {}
