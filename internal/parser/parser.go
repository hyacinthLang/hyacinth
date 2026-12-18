package parser

import (
	"fmt"

	"github.com/jerr3n/hyacinth/internal/ast"
	"github.com/jerr3n/hyacinth/internal/lexer"
	"github.com/jerr3n/hyacinth/internal/util"
)

type parser struct {
	Result lexer.Result
	Pos    int
	Errors []util.Error
	// expression level
	exprLev       int
	noBareClosure bool
}

//func Parse(res lexer.Result) (*ast.File, []util.Error) {
//	p := &parser{
//		Result: res,
//	}

func (p *parser) text(i int) string {
	t := p.Result.Tokens[i]
	return string(p.Result.Src[t.Start:t.End])
}

func (p *parser) peek(n int) lexer.Kind {
	x := p.Pos + n
	y := len(p.Result.Tokens)
	if x >= y {
		return p.Result.Tokens[y-1].Kind
	}
	return p.Result.Tokens[x].Kind
}

func (p *parser) atWord(s string) bool {
	return p.at(lexer.Ident) && p.text(p.Pos) == s
}

func (p *parser) stopsAtNewline() bool {
	return p.newlineBefore() && p.exprLev <= 0
}

// can this token begin an operand
func (p *parser) canStartExpr() bool {
	switch p.cur() {
	case lexer.RParen, lexer.RBracket, lexer.RBrace, lexer.Comma, lexer.Colon, lexer.FatArrow, lexer.EOF, lexer.AddEqual, lexer.SubtractEqual, lexer.MultiplyEqual, lexer.DivideEqual, lexer.ModuloEqual, lexer.ShiftLeftEqual, lexer.ShiftRightEqual, lexer.AndEqual, lexer.PipeEqual, lexer.CaretEqual, lexer.Add, lexer.Divide, lexer.Modulo, lexer.ShiftLeft, lexer.ShiftRight, lexer.AndAnd, lexer.OrOr, lexer.QuestionQuestion, lexer.QuestionDot, lexer.Pipe, lexer.DotDotDot, lexer.Equal, lexer.EqualEqual, lexer.NotEqual, lexer.Lt, lexer.Gt, lexer.LtEqual, lexer.GtEqual:
		return false
	case lexer.LBrace:
		if p.exprLev < 0 {
			return false
		}
		return true
	default:
		return true
	}
}

func (p *parser) findClose(i int) int {
	depth := 0
	for ; ; i++ {
		switch p.Result.Tokens[i].Kind {
		case lexer.LParen, lexer.LBrace, lexer.LBracket:
			depth++
		case lexer.RParen, lexer.RBrace, lexer.RBracket:
			depth--
			if depth == 0 {
				return i
			}
		case lexer.EOF:
			return i
		default:
		}
	}
}

func (p *parser) skipBalanced() int {
	o := p.Pos
	c := p.findClose(p.Pos)
	p.Pos = c
	if p.at(lexer.EOF) {
		p.errorAt(o, "ran out of tokens")
		return ast.NoTok
	}
	return p.advance()
}

func (p *parser) isClosureAhead() bool {
	c := p.findClose(p.Pos)
	if p.Result.Tokens[c].Kind == lexer.EOF {
		return false
	}
	return p.Result.Tokens[c+1].Kind == lexer.FatArrow
}

func (p *parser) precOf(k lexer.Kind) int {
	switch k {
	case lexer.LeftArrow:
		return 1
	case lexer.OrOr:
		return 2
	case lexer.AndAnd:
		return 3
	case lexer.EqualEqual, lexer.NotEqual, lexer.Lt, lexer.Gt, lexer.LtEqual, lexer.GtEqual:
		return 4
	case lexer.QuestionQuestion:
		return 5
	case lexer.DotDot, lexer.DotDotEqual:
		return 6
	case lexer.Add, lexer.Subtract, lexer.Pipe, lexer.Caret:
		return 7
	case lexer.Star, lexer.Divide, lexer.Modulo, lexer.And, lexer.ShiftLeft, lexer.ShiftRight:
		return 8
	default:
		return 0

	}
}

func (p *parser) parseList(open lexer.Kind, cl lexer.Kind, ea func()) (openIndex int, closeIndex int) {
	openIndex = p.expect(open)
	r := p.noBareClosure
	p.noBareClosure = false
	p.exprLev++
	defer func() {
		p.exprLev--
		p.noBareClosure = r
	}()
	for !p.at(cl) && !p.at(lexer.EOF) {
		x := p.Pos
		ea()
		if p.Pos == x && (!p.at(lexer.Comma) && !p.at(cl)) { // if position didnt move & cur tok isnt comma or close handle, element failed, ea() should handle that
			p.advance()
		}
		if p.accept(lexer.Comma) == ast.NoTok {
			break
		}
	}
	closeIndex = p.expect(cl)
	return
}

func (p *parser) cur() lexer.Kind {
	return p.Result.Tokens[p.Pos].Kind
}

func (p *parser) at(x lexer.Kind) bool {
	y := p.cur()
	return x == y
}

func (p *parser) advance() int {
	pos := p.Pos
	if !p.at(lexer.EOF) {
		p.Pos++
	}
	return pos
}

func (p *parser) errorAt(index int, format string, a ...any) {
	p.Errors = append(p.Errors, util.Error{
		Pos: p.Result.Tokens[index].Start,
		Msg: fmt.Sprintf(format, a...),
	})
}

func (p *parser) accept(x lexer.Kind) int {
	if p.at(x) {
		return p.advance()
	}
	return ast.NoTok
}

func (p *parser) expect(x lexer.Kind) int {
	if p.at(x) {
		return p.advance()
	}
	c := p.Result.Tokens[p.Pos]
	p.errorAt(p.Pos, "expected %s, got %q", x, p.Result.Src[c.Start:c.End])
	return ast.NoTok
}

func (p *parser) newlineBefore() bool {
	cur := p.Result.Tokens[p.Pos]
	return cur.Flags&lexer.NewlineBefore != 0
}

func (p *parser) isDeclStart(kind lexer.Kind) bool {
	switch kind {
	case lexer.Fn, lexer.Const, lexer.Struct, lexer.Enum, lexer.Interface, lexer.Type, lexer.Error, lexer.Test, lexer.Bench, lexer.Pub, lexer.At:
		return true
	default:
		return false
	}
}

func (p *parser) sync() {
	p.advance()
	for !p.at(lexer.EOF) {
		if p.newlineBefore() && p.isDeclStart(p.cur()) {
			return
		}
		p.advance()
	}
}

//func (p *parser) parseFile() *ast.File {
//	f := &ast.File{}
//	f.PkgTok = p.expect(lexer.Pkg)
//	f.Name = p.expect(lexer.Ident)
//	if p.at(lexer.Import) {
//		f.Imports = p.parseImports()
//	}
//}

//func (p *parser) parseAttr() *ast.Attr {
//	at := p.advance()
//	name := p.expect(lexer.Ident)
//	if name == ast.NoTok {
//		return &ast.Attr{
//			Name: &ast.Bad{
//				Tok: p.Pos,
//			},
//			At: at,
//		}
//	}
//	var expr ast.Expr = &ast.Ident{Tok: name}
//	for p.at(lexer.Dot) {
//		p.advance()
//		sel := p.expect(lexer.Ident)
//		expr = &ast.Selector{
//			X:    expr,
//			Name: sel,
//		}
//	}
//	var args []ast.Expr
//	if p.at(lexer.LParen) && !p.newlineBefore() {
//		p.advance()
//		for !p.at(lexer.EOF) && !p.at(lexer.RParen) {
//			x := p.parseExpr()
//			args = append(args, x)
//			p.accept(lexer.Comma)
//		}
//		p.expect(lexer.RParen)
//	}
//	return &ast.Attr{
//		At:   at,
//		Name: expr,
//		Args: args,
//	}
//}

func (p *parser) parseImports() []*ast.Import {
	p.advance()
	p.expect(lexer.LParen)
	res := []*ast.Import{}
	for !p.at(lexer.RParen) && !p.at(lexer.EOF) {
		alias := p.accept(lexer.Ident)
		path := p.expect(lexer.Str)
		if path == ast.NoTok {
			p.advance()
		}
		res = append(res, &ast.Import{
			Alias: alias,
			Path:  path,
			Attrs: nil,
		})
	}
	p.expect(lexer.RParen)
	return res
}

func isTypeLike(x ast.Expr) bool {
	switch x.(type) {
	case *ast.Ident, *ast.Selector, *ast.Index, *ast.DotName, *ast.ListType, *ast.ArrayType:
		return true
	default:
		return false
	}
}

func (p *parser) parseBlock() *ast.Block {
	if !p.at(lexer.LBrace) {
		p.errorAt(p.Pos, "expected {, got %q", p.text(p.Pos))
		return &ast.Block{
			LBrace: ast.NoTok,
			RBrace: ast.NoTok,
		}
	}
	lb := p.Pos
	rb := p.skipBalanced()
	p.errorAt(lb, "blocks are not supported yet")
	return &ast.Block{
		LBrace: lb,
		RBrace: rb,
	}
}

func (p *parser) parseType() ast.Expr {
	c := p.cur()
	switch c {
	case lexer.Star:
		star := p.advance()
		mut := p.accept(lexer.Mut) != ast.NoTok
		return &ast.PtrType{
			Star: star,
			Mut:  mut,
			Elem: p.parseType(),
		}
	case lexer.Shared, lexer.Locked:
		// in a js world i could just do this -> ast.QualKind(int(p.at(lexer.Locked)))
		kind := ast.QualShared
		if c == lexer.Locked {
			kind = ast.QualLocked
		}
		kw := p.advance()
		return &ast.QualType{
			Kind: kind,
			Kw:   kw,
			Elem: p.parseType(),
		}
	case lexer.Question:
		return &ast.OptionalType{
			Question: p.advance(),
			Elem:     p.parseType(),
		}
	case lexer.Caret:
		return &ast.ErrorType{
			Set:   nil,
			Caret: p.advance(),
			Elem:  p.parseType(),
		}
	case lexer.LBracket:
		lb := p.advance()
		if p.accept(lexer.RBracket) != ast.NoTok {
			return &ast.ListType{
				LBracket: lb,
				Elem:     p.parseType(),
			}
		} else if n := p.expect(lexer.Int); n != ast.NoTok {
			p.expect(lexer.RBracket)
			return &ast.ArrayType{
				LBracket: lb,
				Len:      &ast.Literal{Tok: n},
				Elem:     p.parseType(),
			}
		}
		return &ast.Bad{
			Tok: lb,
		}
	case lexer.LParen:
		elems := []ast.Expr{}
		lp, rp := p.parseList(lexer.LParen, lexer.RParen, func() {
			elems = append(elems, p.parseType())
		})
		return &ast.Tuple{
			LParen: lp,
			Elems:  elems,
			RParen: rp,
		}
	case lexer.Ident:
		var t ast.Expr = &ast.Ident{Tok: p.advance()}
		for {
			if p.at(lexer.Dot) && p.peek(1) == lexer.Ident {
				p.advance()
				t = &ast.Selector{X: t, Name: p.advance()}
			} else if p.at(lexer.LBracket) && !p.newlineBefore() {
				var args []ast.Expr
				lb, rb := p.parseList(lexer.LBracket, lexer.RBracket, func() {
					args = append(args, p.parseType())
				})
				t = &ast.Index{
					X:        t,
					LBracket: lb,
					Indices:  args,
					RBracket: rb,
				}
			} else if p.at(lexer.Caret) && !p.newlineBefore() {
				caret := p.advance()
				return &ast.ErrorType{
					Set:   t,
					Caret: caret,
					Elem:  p.parseType(),
				}
			} else {
				return t
			}
		}
	default:
		p.errorAt(p.Pos, "expected a type, got %q", p.text(p.Pos))
		return &ast.Bad{Tok: p.Pos}
	}
}

func canStartType(x lexer.Kind) {
	switch x {
	case lexer.Ident, lexer.LBracket, lexer.LParen, lexer.Question, lexer.Caret, lexer.Star, lexer.Shared, lexer.Locked, lexer.Fn:
	}
}
