package parser

import (
	"testing"

	"github.com/orilang/gori/ast"
	"github.com/orilang/gori/lexer"
	"github.com/stretchr/testify/assert"
)

func TestParser_type_struct_decl(t *testing.T) {
	assert := assert.New(t)

	t.Run("empty_x1", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
   RBrace: "}" @3:18 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("empty_x2", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type Test struct{}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "Test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   Public: true
   LBrace: "{" @3:17 (kind=41)
   RBrace: "}" @3:18 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x1", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{
  x int
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @4:3 (kind=3)
    Type:
     NamedType
      Ident: "int" @4:5 (kind=12)
     RawType: "int"
   RBrace: "}" @5:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x2", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{x int}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @3:18 (kind=3)
    Type:
     NamedType
      Ident: "int" @3:20 (kind=12)
     RawType: "int"
   RBrace: "}" @3:23 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x3", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{x int;Y string}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @3:18 (kind=3)
    Type:
     NamedType
      Ident: "int" @3:20 (kind=12)
     RawType: "int"
    Name: "Y" @3:24 (kind=3)
    Public: true
    Type:
     NamedType
      Ident: "string" @3:26 (kind=24)
     RawType: "string"
   RBrace: "}" @3:32 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x4", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{x int
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @3:18 (kind=3)
    Type:
     NamedType
      Ident: "int" @3:20 (kind=12)
     RawType: "int"
   RBrace: "}" @4:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x5", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct { x int // comment 
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:18 (kind=41)
    Name: "x" @3:20 (kind=3)
    Type:
     NamedType
      Ident: "int" @3:22 (kind=12)
     RawType: "int"
   RBrace: "}" @4:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x6", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{x int = 5}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @3:18 (kind=3)
    Type:
     NamedType
      Ident: "int" @3:20 (kind=12)
     RawType: "int"
    Default:
     IntLitExpr
      Value: "5" @3:26 (kind=4)
     RawType: "5"
   RBrace: "}" @3:27 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x7", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{
  x int = 5
  y int = 5
	a []int
	b map[string]string
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @4:3 (kind=3)
    Type:
     NamedType
      Ident: "int" @4:5 (kind=12)
     RawType: "int"
    Default:
     IntLitExpr
      Value: "5" @4:11 (kind=4)
     RawType: "5"
    Name: "y" @5:3 (kind=3)
    Type:
     NamedType
      Ident: "int" @5:5 (kind=12)
     RawType: "int"
    Default:
     IntLitExpr
      Value: "5" @5:11 (kind=4)
     RawType: "5"
    Name: "a" @6:2 (kind=3)
    Type:
     SliceType:
      LBracket: "[" @6:4 (kind=43)
      RBracket: "]" @6:5 (kind=44)
      NamedType
       Ident: "int" @6:6 (kind=12)
     RawType: "[]int"
    Name: "b" @7:2 (kind=3)
    Type:
     MapType:
      Map: "map" @7:4 (kind=79)
      LBracket: "[" @7:7 (kind=43)
      KeyType:
       NamedType
        Ident: "string" @7:8 (kind=24)
      RBracket: "]" @7:14 (kind=44)
      ValueType:
       NamedType
        Ident: "string" @7:15 (kind=24)
     RawType: "map[string]string"
   RBrace: "}" @8:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x8", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{
  x int = join(a, b)
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @4:3 (kind=3)
    Type:
     NamedType
      Ident: "int" @4:5 (kind=12)
     RawType: "int"
    Default:
     CallExpr
      Callee
       IdentExpr
        Name: "join" @4:11 (kind=3)
      LParen: "(" @4:15 (kind=39)
      Args:
       IdentExpr
        Name: "a" @4:16 (kind=3)
       IdentExpr
        Name: "b" @4:19 (kind=3)
      RParen: ")" @4:20 (kind=40)
     RawType: "join(a, b)"
   RBrace: "}" @5:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x9", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{x int}

func main(){
  x := test{x: int(0)}
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @3:18 (kind=3)
    Type:
     NamedType
      Ident: "int" @3:20 (kind=12)
     RawType: "int"
   RBrace: "}" @3:23 (kind=42)
  FuncDecl
   Function: "func" @5:1 (kind=10)
   Name: "main" @5:6 (kind=3)
   Params
    (none)
   Body
    BlockStmt
     LBrace: "{" @5:12 (kind=41)
     Stmts
      AssignStmt
       Left
        IdentExpr
         Name: "x" @6:3 (kind=3)
       Operator: ":=" @6:5 (kind=50)
       Right
         Name: "test" @6:8 (kind=3)
          LBrace: "{" @6:12 (kind=41)
           Fields:
            Field:
             Name: "x" @6:13 (kind=3)
             Value:
              CallExpr
               Callee
                IdentExpr
                 Name: "int" @6:16 (kind=3)
               LParen: "(" @6:19 (kind=39)
               Args:
                IntLitExpr
                 Value: "0" @6:20 (kind=4)
               RParen: ")" @6:21 (kind=40)
          RBrace: "}" @6:22 (kind=42)
     RBrace: "}" @7:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x10", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{x int}

func main(){
  x := test{x: int(0), b: "toto"}
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @3:18 (kind=3)
    Type:
     NamedType
      Ident: "int" @3:20 (kind=12)
     RawType: "int"
   RBrace: "}" @3:23 (kind=42)
  FuncDecl
   Function: "func" @5:1 (kind=10)
   Name: "main" @5:6 (kind=3)
   Params
    (none)
   Body
    BlockStmt
     LBrace: "{" @5:12 (kind=41)
     Stmts
      AssignStmt
       Left
        IdentExpr
         Name: "x" @6:3 (kind=3)
       Operator: ":=" @6:5 (kind=50)
       Right
         Name: "test" @6:8 (kind=3)
          LBrace: "{" @6:12 (kind=41)
           Fields:
            Field:
             Name: "x" @6:13 (kind=3)
             Value:
              CallExpr
               Callee
                IdentExpr
                 Name: "int" @6:16 (kind=3)
               LParen: "(" @6:19 (kind=39)
               Args:
                IntLitExpr
                 Value: "0" @6:20 (kind=4)
               RParen: ")" @6:21 (kind=40)
            Field:
             Name: "b" @6:24 (kind=3)
             Value:
              StringLitExpr
               Value: "toto" @6:27 (kind=6)
          RBrace: "}" @6:33 (kind=42)
     RBrace: "}" @7:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x11", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{x int}

func main(){
  x := test{}
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @3:18 (kind=3)
    Type:
     NamedType
      Ident: "int" @3:20 (kind=12)
     RawType: "int"
   RBrace: "}" @3:23 (kind=42)
  FuncDecl
   Function: "func" @5:1 (kind=10)
   Name: "main" @5:6 (kind=3)
   Params
    (none)
   Body
    BlockStmt
     LBrace: "{" @5:12 (kind=41)
     Stmts
      AssignStmt
       Left
        IdentExpr
         Name: "x" @6:3 (kind=3)
       Operator: ":=" @6:5 (kind=50)
       Right
         Name: "test" @6:8 (kind=3)
          LBrace: "{" @6:12 (kind=41)
          RBrace: "}" @6:13 (kind=42)
     RBrace: "}" @7:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x12", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{x int}

func main(){
  var x test = test{x: int(0), b: "toto"}
  const x test = test{x: int64(0), b: "tata"}
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "test" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   LBrace: "{" @3:17 (kind=41)
    Name: "x" @3:18 (kind=3)
    Type:
     NamedType
      Ident: "int" @3:20 (kind=12)
     RawType: "int"
   RBrace: "}" @3:23 (kind=42)
  FuncDecl
   Function: "func" @5:1 (kind=10)
   Name: "main" @5:6 (kind=3)
   Params
    (none)
   Body
    BlockStmt
     LBrace: "{" @5:12 (kind=41)
     Stmts
      VarDecl
       Var: "var" @6:3 (kind=11)
       Name: "x" @6:7 (kind=3)
       Type
        NamedType
         Ident: "test" @6:9 (kind=3)
       Eq: "=" @6:14 (kind=49)
       Init
         Name: "test" @6:16 (kind=3)
          LBrace: "{" @6:20 (kind=41)
           Fields:
            Field:
             Name: "x" @6:21 (kind=3)
             Value:
              CallExpr
               Callee
                IdentExpr
                 Name: "int" @6:24 (kind=3)
               LParen: "(" @6:27 (kind=39)
               Args:
                IntLitExpr
                 Value: "0" @6:28 (kind=4)
               RParen: ")" @6:29 (kind=40)
            Field:
             Name: "b" @6:32 (kind=3)
             Value:
              StringLitExpr
               Value: "toto" @6:35 (kind=6)
          RBrace: "}" @6:41 (kind=42)
      ConstDecl
       Const: "const" @7:3 (kind=23)
       Name: "x" @7:9 (kind=3)
       Type
        NamedType
         Ident: "test" @7:11 (kind=3)
       Eq: "=" @7:16 (kind=49)
       Init
         Name: "test" @7:18 (kind=3)
          LBrace: "{" @7:22 (kind=41)
           Fields:
            Field:
             Name: "x" @7:23 (kind=3)
             Value:
              CallExpr
               Callee
                IdentExpr
                 Name: "int64" @7:26 (kind=3)
               LParen: "(" @7:31 (kind=39)
               Args:
                IntLitExpr
                 Value: "0" @7:32 (kind=4)
               RParen: ")" @7:33 (kind=40)
            Field:
             Name: "b" @7:36 (kind=3)
             Value:
              StringLitExpr
               Value: "tata" @7:39 (kind=6)
          RBrace: "}" @7:45 (kind=42)
     RBrace: "}" @8:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x13", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type User struct {
  name string
}

func f() {
  User{name: "a"}.name = "b"
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "User" @3:6 (kind=3)
   Struct: "struct" @3:11 (kind=27)
   Public: true
   LBrace: "{" @3:18 (kind=41)
    Name: "name" @4:3 (kind=3)
    Type:
     NamedType
      Ident: "string" @4:8 (kind=24)
     RawType: "string"
   RBrace: "}" @5:1 (kind=42)
  FuncDecl
   Function: "func" @7:1 (kind=10)
   Name: "f" @7:6 (kind=3)
   Params
    (none)
   Body
    BlockStmt
     LBrace: "{" @7:10 (kind=41)
     Stmts
      AssignStmt
       Left
        SelectorExpr
         X:
           Name: "User" @8:3 (kind=3)
            LBrace: "{" @8:7 (kind=41)
             Fields:
              Field:
               Name: "name" @8:8 (kind=3)
               Value:
                StringLitExpr
                 Value: "a" @8:14 (kind=6)
            RBrace: "}" @8:17 (kind=42)
         Dot: "." @8:18 (kind=48)
         Selector: "name" @8:19 (kind=3)
       Operator: "=" @8:24 (kind=49)
       Right
        StringLitExpr
         Value: "b" @8:26 (kind=6)
     RBrace: "}" @9:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x14", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main
type User struct {
  name string
  m map[string]string = make(map[string]string, uint(10))
}


func f(p User) string {
  return p.name
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @2:1 (kind=26)
   Name: "User" @2:6 (kind=3)
   Struct: "struct" @2:11 (kind=27)
   Public: true
   LBrace: "{" @2:18 (kind=41)
    Name: "name" @3:3 (kind=3)
    Type:
     NamedType
      Ident: "string" @3:8 (kind=24)
     RawType: "string"
    Name: "m" @4:3 (kind=3)
    Type:
     MapType:
      Map: "map" @4:5 (kind=79)
      LBracket: "[" @4:8 (kind=43)
      KeyType:
       NamedType
        Ident: "string" @4:9 (kind=24)
      RBracket: "]" @4:15 (kind=44)
      ValueType:
       NamedType
        Ident: "string" @4:16 (kind=24)
     RawType: "map[string]string"
    Default:
     MakeExpr:
      Make: "make" @4:25 (kind=3)
      LParen: "(" @4:29 (kind=39)
      MapType:
       Map: "map" @4:30 (kind=79)
       LBracket: "[" @4:33 (kind=43)
       KeyType:
        NamedType
         Ident: "string" @4:34 (kind=24)
       RBracket: "]" @4:40 (kind=44)
       ValueType:
        NamedType
         Ident: "string" @4:41 (kind=24)
      Size:
       CallExpr
        Callee
         IdentExpr
          Name: "uint" @4:49 (kind=3)
        LParen: "(" @4:53 (kind=39)
        Args:
         IntLitExpr
          Value: "10" @4:54 (kind=4)
        RParen: ")" @4:56 (kind=40)
      RParen: ")" @4:57 (kind=40)
     RawType: "make(map[string]string, uint(10))"
   RBrace: "}" @5:1 (kind=42)
  FuncDecl
   Function: "func" @8:1 (kind=10)
   Name: "f" @8:6 (kind=3)
   Params
    Param
     Ident: "p" @8:8 (kind=3)
     Type
      NamedType
       Ident: "User" @8:10 (kind=3)
   Results
     Param
      Type
       NamedType
        Ident: "string" @8:16 (kind=24)
   Body
    BlockStmt
     LBrace: "{" @8:23 (kind=41)
     Stmts
      ReturnStmt
       Values
        SelectorExpr
         X:
          IdentExpr
           Name: "p" @9:10 (kind=3)
         Dot: "." @9:11 (kind=48)
         Selector: "name" @9:12 (kind=3)
     RBrace: "}" @10:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x15", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main
type User struct {
  name string
  s []string = []string{"a"}
}

func f(p User) string {
  return p.name
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @2:1 (kind=26)
   Name: "User" @2:6 (kind=3)
   Struct: "struct" @2:11 (kind=27)
   Public: true
   LBrace: "{" @2:18 (kind=41)
    Name: "name" @3:3 (kind=3)
    Type:
     NamedType
      Ident: "string" @3:8 (kind=24)
     RawType: "string"
    Name: "s" @4:3 (kind=3)
    Type:
     SliceType:
      LBracket: "[" @4:5 (kind=43)
      RBracket: "]" @4:6 (kind=44)
      NamedType
       Ident: "string" @4:7 (kind=24)
     RawType: "[]string"
    Default:
     SliceType:
      LBracket: "[" @4:16 (kind=43)
      RBracket: "]" @4:17 (kind=44)
      NamedType
       Ident: "string" @4:18 (kind=24)
      LBrace: "{" @4:24 (kind=41)
       Elements
        StringLitExpr
         Value: "a" @4:25 (kind=6)
       RBrace: "}" @4:28 (kind=42)
     RawType: "[]string{\"a\"}"
   RBrace: "}" @5:1 (kind=42)
  FuncDecl
   Function: "func" @7:1 (kind=10)
   Name: "f" @7:6 (kind=3)
   Params
    Param
     Ident: "p" @7:8 (kind=3)
     Type
      NamedType
       Ident: "User" @7:10 (kind=3)
   Results
     Param
      Type
       NamedType
        Ident: "string" @7:16 (kind=24)
   Body
    BlockStmt
     LBrace: "{" @7:23 (kind=41)
     Stmts
      ReturnStmt
       Values
        SelectorExpr
         X:
          IdentExpr
           Name: "p" @8:10 (kind=3)
         Dot: "." @8:11 (kind=48)
         Selector: "name" @8:12 (kind=3)
     RBrace: "}" @9:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x16", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main
type User struct {
  name string
  s []string = []string{"a"}
}

func f() string {
  p := User{s: []string{"b","c"}}
  return p.name
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @2:1 (kind=26)
   Name: "User" @2:6 (kind=3)
   Struct: "struct" @2:11 (kind=27)
   Public: true
   LBrace: "{" @2:18 (kind=41)
    Name: "name" @3:3 (kind=3)
    Type:
     NamedType
      Ident: "string" @3:8 (kind=24)
     RawType: "string"
    Name: "s" @4:3 (kind=3)
    Type:
     SliceType:
      LBracket: "[" @4:5 (kind=43)
      RBracket: "]" @4:6 (kind=44)
      NamedType
       Ident: "string" @4:7 (kind=24)
     RawType: "[]string"
    Default:
     SliceType:
      LBracket: "[" @4:16 (kind=43)
      RBracket: "]" @4:17 (kind=44)
      NamedType
       Ident: "string" @4:18 (kind=24)
      LBrace: "{" @4:24 (kind=41)
       Elements
        StringLitExpr
         Value: "a" @4:25 (kind=6)
       RBrace: "}" @4:28 (kind=42)
     RawType: "[]string{\"a\"}"
   RBrace: "}" @5:1 (kind=42)
  FuncDecl
   Function: "func" @7:1 (kind=10)
   Name: "f" @7:6 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "string" @7:10 (kind=24)
   Body
    BlockStmt
     LBrace: "{" @7:17 (kind=41)
     Stmts
      AssignStmt
       Left
        IdentExpr
         Name: "p" @8:3 (kind=3)
       Operator: ":=" @8:5 (kind=50)
       Right
         Name: "User" @8:8 (kind=3)
          LBrace: "{" @8:12 (kind=41)
           Fields:
            Field:
             Name: "s" @8:13 (kind=3)
             Value:
              SliceType:
               LBracket: "[" @8:16 (kind=43)
               RBracket: "]" @8:17 (kind=44)
               NamedType
                Ident: "string" @8:18 (kind=24)
               LBrace: "{" @8:24 (kind=41)
                Elements
                 StringLitExpr
                  Value: "b" @8:25 (kind=6)
                 StringLitExpr
                  Value: "c" @8:29 (kind=6)
                RBrace: "}" @8:32 (kind=42)
          RBrace: "}" @8:33 (kind=42)
      ReturnStmt
       Values
        SelectorExpr
         X:
          IdentExpr
           Name: "p" @9:10 (kind=3)
         Dot: "." @9:11 (kind=48)
         Selector: "name" @9:12 (kind=3)
     RBrace: "}" @10:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x17", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type Address struct {
  city string
}

type User struct {
  name string
  address Address
}

func f() string {
  u := User{
    name: "John",
    address: Address{
      city: "Paris"
    }
  }

  return u.address.city
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "Address" @3:6 (kind=3)
   Struct: "struct" @3:14 (kind=27)
   Public: true
   LBrace: "{" @3:21 (kind=41)
    Name: "city" @4:3 (kind=3)
    Type:
     NamedType
      Ident: "string" @4:8 (kind=24)
     RawType: "string"
   RBrace: "}" @5:1 (kind=42)
  StructDecl:
   Type: "type" @7:1 (kind=26)
   Name: "User" @7:6 (kind=3)
   Struct: "struct" @7:11 (kind=27)
   Public: true
   LBrace: "{" @7:18 (kind=41)
    Name: "name" @8:3 (kind=3)
    Type:
     NamedType
      Ident: "string" @8:8 (kind=24)
     RawType: "string"
    Name: "address" @9:3 (kind=3)
    Type:
     NamedType
      Ident: "Address" @9:11 (kind=3)
     RawType: "Address"
   RBrace: "}" @10:1 (kind=42)
  FuncDecl
   Function: "func" @12:1 (kind=10)
   Name: "f" @12:6 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "string" @12:10 (kind=24)
   Body
    BlockStmt
     LBrace: "{" @12:17 (kind=41)
     Stmts
      AssignStmt
       Left
        IdentExpr
         Name: "u" @13:3 (kind=3)
       Operator: ":=" @13:5 (kind=50)
       Right
         Name: "User" @13:8 (kind=3)
          LBrace: "{" @13:12 (kind=41)
           Fields:
            Field:
             Name: "name" @14:5 (kind=3)
             Value:
              StringLitExpr
               Value: "John" @14:11 (kind=6)
            Field:
             Name: "address" @15:5 (kind=3)
             Value:
               Name: "Address" @15:14 (kind=3)
                LBrace: "{" @15:21 (kind=41)
                 Fields:
                  Field:
                   Name: "city" @16:7 (kind=3)
                   Value:
                    StringLitExpr
                     Value: "Paris" @16:13 (kind=6)
                RBrace: "}" @17:5 (kind=42)
          RBrace: "}" @18:3 (kind=42)
      ReturnStmt
       Values
        SelectorExpr
         X:
          SelectorExpr
           X:
            IdentExpr
             Name: "u" @20:10 (kind=3)
           Dot: "." @20:11 (kind=48)
           Selector: "address" @20:12 (kind=3)
         Dot: "." @20:19 (kind=48)
         Selector: "city" @20:20 (kind=3)
     RBrace: "}" @21:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("x18", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type Address struct {
  city string
}

type User struct {
  name string
  address Address
}

func f() string {
  u := User{
    name: "John",
    address: Address{
      city: "Paris"
    },
    oldAddress: Address{
      city: "Sainte-Rose"
    }
  }

  return u.address.city
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		result := `File
 Package: "package" @1:1 (kind=8)
 Name: "main" @1:9 (kind=3)
 Decls
  StructDecl:
   Type: "type" @3:1 (kind=26)
   Name: "Address" @3:6 (kind=3)
   Struct: "struct" @3:14 (kind=27)
   Public: true
   LBrace: "{" @3:21 (kind=41)
    Name: "city" @4:3 (kind=3)
    Type:
     NamedType
      Ident: "string" @4:8 (kind=24)
     RawType: "string"
   RBrace: "}" @5:1 (kind=42)
  StructDecl:
   Type: "type" @7:1 (kind=26)
   Name: "User" @7:6 (kind=3)
   Struct: "struct" @7:11 (kind=27)
   Public: true
   LBrace: "{" @7:18 (kind=41)
    Name: "name" @8:3 (kind=3)
    Type:
     NamedType
      Ident: "string" @8:8 (kind=24)
     RawType: "string"
    Name: "address" @9:3 (kind=3)
    Type:
     NamedType
      Ident: "Address" @9:11 (kind=3)
     RawType: "Address"
   RBrace: "}" @10:1 (kind=42)
  FuncDecl
   Function: "func" @12:1 (kind=10)
   Name: "f" @12:6 (kind=3)
   Params
    (none)
   Results
     Param
      Type
       NamedType
        Ident: "string" @12:10 (kind=24)
   Body
    BlockStmt
     LBrace: "{" @12:17 (kind=41)
     Stmts
      AssignStmt
       Left
        IdentExpr
         Name: "u" @13:3 (kind=3)
       Operator: ":=" @13:5 (kind=50)
       Right
         Name: "User" @13:8 (kind=3)
          LBrace: "{" @13:12 (kind=41)
           Fields:
            Field:
             Name: "name" @14:5 (kind=3)
             Value:
              StringLitExpr
               Value: "John" @14:11 (kind=6)
            Field:
             Name: "address" @15:5 (kind=3)
             Value:
               Name: "Address" @15:14 (kind=3)
                LBrace: "{" @15:21 (kind=41)
                 Fields:
                  Field:
                   Name: "city" @16:7 (kind=3)
                   Value:
                    StringLitExpr
                     Value: "Paris" @16:13 (kind=6)
                RBrace: "}" @17:5 (kind=42)
            Field:
             Name: "oldAddress" @18:5 (kind=3)
             Value:
               Name: "Address" @18:17 (kind=3)
                LBrace: "{" @18:24 (kind=41)
                 Fields:
                  Field:
                   Name: "city" @19:7 (kind=3)
                   Value:
                    StringLitExpr
                     Value: "Sainte-Rose" @19:13 (kind=6)
                RBrace: "}" @20:5 (kind=42)
          RBrace: "}" @21:3 (kind=42)
      ReturnStmt
       Values
        SelectorExpr
         X:
          SelectorExpr
           X:
            IdentExpr
             Name: "u" @23:10 (kind=3)
           Dot: "." @23:11 (kind=48)
           Selector: "address" @23:12 (kind=3)
         Dot: "." @23:19 (kind=48)
         Selector: "city" @23:20 (kind=3)
     RBrace: "}" @24:1 (kind=42)
`
		assert.Equal(result, ast.Dump(pr))
		assert.Equal(0, len(parser.Errors))
	})

	t.Run("bad_type", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test structt{}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})

	t.Run("bad_x1", func(t *testing.T) {
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		assert.Nil(err)
		data := `package main

type test struct{x}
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

type test struct{x int,}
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

type test struct{x int;x}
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

type test struct{x int =}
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

type _test struct {}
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

type test struct{x int}

func main(){
  x := test{x:}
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

type test struct{x int}

func main(){
  x := test{x: 5, y: 10 1}
}
`
		parser := New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		assert.NotNil(pr)
		assert.Greater(len(parser.Errors), 0)
	})
}
