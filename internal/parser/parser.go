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
	exprLev int
}

//func Parse(res lexer.Result) (*ast.File, []util.Error) {
//	p := &parser{
//		Result: res,
//	}
//}

func (p *parser) parseList(open lexer.Kind, cl lexer.Kind, ea func()) (openIndex int, closeIndex int) {
	openIndex = p.expect(open)
	p.exprLev++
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
	p.exprLev--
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

func (p *parser) parseFile() *ast.File {
	f := &ast.File{}
	f.PkgTok = p.expect(lexer.Pkg)
	f.Name = p.expect(lexer.Ident)
	if p.at(lexer.Import) {
		f.Imports = p.parseImports()
	}
}

func (p *parser) parseAttr() *ast.Attr {
	at := p.advance()
	name := p.expect(lexer.Ident)
	if name == ast.NoTok {
		return &ast.Attr{
			Name: &ast.Bad{
				Tok: p.Pos,
			},
			At: at,
		}
	}
	var expr ast.Expr = &ast.Ident{Tok: name}
	for p.at(lexer.Dot) {
		p.advance()
		sel := p.expect(lexer.Ident)
		expr = &ast.Selector{
			X:    expr,
			Name: sel,
		}
	}
	var args []ast.Expr
	if p.at(lexer.LParen) && !p.newlineBefore() {
		p.advance()
		for !p.at(lexer.EOF) && !p.at(lexer.RParen) {
			x := p.parseExpr()
			args = append(args, x)
			p.accept(lexer.Comma)
		}
		p.expect(lexer.RParen)
	}
	return &ast.Attr{
		At:   at,
		Name: expr,
		Args: args,
	}
}

func (p *parser) parseImports() []*ast.Import {
	p.advance()
	p.expect(lexer.LParen)
	res := []*ast.Import{}
	for !p.at(lexer.RParen) || !p.at(lexer.EOF) {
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
