package parser

import (
	"fmt"

	"github.com/orilang/gori/ast"
	"github.com/orilang/gori/token"
)

// parseStructType returns parsed struct
func (p *Parser) parseStructDecl() ast.Decl {
	kwt := p.expect(token.KWType, "expected 'type'")
	kwi := p.expectValidIdent(token.Ident, true, "expected 'ident'")
	kws := p.expect(token.KWStruct, "expected 'struct'")
	lbrace := p.expect(token.LBrace, "expected '{'")

	st := &ast.StructDecl{
		TypeDecl: kwt,
		Name:     kwi,
		Public:   isPublic(kwi),
		Struct:   kws,
		LBrace:   lbrace,
	}

	for p.kind() != token.RBrace && p.kind() != token.EOF {
		st.Fields = append(st.Fields, p.parseStructTypeField())

		if p.kind() == token.Comment {
			_ = p.next()
		}

		if p.kind() == token.SemiComma {
			_ = p.next()
			continue
		}

		if p.kind() == token.RBrace {
			break
		}

		if p.newlineSincePrev() {
			continue
		}

		p.Errors = append(p.Errors, fmt.Errorf("%d:%d: expected ';' or newline after struct field, got %v %q", p.peek().Line, p.peek().Column, p.peek().Kind, p.peek().Value))

		p.consumeTo(token.RBrace)
	}
	rbrace := p.expect(token.RBrace, "expected '}'")
	st.RBrace = rbrace

	return st
}

// parseStructTypeField is in charge of parsing struct field
func (p *Parser) parseStructTypeField() *ast.FieldDecl {
	kw := p.expectValidIdent(token.Ident, true, "expected 'ident'")
	fd := &ast.FieldDecl{
		Name:   kw,
		Public: isPublic(kw),
	}
	tok := p.peek()

	if !token.IsStructFieldTypes(tok.Kind) {
		fd.Type = &ast.BadType{From: tok, Reason: "unexpected type name"}
		p.Errors = append(p.Errors, fmt.Errorf("%d:%d: unsupported type with %v %q", tok.Line, tok.Column, tok.Kind, tok.Value))
		p.consumeTo(token.EOF)
		return fd
	}

	switch {
	case tok.Value == "[":
		fd.Type = p.parseSliceOrArrayType()

	case token.IsMapType(tok.Kind):
		fd.Type = p.parseMapsHashMapsDecl()

	default:
		x := &ast.NamedType{}
		x.Parts = append(x.Parts, tok)
		fd.Type = x
		_ = p.next()
	}
	fd.RawType = ast.RawType(fd.Type)

	if p.kind() == token.Assign {
		_ = p.expect(token.Assign, "expected '='")

		switch p.peek().Value {
		case "make":
			fd.Default = p.parseMakeExpr()

		case "[":
			fd.Default = p.parseSliceElements()

		default:
			fd.Default = p.parseExpr(LOWEST)
		}

		fd.DefaultRawType = ast.RawType(fd.Default)
	}
	return fd
}

// parseStructExpr returns parsed struct expression
func (p *Parser) parseStructExpr() ast.Expr {
	name := p.expectValidIdent(token.Ident, true, "expected 'ident'")
	lbrace := p.expect(token.LBrace, "expected '{'")

	st := &ast.StructExpr{
		Name:   name,
		LBrace: lbrace,
	}

	for p.kind() != token.RBrace && p.kind() != token.EOF {
		st.Fields = append(st.Fields, p.parseStructFieldExpr())

		if p.kind() == token.Comment || p.kind() == token.Comma {
			_ = p.next()
		}
	}

	rbrace := p.expect(token.RBrace, "expected '}'")
	st.RBrace = rbrace

	return st
}

// parseStructFieldExpr is in charge of parsing struct field
func (p *Parser) parseStructFieldExpr() ast.StructFieldExpr {
	name := p.expectValidIdent(token.Ident, true, "expected 'iiident'")
	sf := ast.StructFieldExpr{
		Key: name,
	}
	_ = p.expect(token.Colon, "expected ':'")
	if p.kind() == token.Ident && p.kindNext(p.position+1) == token.LBrace {
		sf.Value = p.parseStructExpr()
		return sf
	}

	tok := p.peek()

	if !token.IsStructExprFieldTypes(tok.Kind) {
		p.Errors = append(p.Errors, fmt.Errorf("%d:%d: unsupported type with %#v %q", tok.Line, tok.Column, tok.Kind, tok.Value))
		p.consumeTo(token.EOF)
		return sf
	}

	switch tok.Value {
	case "[":
		sf.Value = p.parseSliceElements()

	default:
		sf.Value = p.parseExpr(LOWEST)
	}

	return sf
}
