package parser

import (
	"testing"

	"github.com/orilang/gori/ast"
	"github.com/orilang/gori/lexer"
	"github.com/stretchr/testify/assert"
)

func TestParser_type_interface_decl(t *testing.T) {
	assert := assert.New(t)

	t.Run("empty_x1", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
   RBrace: "}" @3:21 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("empty_x2", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type Test interface{}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "Test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   Public: true
   LBrace: "{" @3:20 (kind=41)
   RBrace: "}" @3:21 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x1", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X() error
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
   Name: "X" @4:3 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "error" @4:7 (kind=3)
      RawType: "error"
   RBrace: "}" @5:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x2", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{ X() error }
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
   Name: "X" @3:22 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "error" @3:26 (kind=3)
      RawType: "error"
   RBrace: "}" @3:32 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x3", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{ X() error;Y(a int) error}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
   Name: "X" @3:22 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "error" @3:26 (kind=3)
      RawType: "error"
   Name: "Y" @3:32 (kind=3)
   Params
    Param
     Ident: "a" @3:34 (kind=3)
     Type
      NamedType
       Ident: "int" @3:36 (kind=12)
     RawType: "int"
   Results
     Param
      Type
       NamedType
        Ident: "error" @3:41 (kind=3)
      RawType: "error"
   RBrace: "}" @3:46 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x4", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X() error
  Y(a int) error
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
   Name: "X" @4:3 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "error" @4:7 (kind=3)
      RawType: "error"
   Name: "Y" @5:3 (kind=3)
   Params
    Param
     Ident: "a" @5:5 (kind=3)
     Type
      NamedType
       Ident: "int" @5:7 (kind=12)
     RawType: "int"
   Results
     Param
      Type
       NamedType
        Ident: "error" @5:12 (kind=3)
      RawType: "error"
   RBrace: "}" @6:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x5", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X() error
  Y(a int) error // comment
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
   Name: "X" @4:3 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "error" @4:7 (kind=3)
      RawType: "error"
   Name: "Y" @5:3 (kind=3)
   Params
    Param
     Ident: "a" @5:5 (kind=3)
     Type
      NamedType
       Ident: "int" @5:7 (kind=12)
     RawType: "int"
   Results
     Param
      Type
       NamedType
        Ident: "error" @5:12 (kind=3)
      RawType: "error"
   RBrace: "}" @6:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x6", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X()(y int,z int)
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
   Name: "X" @4:3 (kind=3)
   Params
    (none)
   Results
    LParen: "(" @4:6 (kind=39)
     Param
      Ident: "y" @4:7 (kind=3)
      Type
       NamedType
        Ident: "int" @4:9 (kind=12)
      RawType: "int"
     Param
      Ident: "z" @4:13 (kind=3)
      Type
       NamedType
        Ident: "int" @4:15 (kind=12)
      RawType: "int"
    RParen: ")" @4:18 (kind=40)
   RBrace: "}" @5:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x7", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X() error;Y(a int)error // comment
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
   Name: "X" @4:3 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "error" @4:7 (kind=3)
      RawType: "error"
   Name: "Y" @4:13 (kind=3)
   Params
    Param
     Ident: "a" @4:15 (kind=3)
     Type
      NamedType
       Ident: "int" @4:17 (kind=12)
     RawType: "int"
   Results
     Param
      Type
       NamedType
        Ident: "error" @4:21 (kind=3)
      RawType: "error"
   RBrace: "}" @5:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x8", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X()(a, int) // comment
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
   Name: "X" @4:3 (kind=3)
   Params
    (none)
   Results
    LParen: "(" @4:6 (kind=39)
     Param
      Type
       NamedType
        Ident: "a" @4:7 (kind=3)
      RawType: "a"
     Param
      Type
       NamedType
        Ident: "int" @4:10 (kind=12)
      RawType: "int"
    RParen: ")" @4:13 (kind=40)
   RBrace: "}" @5:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x9", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X.Y // comment
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Interface: "interface" @3:11 (kind=28)
   LBrace: "{" @3:20 (kind=41)
    Embeds
     NamedType
      Ident: "X" @4:3 (kind=3)
      Dot: "." @4:4 (kind=48)
      Ident: "Y" @4:5 (kind=3)
   RBrace: "}" @5:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x10", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type A interface {
  X() int
  Y(a int)
  Z(b int) int
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "A" @3:6 (kind=3)
   Interface: "interface" @3:8 (kind=28)
   Public: true
   LBrace: "{" @3:18 (kind=41)
   Name: "X" @4:3 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "int" @4:7 (kind=12)
      RawType: "int"
   Name: "Y" @5:3 (kind=3)
   Params
    Param
     Ident: "a" @5:5 (kind=3)
     Type
      NamedType
       Ident: "int" @5:7 (kind=12)
     RawType: "int"
   Name: "Z" @6:3 (kind=3)
   Params
    Param
     Ident: "b" @6:5 (kind=3)
     Type
      NamedType
       Ident: "int" @6:7 (kind=12)
     RawType: "int"
   Results
     Param
      Type
       NamedType
        Ident: "int" @6:12 (kind=12)
      RawType: "int"
   RBrace: "}" @7:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x11", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type A interface {
  C() []int
  D(a int, b map[string]string) map[string]string
  E(a int, b []int) int
  F(a int) (int, map[string]string)
  G(a int, b int) (a int, b hashmap[string]string)
  E(a int, b int) (float, []int)
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  InterfaceDecl:
   Type: "type" @3:1 (kind=26)
   Name: "A" @3:6 (kind=3)
   Interface: "interface" @3:8 (kind=28)
   Public: true
   LBrace: "{" @3:18 (kind=41)
   Name: "C" @4:3 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       SliceType:
        LBracket: "[" @4:7 (kind=43)
        RBracket: "]" @4:8 (kind=44)
        NamedType
         Ident: "int" @4:9 (kind=12)
      RawType: "[]int"
   Name: "D" @5:3 (kind=3)
   Params
    Param
     Ident: "a" @5:5 (kind=3)
     Type
      NamedType
       Ident: "int" @5:7 (kind=12)
     RawType: "int"
    Param
     Ident: "b" @5:12 (kind=3)
     Type
      MapType:
       Map: "map" @5:14 (kind=79)
       LBracket: "[" @5:17 (kind=43)
       KeyType:
        NamedType
         Ident: "string" @5:18 (kind=24)
       RBracket: "]" @5:24 (kind=44)
       ValueType:
        NamedType
         Ident: "string" @5:25 (kind=24)
     RawType: "map[string]string"
   Results
     Param
      Type
       MapType:
        Map: "map" @5:33 (kind=79)
        LBracket: "[" @5:36 (kind=43)
        KeyType:
         NamedType
          Ident: "string" @5:37 (kind=24)
        RBracket: "]" @5:43 (kind=44)
        ValueType:
         NamedType
          Ident: "string" @5:44 (kind=24)
      RawType: "map[string]string"
   Name: "E" @6:3 (kind=3)
   Params
    Param
     Ident: "a" @6:5 (kind=3)
     Type
      NamedType
       Ident: "int" @6:7 (kind=12)
     RawType: "int"
    Param
     Ident: "b" @6:12 (kind=3)
     Type
      SliceType:
       LBracket: "[" @6:14 (kind=43)
       RBracket: "]" @6:15 (kind=44)
       NamedType
        Ident: "int" @6:16 (kind=12)
     RawType: "[]int"
   Results
     Param
      Type
       NamedType
        Ident: "int" @6:21 (kind=12)
      RawType: "int"
   Name: "F" @7:3 (kind=3)
   Params
    Param
     Ident: "a" @7:5 (kind=3)
     Type
      NamedType
       Ident: "int" @7:7 (kind=12)
     RawType: "int"
   Results
    LParen: "(" @7:12 (kind=39)
     Param
      Type
       NamedType
        Ident: "int" @7:13 (kind=12)
      RawType: "int"
     Param
      Type
       MapType:
        Map: "map" @7:18 (kind=79)
        LBracket: "[" @7:21 (kind=43)
        KeyType:
         NamedType
          Ident: "string" @7:22 (kind=24)
        RBracket: "]" @7:28 (kind=44)
        ValueType:
         NamedType
          Ident: "string" @7:29 (kind=24)
      RawType: "map[string]string"
    RParen: ")" @7:35 (kind=40)
   Name: "G" @8:3 (kind=3)
   Params
    Param
     Ident: "a" @8:5 (kind=3)
     Type
      NamedType
       Ident: "int" @8:7 (kind=12)
     RawType: "int"
    Param
     Ident: "b" @8:12 (kind=3)
     Type
      NamedType
       Ident: "int" @8:14 (kind=12)
     RawType: "int"
   Results
    LParen: "(" @8:19 (kind=39)
     Param
      Ident: "a" @8:20 (kind=3)
      Type
       NamedType
        Ident: "int" @8:22 (kind=12)
      RawType: "int"
     Param
      Ident: "b" @8:27 (kind=3)
      Type
       MapType:
        Hashmap: "hashmap" @8:29 (kind=80)
        LBracket: "[" @8:36 (kind=43)
        KeyType:
         NamedType
          Ident: "string" @8:37 (kind=24)
        RBracket: "]" @8:43 (kind=44)
        ValueType:
         NamedType
          Ident: "string" @8:44 (kind=24)
      RawType: "hashmap[string]string"
    RParen: ")" @8:50 (kind=40)
   Name: "E" @9:3 (kind=3)
   Params
    Param
     Ident: "a" @9:5 (kind=3)
     Type
      NamedType
       Ident: "int" @9:7 (kind=12)
     RawType: "int"
    Param
     Ident: "b" @9:12 (kind=3)
     Type
      NamedType
       Ident: "int" @9:14 (kind=12)
     RawType: "int"
   Results
    LParen: "(" @9:19 (kind=39)
     Param
      Type
       NamedType
        Ident: "float" @9:20 (kind=20)
      RawType: "float"
     Param
      Type
       SliceType:
        LBracket: "[" @9:27 (kind=43)
        RBracket: "]" @9:28 (kind=44)
        NamedType
         Ident: "int" @9:29 (kind=12)
      RawType: "[]int"
    RParen: ")" @9:32 (kind=40)
   RBrace: "}" @10:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("bad_x1", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  x x
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x2", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  x,
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x3", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X() error
  Y(a int) error,
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x4", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X(,) error
  Y(a int) error
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x5", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X(a int,) error
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x6", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X(a int x) error
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x7", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X(a struct) error
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x8", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X(a int)()
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x9", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X(a int)(,)
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x10", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X(a int)(a b,c)
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x11", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X(a int)(a b,)
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x12", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X()(a, int int)
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x13", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X()(a,int,)
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x14", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X(),
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x15", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  X.
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x16", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test interface{
  _() error
  Y(a int) error // comment
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})
}
