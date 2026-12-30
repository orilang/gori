package semantic

import (
	"fmt"
	"testing"

	"github.com/orilang/gori/ast"
	"github.com/orilang/gori/lexer"
	"github.com/orilang/gori/parser"
	"github.com/orilang/gori/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSemantic_checker(t *testing.T) {
	t.Run("x1", func(t *testing.T) {
		data :=
			`package main
type UserID int

type User struct {
	id UserID
}
`
		scope := &Scope{
			Symbols: map[string]*Symbol{
				"UserID": {
					Name: "UserID",
					Kind: SymType,
					Type: &NamedType{
						UnderlyingType: TInt,
					},
				},
				"User": {
					Name: "User",
					Kind: SymType,
					Type: &StructType{
						Fields: []StructField{
							{
								Name: "id",
								Type: &NamedType{
									Name:           "UserID",
									UnderlyingType: TInt,
								},
							},
						},
					},
				},
			},
		}

		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Equal(t, 0, len(diagnostics))
		assert.Equal(t, false, diagnostics.HasErrors())
		assert.Equal(t, scope.Symbols["UserID"].Name, check.pkgScope.Symbols["UserID"].Name)
		assert.Equal(t, scope.Symbols["UserID"].Kind, check.pkgScope.Symbols["UserID"].Kind)
		xx := check.pkgScope.Symbols["UserID"].Type.(*NamedType)
		assert.Equal(t, TInt, xx.UnderlyingType)

		assert.Equal(t, scope.Symbols["User"].Name, check.pkgScope.Symbols["User"].Name)
		assert.Equal(t, scope.Symbols["User"].Kind, check.pkgScope.Symbols["User"].Kind)
		stn := check.pkgScope.Symbols["User"].Type.(*NamedType)
		st := stn.UnderlyingType.(*StructType)
		xy := st.Fields[0].Type.(*NamedType)
		assert.Equal(t, TInt, TInt, xy.UnderlyingType)
	})

	t.Run("x1_duplicate", func(t *testing.T) {
		data :=
			`package main
type UserID int
type UserID int

type User struct {
	id UserID
	id UserID
}
`
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Greater(t, len(diagnostics), 0)
	})

	t.Run("x2", func(t *testing.T) {
		data :=
			`package main
type UserID int
type test interface{
	x(a string, b bool) (c float64, d float32, e uint, f uint32, g uint64 )
	y(a string, b bool) (int8, int32, int64)
	z(a string, b bool) (c uint8, d float, e UserID)
}
`
		scope := &Scope{
			Symbols: map[string]*Symbol{
				"UserID": {
					Name: "UserID",
					Kind: SymType,
					Type: &NamedType{
						UnderlyingType: TInt,
					},
				},
				"test": {
					Name: "test",
					Kind: SymType,
					Type: &InterfaceType{
						Methods: []FuncMethod{
							{
								Name: "x",
								FuncType: &FuncType{
									Params: []Param{
										{Name: "a", Type: TString},
										{Name: "b", Type: TBool},
									},
									Results: []Param{
										{Name: "c", Type: TFloat64},
										{Name: "d", Type: TFloat32},
										{Name: "e", Type: TUInt},
										{Name: "f", Type: TUInt32},
										{Name: "g", Type: TUInt64},
									},
								},
							},
							{
								Name: "y",
								FuncType: &FuncType{
									Params: []Param{
										{Name: "a", Type: TString},
										{Name: "b", Type: TBool},
									},
									Results: []Param{
										{Type: TInt8},
										{Type: TInt32},
										{Type: TInt64},
									},
								},
							},
							{
								Name: "z",
								FuncType: &FuncType{
									Params: []Param{
										{Name: "a", Type: TString},
										{Name: "b", Type: TBool},
									},
									Results: []Param{
										{Name: "c", Type: TUInt8},
										{Name: "d", Type: TFloat},
										{Name: "e", Type: &NamedType{
											Name:           "UserID",
											UnderlyingType: TInt,
										}},
									},
								},
							},
						},
					},
				},
			},
		}

		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)

		assert.Equal(t, 0, len(diagnostics))
		assert.Equal(t, scope.Symbols["UserID"].Name, check.pkgScope.Symbols["UserID"].Name)
		assert.Equal(t, scope.Symbols["UserID"].Kind, check.pkgScope.Symbols["UserID"].Kind)
		xx := check.pkgScope.Symbols["UserID"].Type.(*NamedType)
		assert.Equal(t, TInt, xx.UnderlyingType)

		assert.Equal(t, scope.Symbols["test"].Name, check.pkgScope.Symbols["test"].Name)
		source := scope.Symbols["test"].Type.(*InterfaceType)
		destinationN := check.pkgScope.Symbols["test"].Type.(*NamedType)
		destination := destinationN.UnderlyingType.(*InterfaceType)
		assert.Equal(t, len(source.Methods), len(destination.Methods))

		for k := range len(source.Methods) {
			assert.Equal(t, source.Methods[k].Name, destination.Methods[k].Name)
			for p := range source.Methods[k].FuncType.Params {
				assert.Equal(t, source.Methods[k].FuncType.Params[p].Name, destination.Methods[k].FuncType.Params[p].Name)
				assert.Equal(t, source.Methods[k].FuncType.Params[p].Type, destination.Methods[k].FuncType.Params[p].Type)
			}
			assert.Equal(t, len(source.Methods[k].FuncType.Results), len(destination.Methods[k].FuncType.Results))

			for r := range len(source.Methods[k].FuncType.Results) {
				if k == len(source.Methods)-1 && r == len(source.Methods[k].FuncType.Results)-1 {
					src := source.Methods[k].FuncType.Results[r].Type.(*NamedType)
					dst := destination.Methods[k].FuncType.Results[r].Type.(*NamedType)
					assert.Equal(t, src.Name, dst.Name)
					assert.Equal(t, src.UnderlyingType, dst.UnderlyingType)
				} else {
					assert.Equal(t, source.Methods[k].FuncType.Results[r].Name, destination.Methods[k].FuncType.Results[r].Name)
					assert.Equal(t, source.Methods[k].FuncType.Results[r].Type, destination.Methods[k].FuncType.Results[r].Type)
				}
			}
		}
	})

	t.Run("x2_duplicate", func(t *testing.T) {
		data :=
			`package main
type test interface{
	x(a string, b bool) (c float64, d float32, e uint, f uint32, g uint64 )
	x(a string, b bool) (c float64, d float32, e uint, f uint32, g uint64, g uint64 )
	y(a string, a string, b bool) (int8, int32, zzz)
}
`
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Greater(t, len(diagnostics), 0)
	})

	t.Run("x3", func(t *testing.T) {
		data :=
			`package main
type Color enum {
  Red;Blue;Green;Yellow
}
`
		scope := &Scope{
			Symbols: map[string]*Symbol{
				"Color": {
					Name: "Color",
					Kind: SymType,
					Type: &EnumType{
						Variants: []string{"Red", "Blue", "Green", "Yellow"},
					},
				},
			},
		}

		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)

		assert.Equal(t, 0, len(diagnostics))
		src := scope.Symbols["Color"].Type.(*EnumType)
		dstE := check.pkgScope.Symbols["Color"].Type.(*NamedType)
		dst := dstE.UnderlyingType.(*EnumType)
		assert.Equal(t, src.Variants, dst.Variants)
	})

	t.Run("x3_duplicate", func(t *testing.T) {
		data :=
			`package main
type Color enum {
  Red;Blue;Green;Yellow;Yellow
}
`
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Greater(t, len(diagnostics), 0)
	})

	t.Run("x4", func(t *testing.T) {
		data :=
			`package main
type test sum {
  Circle(radius float);Rect(w float, h float);None
}
`
		scope := &Scope{
			Symbols: map[string]*Symbol{
				"test": {
					Name: "test",
					Kind: SymType,
					Type: &SumType{
						Name: "test",
						Variants: []SumVariant{
							{
								Name: "Circle",
								Field: []Param{
									{Name: "radius", Type: TFloat},
								},
							},
							{
								Name: "Rect",
								Field: []Param{
									{Name: "w", Type: TFloat},
									{Name: "h", Type: TFloat},
								},
							},
							{Name: "None"},
						},
					},
				},
			},
		}

		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)

		assert.Equal(t, 0, len(diagnostics))
		assert.Equal(t, scope.Symbols["test"].Name, check.pkgScope.Symbols["test"].Name)
		assert.Equal(t, scope.Symbols["test"].Kind, check.pkgScope.Symbols["test"].Kind)

		src := scope.Symbols["test"].Type.(*SumType)
		dstS := check.pkgScope.Symbols["test"].Type.(*NamedType)
		dst := dstS.UnderlyingType.(*SumType)
		assert.Equal(t, len(src.Variants), len(dst.Variants))
		for k := range len(src.Variants) {
			assert.Equal(t, src.Variants[k], dst.Variants[k])
		}
	})

	t.Run("x4_duplicate", func(t *testing.T) {
		data :=
			`package main
type test sum {
  Circle(radius float);Rect(w float, h float);None;None
}
`
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Greater(t, len(diagnostics), 0)
	})

	t.Run("type_decl_name_lookup", func(t *testing.T) {
		assert.Equal(t, "", typeDeclName(nil))
	})

	t.Run("lookup", func(t *testing.T) {
		check := NewChecker()
		assert.Nil(t, check.pkgScope.Lookup(""))
	})

	t.Run("resolve_type", func(t *testing.T) {
		check := NewChecker()
		assert.Nil(t, check.resolveType(nil))
		assert.Equal(t, TInvalid, check.resolveType(&ast.ArrayType{}))
		assert.Equal(t, TInvalid, check.resolveType(&ast.SliceType{}))
		assert.Equal(t, TInvalid, check.resolveType(&ast.MapType{}))
		assert.Equal(t, TInvalid, check.resolveType(&ast.MapType{KeyType: &ast.NamedType{Parts: []token.Token{{Kind: token.Ident, Value: "string"}}}}))
	})

	t.Run("resolve_named_type", func(t *testing.T) {
		check := NewChecker()
		assert.Nil(t, check.resolveNamedType(&ast.NamedType{Parts: []token.Token{{Kind: token.KWIf}}}))
		p := []token.Token{
			{
				Kind:  token.Ident,
				Value: "x",
			},
			{
				Kind:  token.Ident,
				Value: "y",
			},
		}
		assert.Equal(t, TInvalid, check.resolveNamedType(&ast.NamedType{Parts: p}))
	})

	t.Run("x5", func(t *testing.T) {
		data :=
			`package main
type UserID int

func ok(a UserID, b UserID) UserID {
	return a
}
`
		scope := &Scope{
			Symbols: map[string]*Symbol{
				"UserID": {
					Name: "UserID",
					Kind: SymType,
					Type: &NamedType{
						UnderlyingType: TInt,
					},
				},
				"ok": {
					Name: "ok",
					Kind: SymFunc,
					Type: &FuncMethod{
						Name: "ok",
						FuncType: &FuncType{
							Params: []Param{
								{Name: "a", Type: &NamedType{Name: "UserID", UnderlyingType: TInt}},
								{Name: "b", Type: &NamedType{Name: "UserID", UnderlyingType: TInt}},
							},
							Results: []Param{
								{Type: &NamedType{Name: "UserID", UnderlyingType: TInt}},
							},
						},
					},
				},
			},
		}

		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)

		assert.Equal(t, 0, len(diagnostics))
		assert.Equal(t, scope.Symbols["UserID"].Name, check.pkgScope.Symbols["UserID"].Name)
		assert.Equal(t, scope.Symbols["UserID"].Kind, check.pkgScope.Symbols["UserID"].Kind)
		xx := check.pkgScope.Symbols["UserID"].Type.(*NamedType)
		assert.Equal(t, TInt, xx.UnderlyingType)

		assert.Equal(t, scope.Symbols["ok"].Name, check.pkgScope.Symbols["ok"].Name)
		assert.Equal(t, scope.Symbols["ok"].Kind, check.pkgScope.Symbols["ok"].Kind)
		src := scope.Symbols["ok"].Type.(*FuncMethod)
		dst := check.pkgScope.Symbols["ok"].Type.(*FuncMethod)
		assert.Equal(t, src.Name, dst.Name)

		src2 := src.FuncType.Params[0].Type.(*NamedType)
		dst2 := dst.FuncType.Params[0].Type.(*NamedType)
		assert.Equal(t, src2.UnderlyingType, dst2.UnderlyingType)

		src3 := src.FuncType.Params[1].Type.(*NamedType)
		dst3 := dst.FuncType.Params[1].Type.(*NamedType)
		assert.Equal(t, src3.UnderlyingType, dst3.UnderlyingType)

		rsrc1 := src.FuncType.Results[0].Type.(*NamedType)
		rdst1 := dst.FuncType.Results[0].Type.(*NamedType)
		assert.Equal(t, rsrc1.UnderlyingType, rdst1.UnderlyingType)
	})

	t.Run("x5_duplicate", func(t *testing.T) {
		data :=
			`package main
type UserID int

func ok(a UserID, b UserID, b UserID) UserID {
	return a + b
}
func ok(a UserID, b UserID) UserID {
	return a + b
}
func okk(a UserID, b UserID) UserID {
	return c
}
`
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Greater(t, len(diagnostics), 0)
	})

	t.Run("x6", func(t *testing.T) {
		data :=
			`package main
type User struct {
	ids []int
	ar  [5]int
  mp  map[string]string
  hmp hashmap[string]string
}
`
		scope := &Scope{
			Symbols: map[string]*Symbol{
				"User": {
					Name: "User",
					Kind: SymType,
					Type: &StructType{
						Fields: []StructField{
							{
								Name: "ids", Type: &SliceType{Elem: TInt},
							},
							{
								Name: "ar", Type: &ArrayType{Len: 5, Elem: TInt},
							},
							{
								Name: "mp", Type: &MapType{Key: TString, Value: TString},
							},
							{
								Name: "hmp", Type: &HashMapType{Key: TString, Value: TString},
							},
						},
					},
				},
			},
		}

		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)

		assert.Equal(t, 0, len(diagnostics))
		assert.Equal(t, scope.Symbols["User"].Name, check.pkgScope.Symbols["User"].Name)
		assert.Equal(t, scope.Symbols["User"].Kind, check.pkgScope.Symbols["User"].Kind)
		src := scope.Symbols["User"].Type.(*StructType)
		dstS := check.pkgScope.Symbols["User"].Type.(*NamedType)
		dst := dstS.UnderlyingType.(*StructType)

		assert.Equal(t, src.Fields[0].Name, dst.Fields[0].Name)
		ssrc := src.Fields[0].Type.(*SliceType)
		sdst := src.Fields[0].Type.(*SliceType)
		assert.Equal(t, ssrc.Elem, sdst.Elem)

		assert.Equal(t, src.Fields[1].Name, dst.Fields[1].Name)
		asrc := src.Fields[1].Type.(*ArrayType)
		adst := src.Fields[1].Type.(*ArrayType)
		assert.Equal(t, asrc.Len, adst.Len)
		assert.Equal(t, asrc.Elem, adst.Elem)

		assert.Equal(t, src.Fields[2].Name, dst.Fields[2].Name)
		mpsrc := src.Fields[2].Type.(*MapType)
		mpdst := src.Fields[2].Type.(*MapType)
		assert.Equal(t, mpsrc.Key, mpdst.Key)
		assert.Equal(t, mpsrc.Value, mpdst.Value)

		assert.Equal(t, src.Fields[3].Name, dst.Fields[3].Name)
		hmpsrc := src.Fields[3].Type.(*HashMapType)
		hmpdst := src.Fields[3].Type.(*HashMapType)
		assert.Equal(t, hmpsrc.Key, hmpdst.Key)
		assert.Equal(t, hmpsrc.Value, hmpdst.Value)
	})

	t.Run("check_expr", func(t *testing.T) {
		check := NewChecker()
		check.checkExpr(nil, exprConfig{})
	})

	t.Run("x7", func(t *testing.T) {
		data :=
			`package main
const a int = int(1)
const b float = float(1.0)
const c bool = true
const d string = "test"
const e int = int(1)+int(1)
const f int = -int(1)*int(2)
const g int = int(1)
const h int = int(1)+g
func x() int {
  return int(1)
}
const i int = int(1)+x()
type UserID int
const j UserID = UserID(1)
`
		scope := &Scope{
			Symbols: map[string]*Symbol{
				"a": {Name: "a", Kind: SymConst, Type: TInt},
				"b": {Name: "b", Kind: SymConst, Type: TFloat},
				"c": {Name: "c", Kind: SymConst, Type: TBool},
				"d": {Name: "d", Kind: SymConst, Type: TString},
				"e": {Name: "e", Kind: SymConst, Type: TInt},
				"f": {Name: "f", Kind: SymConst, Type: TInt},
				"g": {Name: "g", Kind: SymConst, Type: TInt},
				"h": {Name: "h", Kind: SymConst, Type: TInt},
				"x": {Name: "x", Kind: SymFunc, Type: &FuncMethod{Name: "x", FuncType: &FuncType{Results: []Param{{Type: TInt}}}}},
				"i": {Name: "i", Kind: SymConst, Type: TInt},
				"UserID": {
					Name: "UserID",
					Kind: SymType,
					Type: &NamedType{UnderlyingType: TInt},
				},
				"j": {Name: "j", Kind: SymConst, Type: &NamedType{UnderlyingType: TInt}},
			},
		}

		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)

		assert.Equal(t, 0, len(diagnostics))
		assert.Equal(t, scope.Symbols["a"].Name, check.pkgScope.Symbols["a"].Name)
		assert.Equal(t, scope.Symbols["a"].Kind, check.pkgScope.Symbols["a"].Kind)
		assert.Equal(t, scope.Symbols["a"].Type, check.pkgScope.Symbols["a"].Type)

		assert.Equal(t, scope.Symbols["b"].Name, check.pkgScope.Symbols["b"].Name)
		assert.Equal(t, scope.Symbols["b"].Kind, check.pkgScope.Symbols["b"].Kind)
		assert.Equal(t, scope.Symbols["b"].Type, check.pkgScope.Symbols["b"].Type)

		assert.Equal(t, scope.Symbols["c"].Name, check.pkgScope.Symbols["c"].Name)
		assert.Equal(t, scope.Symbols["c"].Kind, check.pkgScope.Symbols["c"].Kind)
		assert.Equal(t, scope.Symbols["c"].Type, check.pkgScope.Symbols["c"].Type)

		assert.Equal(t, scope.Symbols["d"].Name, check.pkgScope.Symbols["d"].Name)
		assert.Equal(t, scope.Symbols["d"].Kind, check.pkgScope.Symbols["d"].Kind)
		assert.Equal(t, scope.Symbols["d"].Type, check.pkgScope.Symbols["d"].Type)

		assert.Equal(t, scope.Symbols["e"].Name, check.pkgScope.Symbols["e"].Name)
		assert.Equal(t, scope.Symbols["e"].Kind, check.pkgScope.Symbols["e"].Kind)
		assert.Equal(t, scope.Symbols["e"].Type, check.pkgScope.Symbols["e"].Type)

		assert.Equal(t, scope.Symbols["f"].Name, check.pkgScope.Symbols["f"].Name)
		assert.Equal(t, scope.Symbols["f"].Kind, check.pkgScope.Symbols["f"].Kind)
		assert.Equal(t, scope.Symbols["f"].Type, check.pkgScope.Symbols["f"].Type)

		assert.Equal(t, scope.Symbols["g"].Name, check.pkgScope.Symbols["g"].Name)
		assert.Equal(t, scope.Symbols["g"].Kind, check.pkgScope.Symbols["g"].Kind)
		assert.Equal(t, scope.Symbols["g"].Type, check.pkgScope.Symbols["g"].Type)

		assert.Equal(t, scope.Symbols["h"].Name, check.pkgScope.Symbols["h"].Name)
		assert.Equal(t, scope.Symbols["h"].Kind, check.pkgScope.Symbols["h"].Kind)
		assert.Equal(t, scope.Symbols["h"].Type, check.pkgScope.Symbols["h"].Type)

		assert.Equal(t, scope.Symbols["x"].Name, check.pkgScope.Symbols["x"].Name)
		assert.Equal(t, scope.Symbols["x"].Kind, check.pkgScope.Symbols["x"].Kind)
		fsrc := scope.Symbols["x"].Type.(*FuncMethod)
		fdst := check.pkgScope.Symbols["x"].Type.(*FuncMethod)
		assert.Equal(t, fsrc.Name, fdst.Name)
		assert.Equal(t, fsrc.FuncType.Params, fdst.FuncType.Params)
		assert.Equal(t, fsrc.FuncType.Results[0].Type, fdst.FuncType.Results[0].Type)

		assert.Equal(t, scope.Symbols["i"].Name, check.pkgScope.Symbols["i"].Name)
		assert.Equal(t, scope.Symbols["i"].Kind, check.pkgScope.Symbols["i"].Kind)
		assert.Equal(t, scope.Symbols["i"].Type, check.pkgScope.Symbols["i"].Type)

		assert.Equal(t, scope.Symbols["UserID"].Name, check.pkgScope.Symbols["UserID"].Name)
		assert.Equal(t, scope.Symbols["UserID"].Kind, check.pkgScope.Symbols["UserID"].Kind)
		xx := check.pkgScope.Symbols["UserID"].Type.(*NamedType)
		assert.Equal(t, TInt, xx.UnderlyingType)

		assert.Equal(t, scope.Symbols["j"].Name, check.pkgScope.Symbols["j"].Name)
		assert.Equal(t, scope.Symbols["j"].Kind, check.pkgScope.Symbols["j"].Kind)

		src := scope.Symbols["j"].Type.(*NamedType)
		dst := check.pkgScope.Symbols["j"].Type.(*NamedType)
		assert.Equal(t, src.UnderlyingType, dst.UnderlyingType)
	})

	t.Run("x7_error", func(t *testing.T) {
		data :=
			`package main
const a float = "test"
const b int = int(1)+g
func x() string {
	return "string"
}
func y() (int,string) {
	return int(1)
}
func z(a int, b int) int {
	return a+b
}
const c int = int(1)+x()
const cc int = x()+int(1)
const d int = int(1)+y()
const dd int = y()+int(1)
const e int = z(1,"a"+1)
const e1 int = z(1,"a"+1,5)
const e2 int = z(1,1.1)
const e3 int = zz()
type UserID int
type User int
const l UserID = User(1)
const l1 UserID = User(1,1)
const l2 UserID = User(UserID(1))
const l3 UserID = UserID(1) + User(1)
const l4 UserID = UserID(true)
const m int = !int(1)
`
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Greater(t, len(diagnostics), 0)
	})

	t.Run("x7_duplicate", func(t *testing.T) {
		data :=
			`package main
const a int = int(1)
const a float = float(1.0)
`
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Greater(t, len(diagnostics), 0)
	})

	t.Run("x8", func(t *testing.T) {
		data :=
			`package main
func fa() {
	const a int = int(0)
	var b int = int(0)
	b = int(1)
	x := b+int(1)
	x++
	x = x*(b+int(10))
	var s string = ""
	const sl []string = []string{"a","b","c"}
	s = sl[0]
	s = sl[b]
	ss := sl[0]
	const ar [5]int = [5]int{1,2,3}
	b = ar[0]
	type User int
	const l User = User(1)
	ll := User(1)
	type test sum {
		Circle(radius float);Rect(w float, h float);None
	}
	type Color enum {
		Red;Blue;Green;Yellow
	}
	type testi interface{
		x(a string, b bool) (c float64, d float32, e uint, f uint32, g uint64 )
	}
	type UserID struct {
		id string
	}
	sstring := "ori"
	ssbool := true
	fempty()
	type Path string
	pp := Path("x")
}
func fempty() {}
`
		scope := &Scope{
			Symbols: map[string]*Symbol{
				"fa": {
					Name: "fa",
					Kind: SymFunc,
					Type: &FuncMethod{
						Name:     "fa",
						FuncType: &FuncType{},
					},
				},
				"a": {Name: "a", Kind: SymConst, Type: TInt},
				"b": {Name: "b", Kind: SymVar, Type: TInt},
				"x": {Name: "x", Kind: SymVar, Type: TInt},
				"s": {Name: "s", Kind: SymVar, Type: TString},
				"sl": {
					Name: "sl",
					Kind: SymConst,
					Type: &SliceType{Elem: TString},
				},
				"ar": {
					Name: "ar",
					Kind: SymConst,
					Type: &SliceType{Elem: TString},
				},
				"j": {Name: "j", Kind: SymConst, Type: &NamedType{UnderlyingType: TInt}},
				"fempty": {
					Name: "fempty",
					Kind: SymFunc,
					Type: &FuncMethod{
						Name:     "fempty",
						FuncType: &FuncType{},
					},
				},
			},
		}

		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)

		assert.Equal(t, 0, len(diagnostics))
		assert.Equal(t, scope.Symbols["fa"].Name, check.pkgScope.Symbols["fa"].Name)
		assert.Equal(t, scope.Symbols["fa"].Kind, check.pkgScope.Symbols["fa"].Kind)
		fsrc := scope.Symbols["fa"].Type.(*FuncMethod)
		fdst := check.pkgScope.Symbols["fa"].Type.(*FuncMethod)
		assert.Equal(t, fsrc.Name, fdst.Name)
		assert.Equal(t, len(fsrc.FuncType.Params), len(fdst.FuncType.Params))
		assert.Equal(t, len(fdst.FuncType.Results), len(fdst.FuncType.Results))

		assert.Equal(t, scope.Symbols["fempty"].Name, check.pkgScope.Symbols["fempty"].Name)
		assert.Equal(t, scope.Symbols["fempty"].Kind, check.pkgScope.Symbols["fempty"].Kind)
		f2src := scope.Symbols["fempty"].Type.(*FuncMethod)
		f2dst := check.pkgScope.Symbols["fempty"].Type.(*FuncMethod)
		assert.Equal(t, f2src.Name, f2dst.Name)
		assert.Equal(t, len(f2src.FuncType.Params), len(f2dst.FuncType.Params))
		assert.Equal(t, len(f2dst.FuncType.Results), len(f2dst.FuncType.Results))
	})

	t.Run("x8_error", func(t *testing.T) {
		data :=
			`package main
const zz int = int(0)
func yy() (int, int){
  return 2,3
}
func y() {
	const a int = int(0)
	a++
	a = 5
  var b int = int(0)
	b = true
	bb := b
	bb := b
	z = int(1)
	x := int(1)
	x := xx
	xx++
	var s string = "a"
	s++
	const sl []string = []string{"a","b","c"}
	s = sl[s]
	const ar [5]int = [5]int{1,2,3}
	b = ar[s]
	y3 := yy()
	y4 := int(1)+int(2)
	y5 := (1 + 2) + 3
	y6 := 1 + (2 + 3)
	y7 := -1
	y8 := (1)
	type User int
	y9 := User(1) + 1
  b := y9 + User(1)
	User(1)
	z1.b := "c"
}
`
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Greater(t, len(diagnostics), 0)
		check.checkFuncBody(&ast.FuncDecl{Name: token.Token{Value: "zz"}})
	})

	t.Run("x8_duplicate", func(t *testing.T) {
		data :=
			`package main
func y() {
  const a int = int(0)
  const a int = int(0)
  const aa int = true
  var b int = int(0)
  var b int = int(0)
  var c int = true
	type User int
	type User int
	type Color enum {
    Red;Blue;Green;Yellow
  }
	type Color enum {
		Red;Blue;Green;Yellow
	}
	type test interface{
		x(a string, b bool) (c float64, d float32, e uint, f uint32, g uint64 )
	}
	type test interface{
		x(a string, b bool) (c float64, d float32, e uint, f uint32, g uint64 )
	}
	type test sum {
		Circle(radius float);Rect(w float, h float);None
	}
	type test sum {
		Circle(radius float);Rect(w float, h float);None
	}
	type UserID struct {
		id string
	}
	type UserID struct {
		id string
	}
}
`
		lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
		require.NoError(t, err)
		parser := parser.New(lex.FetchTokensFromString(data))
		pr := parser.ParseFile()
		require.Equal(t, 0, len(parser.Errors))
		check := NewChecker()
		_, diagnostics := check.Check(pr)
		assert.Greater(t, len(diagnostics), 0)
	})

	t.Run("check_block_stmt", func(t *testing.T) {
		check := NewChecker()
		check.checkBlockStmt(nil, nil)
	})

	t.Run("check_func_body", func(t *testing.T) {
		check := NewChecker()
		check.checkFuncBody(&ast.FuncDecl{})
		check.checkReturnStmt(nil, nil)
		check.checkExprStmt(&ast.ExprStmt{
			Expr: &ast.IntLitExpr{
				Name: token.Token{
					Value: "0",
				},
			},
		})

		check.checkSimpleAssignStmt(
			&ast.AssignStmt{
				Left: []ast.Expr{
					&ast.IntLitExpr{
						Name: token.Token{
							Value: "0",
						},
					},
				},
				Right: []ast.Expr{
					&ast.StringLitExpr{
						Name: token.Token{
							Value: "test",
						},
					},
				},
			},
			nil,
		)

		check.checkAssignmentStmt(&ast.AssignStmt{
			Operator: token.Token{Kind: token.Slash},
		}, nil)

		check.checkBlockStmt(&ast.BlockStmt{
			Stmts: []ast.Stmt{
				&ast.BadStmt{},
				&ast.DeclStmt{
					Decl: &ast.BadDecl{},
				},
			},
		}, nil)

		check.checkExpr(&ast.IndexExpr{
			X:     &ast.IdentExpr{Name: token.Token{Value: "a"}},
			Index: &ast.BadExpr{},
		}, exprConfig{})
		check.checkAssignableExpr(&ast.IndexExpr{
			X:     &ast.IdentExpr{Name: token.Token{Value: "a"}},
			Index: &ast.BadExpr{},
		}, exprConfig{isWriteIndexingAssigment: true})
		check.checkAssignableExpr(&ast.BadExpr{}, exprConfig{})

		check.typeDecls = append(check.typeDecls, &ast.StructDecl{})
		check.createTypeObjects()
		check.resolveTypeDecls()
		check.checkIncDecStmt(&ast.IncDecStmt{X: &ast.BadExpr{}})

		check.resolveType(&ast.MapType{
			KeyType: &ast.NamedType{
				Parts: []token.Token{
					{
						Kind:  token.KWInt,
						Value: "int",
					},
				},
			},
			ValueType: &ast.NamedType{
				Parts: []token.Token{
					{
						Kind:  token.StringLit,
						Value: "zzzz",
					},
				},
			},
		})
	})

	t.Run("x9", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
type User struct {
	name string
	age  int
}
func f(u User) string {
	return u.name
}
`,
			},
			{
				data: `package main
type User struct {
	name string
	age  int
}
func age(u User) {
	u.age = 10
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
		name string
}
func bad(u User) {
		u.name = 1
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
		name string
}
func bad(u User) string {
		return u.age
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
		name string
}
func bad(u User) string {
		return u.unknown
}
`,
			},
			{
				data: `package main
type test interface {
	foo() string
}
func f(u test) string {
	return u.foo()
}
`,
			},
			{
				data: `package main
type test interface {
	foo() string
}
func f(u test) {
	x := u.foo()
}
`,
			},
			{
				err: true,
				data: `package main
type test interface {
	foo() string
}
func f(u test) string {
	return u.unknown()
}
`,
			},
			{
				err: true,
				data: `package main
type test interface {
	foo() (string,string)
}
func f(u test) string {
	return u.foo()
}
`,
			},
			{
				err: true,
				data: `package main
type test interface {
	foo() string
}
func f(u test) {
	u.unknown()
}
`,
			},
			{
				data: `package main
func foo() string {
	return "foo"
}
func bar() string {
	return foo()
}
`,
			},
			{
				err: true,
				data: `package main
func bar() string {
	return foo()
}
`,
			},
			{
				data: `package main
func f(s []string) string {
	return s[0]
}
func x(s [5]string) string {
	return s[0]
}
`,
			},
			{
				data: `package main
func f(m map[string]string) string {
	x, ok := m["x"]
	if ok {
	  return x
	}
	return ""
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) string {
	m["k"] = "v"
}
`,
			},
			{
				data: `package main
func f(m map[string]string) map[string]string {
	return m
}
`,
			},
			{
				data: `package main
type UsersByID map[int]string

func f(m UsersByID) string {
  x, ok := m[int(1)]
  return x
}
`,
			},
			{
				err: true,
				data: `package main
func f(m hashmap[string]string) string {
	m["k"] = "v"
}
`,
			},
			{
				data: `package main
func f(m hashmap[string]string) hashmap[string]string {
	return m
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) string {
	return m[0]
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) hashmap[string]string {
	return m
}
`,
			},
			{
				err: true,
				data: `package main
func f(m hashmap[string]string) string {
	return m[0]
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		typ, ex := check.checkSelectorExpr(&ast.SelectorExpr{X: &ast.BadExpr{}}, exprConfig{})
		assert.Equal(t, TInvalid, typ)
		assert.Equal(t, nil, ex)
	})

	t.Run("x10", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
type User [5]string
func f(u User) string {
	return u[1]
}
`,
			},
			{
				data: `package main
type User [1+2]string
`,
			},
			{
				data: `package main
type User [2-1]string
`,
			},
			{
				data: `package main
type User [2/1]string
`,
			},
			{
				data: `package main
type User [1*2]string
`,
			},
			{
				data: `package main
type User [+2]string
`,
			},
			{
				err: true,
				data: `package main
type User [1+2.4]string
`,
			},
			{
				data: `package main
type User [-(-2)]string
`,
			},
			{
				data: `package main
type User [- -1]string
`,
			},
			{
				err: true,
				data: `package main
type User [-1]string
`,
			},
			{
				err: true,
				data: `package main
type User [2/0]string
`,
			},
			{
				err: true,
				data: `package main
type User [-1.2]string
`,
			},
			{
				err: true,
				data: `package main
type User [1.2]string
`,
			},
			{
				err: true,
				data: `package main
type User [+1.2]string
`,
			},
			{
				err: true,
				data: `package main
type User [-(1+2)]string
`,
			},
			{
				err: true,
				data: `package main
type User [-a]string
`,
			},
			{
				err: true,
				data: `package main
type User [!true]string
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		_, ok := check.evalArrayLen(&ast.IntLitExpr{Name: token.Token{Value: "a"}})
		assert.Equal(t, false, ok)
	})

	t.Run("x11", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
func x(a int, b int, c int) int {
	if a < b {
		if a < c {
			return c
		}
		return a
	} else {
		return b
 }
}
`,
			},
			{
				data: `package main
func x(a int, b int, c int) int {
	if a < b {
		return b
	} else if a < c {
		return c
	} else {
		return a
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int, b int, c int) int {
	if a {
		return b
	}
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		check.checkIfStmt(nil, nil)
		check.scope = NewScope(check.pkgScope)
		check.useScope = true
		check.scope.Declare(&Symbol{
			Name: "a",
			Kind: SymVar,
			Type: TInt,
		})
		check.scope.Declare(&Symbol{
			Name: "b",
			Kind: SymVar,
			Type: TInt,
		})
		check.checkIfStmt(&ast.IfStmt{
			Condition: &ast.BinaryExpr{
				Left:     &ast.IdentExpr{Name: token.Token{Kind: token.Ident, Value: "a"}},
				Operator: token.Token{Kind: token.Lt, Value: "<"},
				Right:    &ast.IdentExpr{Name: token.Token{Kind: token.Ident, Value: "b"}},
			},
			Else: &ast.BadStmt{},
		}, nil)
		check.useScope = false
	})

	t.Run("x12", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
func x() bool {
	for {
		return false
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x() bool {
	for {
		a := false
	}
}
`,
			},
			{
				data: `package main
func x() bool {
	for {}
	return false
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int, b int) bool {
	for a < b {
		return false
	}
}
`,
			},
			{
				data: `package main
func x(a int, b int) bool {
	for a < b {
		return false
	}
	return false
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int) int {
	for a = 0;a<5;a+=1 {
		return a
	}
}
`,
			},
			{
				data: `package main
func x(a int) int {
	for a = 0;a<5;a+=1 {
		return a
	}
	return a
}
`,
			},
			{
				err: true,
				data: `package main
func x() int {
 for a := int(0);a<5;a+=1 {
   return a
 }
}
`,
			},
			{
				data: `package main
func x() int {
 for a := int(0);a<5;a+=1 {
   return a
 }
 return int(1)
}
`,
			},

			{
				err: true,
				data: `package main
func x(a int, b int) (x int, y int) {
 x = int(1)
 for a = int(0);a<5;a+=1 {
   return x, a
 }
}
`,
			},
			{
				data: `package main
func x(a int, b int) (xy int, y int) {
 xy = int(1)
 for a = int(0);a<5;a+=1 {
   return xy, a
 }
 return xy,xy
}
`,
			},
			{
				err: true,
				data: `package main
func x() int {
	for a := int("a");a<5;a+=1 {
		return a
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x() int {
	for a := int(1,2);a<5;a+=1 {
		return a
	}
}
`,
			},
			{
				data: `package main
func x() (b int) {
  for a := int(0);a<10;a+=1 {
    switch a {
      case int(1):
        for {
          break
        }
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
      case 8:
    }
  }
  return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func x(ok bool) (a int) {
	for ok {
		a = int(1)
	}
	return a
}
`,
			},
			{
				err: true,
				data: `package main
func f(run bool) (result int) {
	for i := int(0); run; i += int(1) {
		result = int(1)
	}
	return
}
`,
			},
			{
				data: `package main
func f(run bool) (result int) {
	for {
		result = int(1)
		break
	}
	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(run bool) (result int) {
	for {
		break
	}
	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) int {
	for {
		if ok {
			break
		}
		return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) int {
	for {
		if ok {
			break
		}
		result = int(1)
		break
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) int {
	result = int(1)
	for {
		if ok {
			break
		}
		break
	}
	return
}
`,
			},
			{
				data: `package main
func f(first bool) (result int) {
	for {
		if first {
			result = int(1)
			break
		} else {
			result = int(2)
			break
		}
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (result int) {
	for {
		if first {
			break
		} else {
			result = int(2)
			break
		}
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (result int) {
	for {
		if first {
			break
		}

		result = int(2)
		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (result int) {
	for {
		for {
			if first {
				break
			}

			result = int(2)
			break
		}

		return result
	}
}
`,
			},
			{
				data: `package main
func f(first bool) (result int) {
	for {
	  result = int(1)
		for {
			if first {
				break
			}

			result = int(2)
			break
		}

		return result
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f() bool {
	for {
		for {
			break
		}
	}
}
`,
			},
			{
				data: `package main
func f() (result int) {
	for {
		for {
			break
		}

		result = int(1)
		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(run bool) (result int) {
	for {}
}
`,
			},
			{
				err: true,
				data: `package main
func x(ok bool) {
	for ok {
		undefined = int(1)
	}
}
`,
			},
			{
				data: `package main
func f(run bool) (result int) {
	for result = int(1); run; run = false {}
	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(run bool) (result int) {
	for result += int(1); run; run = false {}
	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f() (result int) {
	for {
		result = int(1)
		break
		return result
	}

	return result
}
`,
			},
			{
				data: `package main
func f(ok bool) (result int) {
	result = int(1)
	for ok {
		break
	}
	return result
}
`,
			},
			{
				data: `package main
func f(ok bool) (result int) {
	result = int(1)
	for ok {}
	return result
}
`,
			},
			{
				data: `package main
func f(run bool) (result int) {
	result = int(1)

	for i := int(0); run; i += int(1) {
		break
	}

	return result
}
`,
			},
			{
				data: `package main
func f(ok bool) (result int) {
	for {
		if ok {
			return int(1)
		}

		result = int(2)
		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (result int) {
	for {
		if ok {
			return int(1)
		}

		break
	}

	return result
}
`,
			},
			{
				data: `package main
func f() (result int) {
	for {
		for {
			result = int(1)
			break
		}

		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool, second bool) (result int) {
	for {
		if first {
			result = int(1)
			break
		}

		if second {
			break
		}

		result = int(2)
		break
	}

	return result
}
`,
			},
			{
				data: `package main
func f(first bool, second bool) (result int) {
	for {
		if first {
			result = int(1)
			break
		}

		if second {
			result = int(2)
			break
		}

		result = int(3)
		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool, second bool) (result int) {
	for {
		if first {
			if second {
				break
			}

			result = int(1)
			break
		}

		result = int(2)
		break
	}

	return result
}
`,
			},
			{
				data: `package main
func f(first bool, second bool) (result int) {
	for {
		if first {
			if second {
				result = int(1)
				break
			}

			result = int(2)
			break
		}

		result = int(3)
		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (x int, y int) {
	for {
		if first {
			x = int(1)
			break
		}

		x = int(2)
		y = int(3)
		break
	}

	return
}
`,
			},
			{
				data: `package main
func f(first bool) (x int, y int) {
	for {
		if first {
			x = int(1)
			y = int(2)
			break
		}

		x = int(3)
		y = int(4)
		break
	}

	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (x int, y int) {
	x = int(1)

	for {
		if first {
			break
		}

		y = int(2)
		break
	}

	return
}
`,
			},
			{
				data: `package main
func f(first bool) (x int, y int) {
	x = int(1)
	y = int(2)

	for {
		if first {
			break
		}

		y = int(3)
		break
	}

	return
}
`,
			},
			{
				data: `package main
func f(again bool) (result int) {
	for {
		if again {
			continue
		}

		result = int(1)
		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(again bool, stop bool) (result int) {
	for {
		if again {
			continue
		}

		if stop {
			break
		}

		result = int(1)
		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (result int) {
	for {
		if first {
			break
		}

		for {
			result = int(1)
			break
		}

		break
	}

	return result
}
`,
			},
			{
				data: `package main
func f(first bool) (result int) {
	for {
		result = int(1)

		if first {
			break
		}

		for {
			result = int(2)
			break
		}

		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool, second bool) (result int) {
	for {
		if first {
			result = int(1)
		}

		if second {
			break
		}

		result = int(2)
		break
	}

	return result
}
`,
			},
			{
				data: `package main
func f(first bool, second bool) (result int) {
	for {
		result = int(1)

		if first {
			result = int(2)
		}

		if second {
			break
		}

		break
	}

	return result
}
`,
			},
			{
				data: `package main
func f(first bool, second bool) (result int) {
	for {
		if first {
			result = int(1)

			if second {
				break
			}

			break
		}

		result = int(2)
		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool, second bool, third bool) (result int) {
	for {
		if first {
			if second {
				result = int(1)
				break
			}

			if third {
				break
			}

			result = int(2)
			break
		}

		result = int(3)
		break
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (x int, y int) {
	for {
		if first {
			x = int(1)
			y = int(2)
			break
		}

		x = int(3)
		break
	}

	return
}
`,
			},
			{
				data: `package main
func f(first bool) (x int, y int) {
	for {
		if first {
			x = int(1)
			y = int(2)
			break
		}

		x = int(3)
		break
	}

	y = int(4)
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (x int, y int, z int) {
	for {
		if first {
			x = int(1)
			y = int(2)
			break
		}

		x = int(3)
		z = int(4)
		break
	}

	return
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int) (b int) {
  for {
    switch a {
      case int(1):
        continue
      case int(2):
        continue
      case int(3):
        continue
      case int(5):
        continue
    }
  }
  return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int) (b int) {
  b = a
  for {
    switch a {
      case int(1):
        return
      case int(2):
        return
      case int(3):
        return
      case int(5):
        return
    }
  }
  return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int) (b int) {
  for {
    switch a {
      case int(1):
        b = a
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
      case 8:
        break
    }
  }
  return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int) (b int) {
  for {
    switch a {
      case int(1):
        b = a
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
    }
  }
  return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int) (b int) {
  for {
    switch a {
      case int(1):
        b = a
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
    }
  }
  return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func f(x int) int {
  for {
    switch x {
    case 1:
      return x
    default:
      return x
    }
  }

  return int(0)
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int) (b int) {
  for {
    switch a {
      case int(1):
        b = a
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
      case 8:
        b = a * a
    }
  }
  return int(1)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		check.checkForStmt(nil, nil)
		check.checkForStmt(&ast.ForStmt{
			Init: &ast.BadStmt{},
		}, nil)
		check.checkForStmt(&ast.ForStmt{
			Condition: &ast.BadExpr{},
		}, nil)
		check.checkForStmt(&ast.ForStmt{
			Post: &ast.BadStmt{},
		}, nil)
	})

	t.Run("x13", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
func x(z int){
	for i := range int(5) {
		z = i
	}
}
`,
			},
			{
				data: `package main
func x(arr []int){
	for k,v := range arr {}
}
`,
			},
			{
				data: `package main
func x(arr []int){
	for _,v := range arr {}
}
`,
			},
			{
				data: `package main
func x(arr []int){
	for k,_ := range arr {}
}
`,
			},
			{
				data: `package main
func x(arr []int){
	var k int = 0
	var v int = 0
	for kk,vv := range arr {}
}
`,
			},
			{
				err: true,
				data: `package main
func x(arr []int){
	for _,_ := range arr {}
}
`,
			},
			{
				err: true,
				data: `package main
func x(){
	for _ := range int(5) {}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z string){
	for z = range 5 {
		z = i
	}
}
`,
			},
			{
				data: `package main
func x(z int){
	for z = range int(5) {}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z string){
	for _ = range 5 {}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z string){
	for z = range int(5) {
		z = i
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z string){
	for z,_ = range int(5) {
		z = i
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z string,arr []int){
	for _,z = range arr {
		z = i
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(arr []int){
	var kk int = int(0)
	var vv int32 = int32(0)
	for kk,vv = range arr {}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z int,arr []int){
	for z,z := range arr {
		z = i
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z int){
	for k,v := range float(5) {
		z = i
	}
}
`,
			},
			{
				data: `package main
func x(z []int){
	for k,v := range z {}
}
`,
			},
			{
				data: `package main
func x(z [5]int){
	for k,v := range z {}
}
`,
			},
			{
				data: `package main
func x(z map[string]int){
	for k,v := range z {}
}
`,
			},
			{
				data: `package main
func x(z hashmap[string]int){
	for k,v := range z {}
}
`,
			},
			{
				data: `package main
func x(z hashmap[string]int){
	for range z {}
}
`,
			},
			{
				data: `package main
func x(z hashmap[string]int){
	for range z {
	  break
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z hashmap[string]int){
	for range z {
	  break
		// special case that will be handled by unreachable stmt
		a := int(0)
	}
}
`,
			},
			{
				data: `package main
func x(z hashmap[string]int){
	for k,v := range z {
	  break
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z hashmap[string]int){
	for k,v := range z {
	  break
		// special case that will be handled by unreachable stmt
		a := int(0)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z hashmap[string]int){
	break
}
`,
			},
			{
				data: `package main
func x(){
 a := true
 for {
   if a {
	   break
	 }
 }
}
`,
			},
			{
				err: true,
				data: `package main
func f(x int) {
	switch x {
	case 1:
		break
	}
}
`,
			},
			{
				data: `package main
func x(z hashmap[string]int){
	for k,v := range z {
	  continue
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(z hashmap[string]int){
	for k,v := range z {
	  continue
		// special case that will be handled by unreachable stmt
		a := int(0)
	}
}
`,
			},
			{
				data: `package main
func x(){
 a := true
 for {
   if a {
	   continue
	 }
 }
}
`,
			},
			{
				err: true,
				data: `package main
func f(x int) {
	switch x {
	case 1:
		continue
	}
}
`,
			},

			{
				data: `package main
func f() (result int8) {
	for result = range int8(5) {
		return
	}

	return int8(0)
}
`,
			},
			{
				err: true,
				data: `package main
func f() int {
	const x int = int(0)
	for x = range int(5) {}
	return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func f() int {
	for x = range int(5) {}
	return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func f() int {
	const k int = int(0)
	const v int = int(0)
	for k,v = range int(5) {}
	return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func f() int {
	var k int = int(0)
	const v int = int(0)
	for k,v = range int(5) {}
	return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func f() int {
	const v int = int(0)
	for k,v = range int(5) {}
	return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func f() int {
	var k int = int(0)
	for k,v = range int(5) {}
	return int(1)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		check.checkRangeStmt(nil, nil)
		check.checkRangeStmt(&ast.RangeStmt{X: &ast.BadExpr{}}, nil)
		_, _, ok := rangeVars(TInvalid)
		assert.Equal(t, false, ok)

		check.scope = NewScope(check.pkgScope)
		check.useScope = true
		check.checkRangeStmt(&ast.RangeStmt{
			X: &ast.CallExpr{
				Callee: &ast.IdentExpr{
					Name: token.Token{Kind: token.Ident, Value: "int"},
				},
				Args: []ast.Expr{
					&ast.IntLitExpr{Name: token.Token{Kind: token.IntLit, Value: "5"}},
				},
			},
			Op: token.Token{Kind: token.Slash},
		}, nil)
		check.useScope = false
	})

	t.Run("x14", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
const x int = int(1)

func f() {
	var x int = int(2)
}
`,
			},
			{
				err: true,
				data: `package main
const k int = int(1)

func x(zz hashmap[string]int){
	for k,v := range zz {}
}
`,
			},
			{
				err: true,
				data: `package main
func x(zz hashmap[string]int){
  const ca int = int(0)
  const ca int = int(0)
}
`,
			},
			{
				err: true,
				data: `package main
func x(zz hashmap[string]int){
  var va int = int(0)
  var va int = int(0)
}
`,
			},
			{
				err: true,
				data: `package main
func x(zz hashmap[string]int,zz hashmap[string]int){
  assign := int(0)
  assign := int(0)
}
`,
			},
			{
				err: true,
				data: `package main
const k int = int(1)

func x(zz hashmap[string]int){
	for k := range zz {}
}
`,
			},
			{
				err: true,
				data: `package main
const v int = int(1)

func x(zz hashmap[string]int){
	for k,v := range zz {}
}
`,
			},
			{
				data: `package main
func f(arr []int8) int8 {
	for k,v := range arr {
		return v
	}

	return int8(0)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x15", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
func w() int {
  return int(5)
}
func b() {}
func c() {}
func x(a int) {
  switch z:=w();z {
    case a:
      b()
    case 2:
      c()
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func b() {}
func c() {}
func x(a int) int {
  switch z:=w();z {
    case z>a:
      b()
    case 2:
      c()
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x(a int) int {
  switch z {
    case z>a:
      b()
    case 2:
      c()
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func x(a int) int {
  switch z:=w();z {
    case z>a:
      b()
    case 2:
      c()
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func x(a string) int {
  switch z:=w();z {
    case a:
      b()
    case 2:
      c()
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func x(z map[string]string) int {
  switch z {
    case 1:
      b()
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func b() {}
func c() {}
func x(a int) int {
  switch z:=w();z {}
}
`,
			},
			{
				data: `package main
func x() int {
	switch {
		case 1 == 2:
			return 0
	}
	return 0
}
`,
			},
			{
				err: true,
				data: `package main
func x() int {
  switch {
    default:
    default:
    case 1 == 2:
      return 0
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x() int {
  switch {
    case "a":
      return 0
	}
}
`,
			},
			{
				err: true,
				data: `package main
func x() int {
  switch {}
}
`,
			},
			{
				data: `package main
func doA() {}
func doB() {}
func x(a int) {
  switch a {
	case 1:
		doA()
		fallthrough
	case 2:
		doB()
	}
}
`,
			},
			{
				err: true,
				data: `package main
func doA() {}
func doB() {}
func x(a int) int {
  switch a {
	case 1:
		doA()
		fallthrough
	case 2:
		doB()
	default:
	default:
	}
}
`,
			},
			{
				err: true,
				data: `package main
func doA() {}
func doB() {}
func x(a int) int {
  switch a {
	case 1:
		fallthrough
		doA()
	case 2:
		doB()
	}
}
`,
			},
			{
				err: true,
				data: `package main
func doA() {}
func x(a int) int {
  switch a {
	case 1:
		doA()
	case 2:
		fallthrough
	}
}
`,
			},
			{
				err: true,
				data: `package main
func doA() {}
func x(a int) int {
  switch a {
	case 1:
		doA()
	default:
		fallthrough
	}
}
`,
			},
			{
				err: true,
				data: `package main
func doA() {
  fallthrough
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		check.checkSwitchStmt(nil, nil)
	})

	t.Run("x16", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
type Shape sum {
  Circle(radius int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			case Rect(r):
				return r
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			default:
				return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			case 1 == 2:
				return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			case RRect(w, h):
				return w*h
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r), Rect(w, h):
				return w*h
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			case Circle(x):
				return x
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			case Rect(w):
				return w
	}
}
`,
			},
			{
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			case Rect(w, h):
				return w*h
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			case Rect(h, h):
				return h*h
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			case Rect(w, h):
				fallthrough
				return h
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
  var h int = 0
	switch s {
			case Circle(r):
				return r
			case Rect(w, h):
				return h
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(r):
				return r
			case Rect(r, h, h):
				return h*r
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case Circle(0):
				return 0
			case Rect(w, h):
				return h*r
	}
}
`,
			},
			{
				err: true,
				data: `package main
type UserID int
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case UserID(0):
				return 0
			case Rect(w, h):
				return h*r
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) int {
	switch s {
			case a.Circle(0):
				return 0
			case Rect(w, h):
				return h*r
	}
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		check.checkSwitchStmt(nil, nil)
		body := []*Symbol{
			{Name: "test", Kind: SymVar, Type: TInt},
			{Name: "test", Kind: SymVar, Type: TInt},
		}
		check.checkSwitchSumBody(nil, body, nil)
	})

	t.Run("x17", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case Red:
			return "red"
		case Blue:
			return "blue"
		case Green:
			return "green"
		case Yellow:
			return "yellow"
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case Red:
			return "red"
		case Blue:
			return "blue"
		case Green:
			return "green"
		case Yellow:
			return "yellow"
		default:
			return "yellow"
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case int(0):
			return "red"
		case Blue:
			return "blue"
		case Green:
			return "green"
		case Yellow:
			return "yellow"
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case Reddy:
			return "red"
		case Blue:
			return "blue"
		case Green:
			return "green"
		case Yellow:
			return "yellow"
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case Red:
			return "red"
		case Red:
			return "red"
		case Blue:
			return "blue"
		case Green:
			return "green"
		case Yellow:
			return "yellow"
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case Red:
			return "red"
		case Blue:
			return "blue"
		case Green:
			return "green"
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case Red:
			return "red"
		case Blue:
			return "blue"
		case Green:
			fallthrough
		case Yellow:
			return "yellow"
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case Red, Red:
			return "red"
		case Blue:
			return "blue"
		case Green:
			return "green"
		case Yellow:
			return "yellow"
	}
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x18", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func x(a int) int {
	switch a {
		case 2:
			x := int(0)
		case 2:
			x := int(0)
  }
}
`,
			},
			{
				err: true,
				data: `package main
func x(a float) int {
	switch a {
		case 2.0:
			x := int(0)
		case 2.0:
			x := int(0)
  }
}
`,
			},
			{
				err: true,
				data: `package main
func x(a string) int {
	switch a {
		case "x":
			x := int(0)
		case "x":
			x := int(0)
  }
}
`,
			},
			{
				err: true,
				data: `package main
func x(a bool) int {
	switch a {
		case true:
			x := int(0)
		case true:
			x := int(0)
  }
}
`,
			},
			{
				data: `package main
func xa() bool { return true}
func xb() bool { return false}
func x(a bool) int {
	switch a {
		case xa():
			return int(0)
		case xb():
			return int(0)
	}
	return int(0)
}
`,
			},
			{
				data: `package main
func xa() bool { return true}
func xb() bool { return false}
func x(a bool) int {
	switch {
		case 1 == 2:
			return int(0)
		case 1 == 2:
			return int(0)
	}
	return int(0)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x19", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
type A interface {}
func (a A) name() {}
`,
			},
			{
				err: true,
				data: `package main
const A int = 0
func (a A) name() {}
`,
			},
			{
				data: `package main
type A struct{}
func (a A) name() {}
`,
			},
			{
				err: true,
				data: `package main
type A struct{}
func (a A) name() {}
func (a A) name() {}
`,
			},
			{
				data: `package main
type User struct {}

func (u User) name(a string) string { return a }
func (u User) age(a int) int { return a }
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func (u User) name(a string, a string) string { return a }
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func (u User) name(u User, a string) string { return a }
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func (u User) name(a string) string { return a }
func (u User) age(a int) int { return u.namee() }
`,
			},
			{
				data: `package main
type User struct {}

func (u User) name(a string) string { return a }
func (u User) test() string { return u.name("test") }
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func (u User) name(a string) string { return a }
func (u User) test() string { return u.name() }
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func (u User) name(a string) string { return a }
func (u User) test() string { return u.name(int(0)) }
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func (u User) name(a string) (string, string) { return a }
func (u User) test() string { return u.name("a") }
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func (u User) name(a string) {}
func (u User) test() string { return u.name("a") }
`,
			},
			{
				err: true,
				data: `package main
type User struct {
	name string
}

func (u User) name() string {
	return "method"
}

func f(u User) string {
	return u.name()
}
`,
			},
			{
				data: `package main
type User struct {
	name string
}

func (u User) fname() string {
	return "method"
}

func f(u User) string {
	return u.fname()
}
`,
			},
			{
				data: `package main
type User struct {}

func (u User) name() string { return "x" }

func f(u User) {
	x := u.name()
}
`,
			},
			{
				data: `package main
type User struct {}

func (u User) name() int { return int(0) }

func f(u User) {
	x := u.name()
}
`,
			},
			{
				data: `package main
type User struct {}
type UserID int

func (u User) name() UserID { return UserID(0) }

func f(u User) {
	x := u.name()
}
`,
			},
			{
				err: true,
				data: `package main
const u int = int(1)
type User struct {}

func (u User) name() string {
	return "ok"
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x20", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
type A interface {
	X() int
	Y(a int)
	Z(b int) int
}

type UserID int
type XA struct{x int}

XA implements xxx
XB implements UserID
`,
			},
			{
				err: true,
				data: `package main
type A interface {
	X() int
	Y(a int)
	Z(b int) int
}

type XA struct{x int}
XA implements A

func X() int {
	return int(0)
}
func Y(a int) {}
func Z(a int) int {
	return a
}
`,
			},
			{
				err: true,
				data: `package main
type A interface {
	X() int
	Y(a int)
	Z(b int) int
}

type B interface {
	X() int
	Y(a int)
	Z(b int) int
}

B implements A

func (x XA) X() int {
	return int(0)
}
func (x XA) Y(a int) {}
func (x XA) Z(b int) int {
	return b
}
`,
			},
			{
				data: `package main
type A interface {
	X() int
	Y(a int)
	Z(b int) int
}

type XA struct{x int}
XA implements A

func (x XA) X() int {
	return int(0)
}
func (x XA) Y(a int) {}
func (x XA) Z(b int) int {
	return b
}
`,
			},
			{
				err: true,
				data: `package main
type A interface {
	X() int
	Y(a int)
	Z(b int) int
}

type XA struct{x int}
XA implements A

func (x XA) X() int {
	return int(0)
}
func (x XA) Y(a int) {}
func (x XA) Z(b int) (int,int) {
	return b,b
}
`,
			},
			{
				err: true,
				data: `package main
type A struct {}
type XA struct{x int}
XA implements A

func X() int {
	return int(0)
}
func Y(a int) {}
`,
			},
			{
				err: true,
				data: `package main
type A interface {
	X() int
	Y(a int)
	Z(b int) int
}

type XA struct{x int}
XA implements A

func X() int {
	return int(0)
}
func Y(a int) {}
`,
			},
			{
				err: true,
				data: `package main
type A interface {
	X() int
	Y(a int)
	Z(b int) int
}

type XA struct{x int}
XA implements A

func X() int {
	return int(0)
}
func Y(a int) {}
func Z(a int) (int,int) {
	return a
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		check.scope = NewScope(check.pkgScope)
		check.pkgScope.Declare(&Symbol{
			Name: "XA",
			Kind: SymType,
			Type: TInt,
		})
		check.checkImplementsDecl(&ast.ImplementsDecl{
			TypeName:  token.Token{Value: "XA"},
			Interface: &ast.BadType{},
		})

		check.pkgScope.Declare(&Symbol{
			Name: "XB",
			Kind: SymType,
			Type: &NamedType{
				Name:           "XB",
				UnderlyingType: &StructType{},
			},
		})

		check.checkImplementsDecl(&ast.ImplementsDecl{
			TypeName: token.Token{Value: "XB"},
			Interface: &ast.NamedType{
				Parts: []token.Token{
					{Kind: token.KWInt, Value: "int"},
				},
			},
		})

		assert.Greater(t, len(check.errors), 0)
	})

	t.Run("x21", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
const u int = int(1)
type User struct {}

func (u User) name() string {
	return "x"
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func (u User) name(u string) string {
	return u
}
`,
			},
			{
				err: true,
				data: `package main
const x int = int(1)

func f(x int) int {
	return x
}
`,
			},
			{
				err: true,
				data: `package main
const x int = int(1)

func f(a int,a int) int {
	return x
}
`,
			},
			{
				err: true,
				data: `package main
const x int = int(1)

func f() {
  var x int = int(2)
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  const x int = int(1)
  var x int = int(2)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		assert.Equal(t, false, check.declareNoShadow(nil, &Symbol{Name: "test"}, "const"))
		check.scope = NewScope(check.pkgScope)
		check.useScope = true
		assert.Equal(t, true, check.scope.Declare(&Symbol{Name: "test", Kind: SymConst}))
		assert.Equal(t, false, check.scope.Declare(&Symbol{Name: "test", Kind: SymConst}))
	})

	t.Run("x22", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
comptime const u int = "string"
`,
			},
			{
				err: true,
				data: `package main
comptime const uv int = int(1)
comptime const uv int = int(1)
`,
			},
			{
				data: `package main
comptime const uw int = int(1)
`,
			},
			{
				err: true,
				data: `package main
comptime func x()[]int{};comptime func y()[]int{}
`,
			},
			{
				err: true,
				data: `package main
comptime func x()[]int{}
comptime func x()[]int{}
`,
			},
			{
				err: true,
				data: `package main
comptime func (a User) x()(a int,b int){}
`,
			},
			{
				data: `package main
comptime const X int = int(1)
const Y int = X
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		check.comptimeDecls = append(check.comptimeDecls, &ast.BadDecl{})
		check.declareComptimeDecls()
		assert.Greater(t, len(check.errors), 0)
	})

	t.Run("x23", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
comptime const A int = B
comptime const B int = int(1)
`,
			},
			{
				err: true,
				data: `package main
func runtimeFunc() int {
	return int(1)
}

comptime const X int = runtimeFunc()
`,
			},
			{
				err: true,
				data: `package main
const a []int = []int{1,2,3}
comptime const y []int = a
`,
			},
			{
				err: true,
				data: `package main
const a []int = []int{1,2,3}
comptime const y int = a[0]
`,
			},
			{
				err: true,
				data: `package main
comptime const X int = int(1) + runtimeFunc()
`,
			},
			{
				err: true,
				data: `package main
func runtimeFunc() int {
	return int(1)
}
comptime const X int = int(1) + runtimeFunc()
`,
			},
			{
				err: true,
				data: `package main
comptime const X bool = - a
`,
			},
			{
				data: `package main
comptime const x1 int = int(1) + int(1)
comptime const x2 bool = true
comptime const x3 int = int(1) + ( int(1) * int(2) )
comptime const x4 int = - int(1) + ( int(1) * int(2) )
`,
			},
			{
				data: `package main
comptime func runtimeFunc() int {
	return int(1)
}
comptime const X int = int(1) + runtimeFunc()
`,
			},
			{
				err: true,
				data: `package main
comptime func runtimeFunc(a map[string]string) int {
	return int(1)
}
comptime const X int = int(1) + runtimeFunc()
`,
			},
			{
				err: true,
				data: `package main
comptime func runtimeFunc() []int {
  var s []int = []int{1,2,3}
	return s
}
comptime const X int = runtimeFunc()
`,
			},
			{
				data: `package main
type UserID int
comptime const X UserID = UserID(1)
`,
			},
			{
				err: true,
				data: `package main
type UserID int
const a []int = []int{1,2,3}
comptime const X UserID = UserID(a[0])
comptime const x1 UserID = UserID(true)
comptime const x2 UserID = UserID(true,true)
`,
			},
			{
				err: true,
				data: `package main
comptime const x1 int = int(1,1)
comptime const x2 int = int(true)
const a []int = []int{1,2,3}
comptime const x3 int = int(a[0])
`,
			},
			{
				err: true,
				data: `package main
func runtimeFunc() int {
	return int(1)
}

comptime func id1(x int) int {
  return x
}
comptime func id2(x int) (int,int) {
  return x
}
comptime func id3(x int, y int) (int,int) {
  return x,y
}
comptime func id4(x int) int {
  return x
}
comptime func id5(x []int) int {
  return x[0]
}
comptime func id6() {}
comptime func id5(x int) {}
comptime const x1 int = id1(runtimeValue())
comptime const x2 int = id2(runtimeValue())
comptime const x3 int = id3(1,2)
comptime const x4 int = id4("a")
const a []int = []int{1,2}
comptime const x5 int = id5(a)
comptime const x6 int = id6()
`,
			},
			{
				err: true,
				data: `package main
comptime func id() []int {
  return x
}
`,
			},
			{
				err: true,
				data: `package main
comptime func id() []int {
  return x
}
`,
			},
			{
				err: true,
				data: `package main
type IDs []int
comptime func id(x IDs) {
  return x[0]
}
`,
			},
			{
				err: true,
				data: `package main
comptime func id() []int {
  var x []int = []int{1,2}
	return x
}
comptime func id2() []int {
  const x []int = []int{1,2}
	return x
}
`,
			},
			{
				err: true,
				data: `package main
func runtimeValue() int {
	return int(1)
}
comptime func id2() int {
  var x int = runtimeValue()
	return x
}
`,
			},
			{
				err: true,
				data: `package main
func runtimeValue() bool {
	return true
}
comptime func id2() bool {
  x := runtimeValue()
	return x
}
`,
			},
			{
				err: true,
				data: `package main
func runtimeValue() bool {
	return true
}
comptime func id2() bool {
  x := false
  x = runtimeValue()
	return x
}
`,
			},
			{
				err: true,
				data: `package main
func runtimeValue() bool {
	return true
}
comptime func id2() bool {
  if runtimeValue() {
	  return true
	}
}
`,
			},
			{
				err: true,
				data: `package main
comptime func id2() bool {
  for k := range []int{1,2,3} {}
	return true
}
`,
			},
			{
				err: true,
				data: `package main
func (u User) runtimeMethod() bool {
  return false
}
comptime func id(u User) bool {
	return u.runtimeMethod()
}
`,
			},
			{
				err: true,
				data: `package main
func doSomething() {}
const X int = doSomething()
`,
			},
			{
				data: `package main
comptime func id(u int) int {
	return u
}
`,
			},
			{
				err: true,
				data: `package main
comptime func id() {}
`,
			},
			{
				err: true,
				data: `package main
type Bad struct {
    xs []int
}
comptime func id(b Bad) int {
  return b.xs[0]
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}

		check := NewChecker()
		assert.Equal(t, TInvalid, check.checkComptimeExpr(&ast.BadExpr{}, exprConfig{}))
		check.pkgScope.Declare(&Symbol{
			Name: "a",
			Kind: SymVar,
			Type: TInt,
		})
		assert.Equal(t, TInvalid, check.checkComptimeExpr(&ast.IdentExpr{
			Name: token.Token{Kind: token.KWString, Value: "a"},
		}, exprConfig{}))

		check.checkComptimeFuncDecl(&ast.FuncDecl{Name: token.Token{Value: "plop"}})
		check.pkgScope.Declare(&Symbol{
			Name: "plop",
			Kind: SymFunc,
			Type: TInt,
		})
		check.checkComptimeFuncDecl(&ast.FuncDecl{Name: token.Token{Value: "plop"}})
		check.pkgScope.Declare(&Symbol{
			Name: "zzz",
			Kind: SymConst,
			Type: TInt,
		})
		check.checkComptimeFuncDecl(&ast.FuncDecl{Name: token.Token{Value: "zzz"}})
		// check.inComptimeFunc = true
		// assert.Equal(t, TInvalid, check.checkExprInCurrentMode(&ast.SliceExpr{}))
		// check.inComptimeFunc = false

		assert.Equal(t, false, check.isValidComptimeType(nil))
	})

	t.Run("x24", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func a() {
 x := int(1)
 x +=y
}
`,
			},
			{
				err: true,
				data: `package main
func a() {
 x := int(1)
 x -=y
}
`,
			},
			{
				err: true,
				data: `package main
func a() {
 x +=y
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x25", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func a() int {
	return int(1)
}

func b() int {
	a()
}
`,
			},
			{
				err: true,
				data: `package main
func a() {}

func b() int {
	a()
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x26", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func a() int {
	return int(1)
}

func b() int {
	x := a()
}
`,
			},
			{
				data: `package main
func a() int {
	return int(1)
}

func b() int {
	return a() // comment
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) int {
	if ok {
		return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) int {
	if ok {}
}
`,
			},
			{
				data: `package main
func f(ok bool) int {
	if ok {}
	return int(0)
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool, nested bool) int {
	if ok {
		if nested {
			return int(1)
		} else {
			return int(2)
		}
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) int {
	if ok {
	} else {
		return int(0)
	}
}
`,
			},
			{
				data: `package main
func f(ok bool, okk bool) int {
	if ok {
		return int(1)
	} else if okk {
		return int(0)
	} else {
		return int(0)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool, okk bool) int {
	if ok {
		return int(1)
	} else if okk {
		return int(0)
	}
}
`,
			},
			{
				data: `package main
func f(ok bool) int {
	if ok {
		return int(1)
	}
	return int(0)
}
`,
			},
			{
				data: `package main
func f(ok bool) int {
	if ok {
		return int(1)
	} else {
		return int(0)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (a int) {
	if ok {
		a = int(1)
	} else {
		a = int(0)
	}
}
`,
			},
			{
				data: `package main
func f(ok bool) (a int) {
	if ok {
		a = int(1)
	} else {
		a = int(0)
	}
	return a
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (a int) {
	if ok {
		a = int(1)
	}
	return a
}
`,
			},
			{
				data: `package main
func f(ok bool) (a int) {
	a = int(0)
	if ok {
		a = int(1)
	}
	return a
}
`,
			},
			{
				data: `package main
func f(ok bool) (a int) {
	if ok {
		return int(1)
	} else {
		a = int(2)
	}
	return a
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (bb int) {
	if ok {
		bb = int(1)
	} else {}
	return bb
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (a int, b int) {
	b = int(0)
	if ok {
		a = int(1)
	}
	return a, b
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (a int) {
	if ok {
		return a
	}

	a = int(1)
	return a
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (a int, b int) {
	if ok {
		a = int(1)
	} else {
		b = int(1)
	}

	return a, b
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (a int, b int) {
	b = int(1)

	if ok {
		return a, b
	}

	a = int(1)
	return a, b
}
`,
			},
			{
				data: `package main
func f(ok bool) (a int) {
	if ok {
		return int(1)
	} else {
		a = int(2)
	}

	return a
}
`,
			},
			{
				data: `package main
func f(ok bool) (a int) {
	a = int(1)

	if ok {
		return a
	}

	return a
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (a int) {
	if ok {} else {
		a = int(1)
	}
	return a
}
`,
			},
			{
				data: `package main
func f(x int) (a int) {
	return x
}
`,
			},
			{
				data: `package main
func f(ok bool) (a int) {
  a = int(1)
	if ok {
	} else {
	}
  return a
}
`,
			},
			{
				data: `package main
func f(ok bool) (a int) {
	if ok {
		a = int(1)
	} else {
		return int(2)
	}
	return a
}
`,
			},
			{
				err: true,
				data: `package main
func f(ok bool) (a int, b int) {
	a = int(1)
	if ok {
	} else {
		b = int(2)
	}
	return a, b
}
`,
			},
			{
				data: `package main
func f(ok bool) (a int, b int) {
	a = int(1)
	if ok {
		b = int(2)
	} else {
		b = int(3)
	}
	return a, b
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x27", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func a() int {
	return int(1)
}

type User struct {}
func (u User) b() int {
	x := a()
}
`,
			},
			{
				data: `package main
func a() int {
	return int(1)
}

func b() int {
	return a() // comment
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) int {
	if ok {
		return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) int {
	if ok {}
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) int {
	if ok {}
	return int(0)
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool, nested bool) int {
	if ok {
		if nested {
			return int(1)
		} else {
			return int(2)
		}
	}
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) int {
	if ok {
	} else {
		return int(0)
	}
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool, okk bool) int {
	if ok {
		return int(1)
	} else if okk {
		return int(0)
	} else {
		return int(0)
	}
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool, okk bool) int {
	if ok {
		return int(1)
	} else if okk {
		return int(0)
	}
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) int {
	if ok {
		return int(1)
	}
	return int(0)
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) int {
	if ok {
		return int(1)
	} else {
		return int(0)
	}
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	if ok {
		a = int(1)
	} else {
		a = int(0)
	}
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool, a string) (a int) {
	if ok {
		a = int(1)
	} else {
		a = int(0)
	}
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	if ok {
		a = int(1)
	} else {
		a = int(0)
	}
	return a
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	if ok {
		a = int(1)
	}
	return a
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	a = int(0)
	if ok {
		a = int(1)
	}
	return a
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	if ok {
		return int(1)
	} else {
		a = int(2)
	}
	return a
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (bb int) {
	if ok {
		bb = int(1)
	} else {}
	return bb
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int, b int) {
	b = int(0)
	if ok {
		a = int(1)
	}
	return a, b
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	if ok {
		return a
	}

	a = int(1)
	return a
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int, b int) {
	if ok {
		a = int(1)
	} else {
		b = int(1)
	}

	return a, b
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int, b int) {
	b = int(1)

	if ok {
		return a, b
	}

	a = int(1)
	return a, b
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	if ok {
		return int(1)
	} else {
		a = int(2)
	}

	return a
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	a = int(1)

	if ok {
		return a
	}

	return a
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	if ok {} else {
		a = int(1)
	}
	return a
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(x int) (a int) {
	return x
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
  a = int(1)
	if ok {
	} else {
	}
  return a
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	if ok {
		a = int(1)
	} else {
		return int(2)
	}
	return a
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int, b int) {
	a = int(1)
	if ok {
	} else {
		b = int(2)
	}
	return a, b
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int, b int) {
	a = int(1)
	if ok {
		b = int(2)
	} else {
		b = int(3)
	}
	return a, b
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x28", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func f(z int) int {
	for x = range int(5) {
		return z
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f() (result int) {
    for x = range int(5) {
        result = int(1)
    }
    return
}
`,
			},
			{
				data: `package main
func f() (result int) {
    result = int(1)

    for k := range int(5) {
        result = int(2)
    }

    return
}
`,
			},
			{
				err: true,
				data: `package main
func f() int {
	for x = range int(5) {
		return int(1)
	}

	return int(2)
}
`,
			},
			{
				data: `package main
func f() int {
	var x int = int(0)
	for x = range int(5) {
		return int(1)
	}

	return int(2)
}
`,
			},
			{
				err: true,
				data: `package main
func f(z int) int {
	for i := range int(5) {
		z = i
		return z
	}
}
`,
			},
			{
				data: `package main
func f(z int) int {
	for i := range int(5) {
		z = i
	}
	return z
}
`,
			},
			{
				err: true,
				data: `package main
func f(z int) int {
	for i := range int(5) {
		z = i
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(arr []int) int {
	for k,v := range arr {}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(arr []int) int {
  var z int = int(1)
	for k,v := range arr {
	  if k == z {
		  return z
		}
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(arr []int) int {
  var z int = int(1)
	for k,v := range arr {
	  if v == z {
		  return z
		}
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(arr []int) int {
  var z int = int(1)
	for k,v := range arr {
	  if k == z {
		  break
		}
	}
}
`,
			},
			{
				data: `package main
func f(arr []int) int {
  var z int = int(1)
	for k,v := range arr {
	  if v == z {
		  break
		}
	}
	return z
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (result int) {
	for k := range int(5) {
		if first {
			result = int(1)
			break
		} else {
			result = int(2)
			break
		}
	}

	return result
}
`,
			},
			{
				data: `package main
func f(first bool) (result int) {
	result = int(1)
	for k := range int(5) {
		if first {
			result = int(1)
			break
		} else {
			result = int(2)
			break
		}
	}

	return result
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (result int) {
	for k := range int(5) {
		if first {
			break
		}

		result = int(2)
		break
	}

	return result
}
`,
			},
			{
				data: `package main
func f(arr []int) int {
	for k,v := range arr {
		if k == v {
			break
		}
	}

	return int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool) (result int) {
	for k,v := range int(5) {
		if v == int(1) {
			continue
		}

		result = int(2)
		break
	}

	return result
}
`,
			},
			{
				data: `package main
func f(first bool, arr []int) (result int) {
	result = int(1)
	for k,v := range arr {
		if first {
			continue
		}
		return
	}
	return
}
`,
			},
			{
				data: `package main
func f(first bool,arr []int) (a int, b int) {
	a = int(0)
	b = int(0)
	for k,v := range arr {
		if first {
			a = int(1)
			b = int(1)
			break
		} else {
			a = int(2)
			b = int(2)
			break
		}
	}

	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(first bool,arr []int) (a int, b int) {
	for k,v := range arr {
		if first {
			a = int(1)
			b = int(1)
			break
		}
	}

	return
}
`,
			},
			{
				data: `package main
func f() int {
	for range int(5) {}

	return int(1)
}
`,
			},
			{
				data: `package main
func f() int {
	for range int(5) {
		return int(1)
	}

	return int(2)
}
`,
			},
			{
				err: true,
				data: `package main
func f() (result int) {
	for result = range int(5) {
		return
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f() (result int) {
	for result = range int(5) {}
	return
}
`,
			},
			{
				data: `package main
func f() (result int) {
	for result = range int(5) {
		return
	}

	return int(0)
}
`,
			},
			{
				data: `package main
func f(arr []int) (a int, b int) {
	for a, b = range arr {
		return
	}

	return int(0), int(0)
}
`,
			},
			{
				err: true,
				data: `package main
func f() (result int) {
	for result = range int(0) {}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(n int) (result int) {
	for result = range n {}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(n int) (a int, b int) {
	for a = range n {
		b = int(1)
	}
	return
}
`,
			},
			{
				data: `package main
func f() (result int) {
	result = int(1)

	for result = range int(0) {}

	return
}
`,
			},
			{
				err: true,
				data: `package main
func f() (a int, b int) {
	for a = range int(5) {
		return
	}

	return int(0), int(0)
}
`,
			},
			{
				data: `package main
func f() (a int, b int) {
	b = int(1)

	for a = range int(5) {
		return
	}

	return int(0), b
}
`,
			},
			{
				err: true,
				data: `package main
func f() int {
	for k,v := range int8(5) {
		return k
	}

	return int(0)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x29", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func f(a int) int {
	switch a {
		case 1:
		case 2:
			x := int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch a {
		case 1:
		case 2:
			return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch a {
		case 1:
		default:
			x := int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch a {
	case 1:
		return int(1)
	case 2:
		return int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch a {
		case 1:
		default:
			return int(1)
	}
}
`,
			},
			{
				data: `package main
func f(a int) int {
	switch a {
		case 1:
		case 2:
			return int(1)
	}
	return int(1)
}
`,
			},
			{
				data: `package main
func f(a int) int {
	x := int(1)
	switch a {
		case 1:
		case 2:
			return int(1)
	}
	return x
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch a {
		case 1:
			x := int(1)
		case 2:
			return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch a {
		case 1:
			x := int(1)
		case 2:
			return int(0), int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch a {
		case 1:
			x := int(1)
		case 2:
			return int(0), int(1)
	}
	return int(0)
}
`,
			},
			{
				data: `package main
func f(a int) (b int, c int) {
  b = int(1)
	switch a {
		case 1:
			x := int(1)
		case 2:
			return int(0), int(1)
	}
	return b, int(0)
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func f() int {
	switch z:=w();z {
		case 1:
		case 2:
			x := int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func f() int {
	switch z:=w();z {
		case 1:
		case 2:
			return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func f() int {
	switch z:=w();z {
		case 1:
		default:
			x := int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func f() int {
	switch z:=w();z {
		case 1:
		default:
			return int(1)
	}
}
`,
			},
			{
				data: `package main
func w() int {
  return int(5)
}
func f() int {
	switch z:=w();z {
		default:
			return int(1)
	}
}
`,
			},
			{
				data: `package main
func w() int {
  return int(5)
}
func f() int {
	switch z:=w();z {
		case 1:
		case 2:
			return int(1)
	}
	return int(1)
}
`,
			},
			{
				data: `package main
func w() int {
  return int(5)
}
func f() int {
	x := int(1)
	switch z:=w();z {
		case 1:
		case 2:
			return int(1)
	}
	return x
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func f() int {
	switch z:=w();z {
		case 1:
			x := int(1)
		case 2:
			return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func f() (b int, c int) {
	switch z:=w();z {
		case 1:
			x := int(1)
		case 2:
			return int(0), int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func f() (b int, c int) {
	const z int = int(1)
	switch z=w();z {
		case 1:
			x := int(1)
		case 2:
			return int(0), int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func f() (b int, c int) {
	switch b=w();b {
		case 1:
			x := int(1)
		case 2:
			return int(0), int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
  return int(5)
}
func f() (b int, c int) {
	switch z:=w();z {
		case 1:
			x := int(1)
		case 2:
			return int(0), int(1)
	}
	return int(0)
}
`,
			},
			{
				data: `package main
func w() int {
  return int(5)
}
func f() (b int, c int) {
	b = int(1)
	switch z:=w();z {
		case 1:
			x := int(1)
		case 2:
			return int(0), int(1)
	}
	return b, int(0)
}
`,
			},
			{
				data: `package main
func w() int {
  return int(5)
}
func f(a int) (b int, c int) {
	b = int(1)
	switch z:=w();z {
		case 1:
			x := int(1)
		case 2:
			return int(0), int(1)
	}
	return b, int(0)
}
`,
			},
			{
				data: `package main
func f(a int) (b int, c int) {
	b = int(0)
	switch {
		case a == 1:
			x := int(1)
	}
	return b, int(0)
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	b = int(0)
	switch {
		case a == 1:
			x := int(1)
		case a == 2:
			x := int(2)
	}
}
`,
			},
			{
				data: `package main
func f(a int) (b int) {
	switch {
		case a == 1:
			return int(1)
		case a == 2:
			fallthrough
		default:
			return int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	b = int(0)
	switch {
		case a == 1:
			return b, int(1)
		default:
			x := int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	b = int(1)
	switch a {
	case 1:
		x := int(1)
	case 2:
		return int(0), int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch {
	case a == 1:
		x := int(1)
	case a == 2:
		x := int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch {
	case a == 1:
		return b, int(1)
	default:
		x := int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	b = int(0)
	switch {
	case a == 1:
		return b, int(1)
	default:
		switch {
		case a == 1:
			return b, int(1)
		default:
			x := int(2)
		}
	}
}
`,
			},
			{
				data: `package main
func f(a int) (b int, c int) {
	b = int(0)
	switch {
	case a == 1:
		return b, int(1)
	default:
		switch {
		case a == 1:
			return b, int(1)
		default:
			return int(1),int(2)
		}
	}
}
`,
			},
			{
				data: `package main
func f(a int) int {
	switch a {
	case 1:
		return int(1)
	default:
		return int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch a {
	case 1:
		return int(1)
	default:
		x := int(2)
	}
}
`,
			},
			{
				data: `package main
func f(a int, ok bool) int {
	switch a {
	case 1:
		if ok {
			return int(1)
		} else {
			return int(2)
		}
	default:
		return int(3)
	}
}
`,
			},
			{
				data: `package main
func f(a int, ok bool) int {
	switch a {
	case 1:
		fallthrough
	default:
		return int(1)
	}
}
`,
			},
			{
				data: `package main
func f(a int, ok bool) int {
	switch a {
	case 1:
		fallthrough
	case 2:
		fallthrough
	default:
		return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int, ok bool) int {
	switch a {
	case 1:
		fallthrough
	case 2:
		x := true
	case 3:
		fallthrough
	default:
		return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int, ok bool) int {
	switch a {
	case 1:
		fallthrough
	case 2:
		return int(1)
	case 3:
		fallthrough
	case 4:
		x := true
	default:
		return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int, ok bool) int {
	switch a {
	default:
		return int(1)
	case 1:
		fallthrough
	case 2:
		return int(1)
	case 3:
		fallthrough
	case 4:
		x := true
	}
}
`,
			},
			{
				data: `package main
func f(a int, ok bool) int {
	switch a {
	case 1:
		switch a {
		case 1:
			return int(2)
		default:
			return int(3)
		}
	default:
		return int(3)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int, b int) int {
	switch a {
	case 1:
		switch b {
		case 1:
			x := int(2)
		default:
			return int(3)
		}
	default:
		return int(3)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int, b int) int {
	switch a {
	case 1:
		switch b {
		case 1:
			x := int(2)
		case 2:
			y := int(3)
		}
	default:
		return int(3)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch {
	case a == 1:
		return int(1)
	case a == 2:
		return int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch {
	case a == 1:
		fallthrough
	case a == 2:
		return int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch {
	case a == 1:
		b = int(1)
	case a == 2:
		return int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch {
	case a == 1:
		b = int(1)
	default:
		return int(2)
	}
}
`,
			},
			{
				data: `package main
func f(a int) (b int) {
	switch {
	case a == 1:
		b = int(1)
	default:
		return int(2)
	}
	return
}
`,
			},
			{
				data: `package main
func f(a int) (b int) {
	switch {
	case a == 1:
		return int(1)
	default:
		return int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch a {
	case 1:
		x := true
	case 2:
		fallthrough
	default:
		return int(1)
	}
}
`,
			},
			{
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		b = int(1)
	default:
		b = int(2)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		b = int(1)
	}
	return
}
`,
			},
			{
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		return int(1)
	default:
		b = int(2)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) int {
	switch a {
	default:
		x := true
	case 1:
		return int(1)
	}
}
`,
			},
			{
				data: `package main
func f(a int) int {
	switch a {
	case 1:
		return int(1)
	case 2:
		fallthrough
	default:
		return int(2)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		b = int(1)
	case 2:
		x := true
	default:
		return int(2)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		b = int(1)
		return int(1)
	default:
		x := true
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int,c int) {
	switch a {
	case 1:
		b = int(1)
		c = int(1)
	default:
		x := true
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func w() int {
	return int(1)
}

func f() int {
	switch z=w(); z {
	default:
		return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int,c int) {
	switch {
	case a == 1:
		b = int(1)
		c = int(1)
	default:
		x := true
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int,c int) {
	switch {
	case a == 1:
		b = int(1)
		c = int(1)
	case a == 2:
		fallthrough
	case a == 3:
		fallthrough
	default:
		x := true
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int,c int) {
	switch {
	case a == 1:
		b = int(1)
		c = int(1)
	case a == 2:
		fallthrough
	case a == 3:
		fallthrough
	case a == 4:
		x := true
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int,c int) {
	switch {
	case a == 1:
		b = int(1)
		c = int(1)
	case a == 2:
		fallthrough
	case a == 3:
		fallthrough
	case a == 4:
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int,c int) {
	switch {
	case a == 1:
		return int(1), int(1)
	case a == 2:
		fallthrough
	default:
		return int(1)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		x := true
	default:
		b = int(2)
	}
	return
}
`,
			},
			{
				data: `package main
func f(a int) (b int, c int) {
	switch a {
	case 1:
		b = int(1)
	default:
		b = int(2)
	}
	return b, int(0)
}
`,
			},
			{
				data: `package main
func f(a int) (c int, b int) {
	switch a {
	case 1:
		b = int(1)
	default:
		b = int(2)
	}
	return int(0), b
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int, ok bool) int {
	switch a {
	case 1:
		if ok {
			return int(1)
		} else {
			return int(2)
		}
		x := true
	default:
		return int(3)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int, ok bool) int {
	switch a {
	case 1:
		if ok {
			return int(1)
		} else {
			return int(2)
		}
		x := true
		y := true
	default:
		return int(3)
	}
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch a {
	case 1:
		b = int(1)
	default:
		c = int(2)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		return int(1)
	case 2:
		x := true
	default:
		b = int(2)
	}
	return
}
`,
			},
			{
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		fallthrough
	default:
		b = int(2)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int, ok bool) (b int) {
	switch a {
	case 1:
		if ok {
			return int(1)
		} else {
			return int(2)
		}
		fallthrough
	default:
		b = int(2)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		x := true
	case 2:
		return int(1)
	default:
		b = int(2)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		x := true
	case 2:
		fallthrough
	default:
		b = int(2)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		b = int(1)
	default:
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		return int(1)
	case 2:
	default:
		b = int(2)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch a {
	case 1:
		c = int(1)
	case 2:
		return int(1), int(2)
	default:
		b = int(3)
		c = int(4)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch a {
	case 1:
		c = int(1)
	case 2:
		fallthrough
	default:
		b = int(2)
		c = int(3)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch a {
	case 1:
		b = int(1)
		c = int(2)
	default:
		b = int(3)
	}
	return
}
`,
			},
			{
				data: `package main
func f(a int) (b int) {
	switch a {
	case 1:
		return int(1)
	case 2:
		return int(2)
	default:
		b = int(3)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch a {
	case 1:
		b = int(1)
	case 2:
		c = int(2)
	default:
		b = int(3)
		c = int(4)
	}
	return
}
`,
			},
			{
				data: `package main
func f(a int) (b int, c int) {
	b = int(1)
	switch a {
	case 1:
		c = int(2)
	default:
		c = int(3)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f(a int) (b int, c int) {
	switch a {
	case 1:
		c = int(1)
	case 2:
		b = int(1)
		return int(1), int(2)
	default:
		b = int(2)
	}
	return b, int(0)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x30", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case Red:
			return "red"
		case Blue:
			return "blue"
		case Green:
			return "green"
		case Yellow:
			return "yellow"
	}
}
`,
			},
			{
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	b := "red"
	switch l {
		case Red:
			b = "red"
		case Blue:
			b = "blue"
		case Green:
			b = "green"
		case Yellow:
			b = "yellow"
	}
	return b
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
		case Red:
		case Blue:
			return "blue"
		case Green:
			return "green"
		case Yellow:
			return "yellow"
	}
}
`,
			},
			{
				data: `package main
type Color enum {
  Red;Blue;Green;Yellow
}

func action(l Color) (b string) {
	switch l {
		case Red:
			b = "red"
		case Blue:
			b = "blue"
		case Green:
			b = "green"
		case Yellow:
			b = "yellow"
	}
	return b
}
`,
			},
			{
				data: `package main
type Color enum {
	Red;Blue;Green;Yellow
}

func action(l Color) string {
	switch l {
	case Red:
		return "red"
	case Blue:
		return "blue"
	case Green:
		return "green"
	case Yellow:
		return "yellow"
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
	Red;Blue;Green;Yellow
}

func action(l Color, ok bool) string {
	switch l {
	case Red:
		return "red"
	case Blue:
		return "blue"
	case Green:
		return "green"
	case Yellow:
		if ok {
			return "yellow"
		} else {
			return "green"
		}
		x := foo()
	}
}
`,
			},
			{
				data: `package main
type Color enum {
	Red;Blue;Green;Yellow
}

func action(l Color) (b string) {
	switch l {
	case Red:
		b = "red"
		return
	case Blue:
		b = "blue"
		return
	case Green:
		b = "green"
		return
	case Yellow:
		b = "yellow"
		return
	}
}
`,
			},
			{
				data: `package main
type Color enum {
	Red;Blue;Green;Yellow
}

func action(l Color) (a string, b string) {
	switch l {
	case Red:
		a = "a"
		b = "b"
	case Blue:
		a = "a"
		b = "b"
	case Green:
		a = "a"
		b = "b"
	case Yellow:
		a = "a"
		b = "b"
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
	Red;Blue;Green;Yellow
}

func action(l Color) (b string) {
	switch l {
	case Red:
		b = "red"
		return
	case Blue:
		return
	case Green:
		return
	case Yellow:
		return
	}
}
`,
			},
			{
				err: true,
				data: `package main
type Color enum {
	Red;Blue;Green;Yellow
}

func action(l Color, x string) (a string, b string) {
	switch l {
	case Red:
		a = "a"
		b = "b"
	case Blue:
		a = "a"
		x = "blue"
	case Green:
		a = "a"
		b = "b"
	case Yellow:
		a = "a"
		b = "b"
	}
	return
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x31", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
type Shape sum {
  Circle(radius int)
}

func describe(s Shape) (b int) {
	switch s {
			case Circle(r):
				return r
	}
}
`,
			},
			{
				data: `package main
type Shape sum {
  Circle(radius int)
}

func describe(s Shape) (b int) {
	switch s {
			case Circle(r):
				b = r
				return
	}
}
`,
			},
			{
				data: `package main
type Shape sum {
  Circle(radius int)
}

func describe(s Shape) (b int) {
	switch s {
			case Circle(r):
				b = r
	}
	return
}
`,
			},
			{
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) (b int, c int) {
	switch s {
			case Circle(r):
				return r, int(0)
			case Rect(w, h):
				return w*h, int(1)
	}
}
`,
			},
			{
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) (b int, c int) {
	switch s {
			case Circle(r):
				b = r
				c = int(0)
			case Rect(w, h):
				b = w*h
				c = int(1)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) (b int, c int) {
	switch s {
			case Circle(r):
				b = r
				c = int(0)
			case Rect(w, h):
				b = w*h
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) (b int, c int) {
	switch s {
			case Circle(r):
				b = r
				c = int(0)
			case Rect(w, h):
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape, ok bool) (b int, c int) {
	switch s {
			case Circle(r):
				b = r
				c = int(0)
			case Rect(w, h):
				if ok {
					return w*h, int(1)
				} else {
					return int(0), int(1)
				}
				x := int(5)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
}

func describe(s Shape) int {
	switch s {
		case Circle(r):
			return r
	}

	x := int(5)
	return x
}
`,
			},
			{
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) (b int, c int) {
	switch s {
		case Circle(r):
			return r, int(0)

		case Rect(w, h):
			b = w*h
			c = int(1)
	}
	return
}
`,
			},
			{
				err: true,
				data: `package main
type Shape sum {
	Circle(radius int)
	Rect(w int, h int)
}

func describe(s Shape) (b int, c int) {
	switch s {
		case Circle(r):
			return r, int(0)

		case Rect(w, h):
			b = w*h
	}
	return
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("dummy_resolved_symbol", func(t *testing.T) {
		assert.Equal(t, ResolvedSymbol{}, resolvedSymbol(nil, resolvedSymbolConfig{}))
	})

	t.Run("x32", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
  _,_ := test()
}
`,
			},
			{
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
	a,_ := test()
}
`,
			},
			{
				err: true,
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
  _,_ := test(),test()
}
`,
			},
			{
				err: true,
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
	a,b,c := test()
}
`,
			},
			{
				data: `package main
func f() {
  a,b := int(0), int(1)
}
`,
			},
			{
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
	_,_ = test()
}
`,
			},
			{
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
  a := int(0)
  a,_ = test()
}
`,
			},
			{
				err: true,
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
  _,_ = test(),test()
}
`,
			},
			{
				err: true,
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
  a,b,c := int(0),int(1),int(2)
  a,b,c = test()
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  a,b := int(0),int(1),int(2)
}
`,
			},
			{
				err: true,
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
  a,b,c := test()
}
`,
			},
			{
				data: `package main
func f() {
  a,b,c := int(0),int(1),int(2)
  a,b = int(0), int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  const a int = int64(0)
  b := int(1)
  a,b = int(0), int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  a,b := int(0), 1
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  a,b := int(0), int(0)
  a,b := int(0), int(0)
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  a,b := int(0), f1()
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  a,a := int(0), int(1)
}
`,
			},
			{
				err: true,
				data: `package main
func test(a int) (int, int) {
  return int(0), int(1)
}

func f() {
  a := int(0)
  a,_ = test(int(0), int(1))
}
`,
			},
			{
				err: true,
				data: `package main
func test(a int) (int, int) {
  return int(0), int(1)
}

func f() {
  a,_ := test(int(0), int(1))
}
`,
			},
			{
				err: true,
				data: `package main
func test(a int) (int, int) {
  return int(0), int(1)
}

func f() {
  a,b = test(int(0))
}
`,
			},
			{
				err: true,
				data: `package main
func test(a int) (int, int) {
  return int(0), int(1)
}

func f() {
  const a int = int(0)
  const b int = int(0)
  a,b = test(int(0))
}
`,
			},
			{
				err: true,
				data: `package main
func test(a int) (int, int) {
  return int(0), int(1)
}

func f() {
  var a int64 = int64(0)
  var b int = int(0)
  a,b = test(int(0))
}
`,
			},
			{
				err: true,
				data: `package main
func test(a int) (b int, c int) {
  return int(0), int(1)
}

func f() {
  var a int64 = int64(0)
  var b int = int(0)
  a,b = test(int(0))
}
`,
			},
			{
				data: `package main
func test(a float64) (b float64) {
  b = a*float64(2)
  return
}

func f() {
  var a float64 = float64(0)
  a = test(float64(0))
}
`,
			},
			{
				err: true,
				data: `package main
func test(a int) (b int, c int) {
  b = int(0)
  c = int(1)
  return
}

func f() (b int, c int) {
  a := int(0)
  b := int(0)
  a,b = test(int(0))
	return
}
`,
			},
			{
				data: `package main
func test(a int) (b int, c int) {
  b = int(0)
  c = int(1)
  return
}

func f() (a int, b int) {
  a,b = test(int(0))
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f() (a int, b int) {
  a, b = int(1)
	return
}
`,
			},
			{
				err: true,
				data: `package main
func f() (a int, b int) {
  x := int(1)
  a, b = x
	return a, b
}
`,
			},
			{
				err: true,
				data: `package main
func f() (a int, b int) {
  x := int(1)
  b = int(1)
  a, b = x
	return a, b
}
`,
			},
			{
				err: true,
				data: `package main
func f() (c int, d int) {
  x := int(1)
  a, b := x
	return a, b
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) f(ok bool) (a int) {
	a = int(1)
	return
}

func f() (c int, d int) {
  x := int(1)
  a, b := x
	return a, b
}
`,
			},
			{
				data: `package main
type User struct {}

func (u User) name(a string, b int32) (string, int32 ) { return a, b }
func (u User) test() { 
  a, b := u.name("test", int32(10)) 
  a, b = u.name("test", int32(10)) 
}
`,
			},
			{
				err: true,
				data: `package main
func main() {
  a, b := int(0), int(2), int(3) 
}
`,
			},
			{
				data: `package main
func f() (int, int) { return int(0), int(1) }
func g() string     { return "a" }
func main() {
  a, b := f,g
}
`,
			},
			{
				data: `package main
func foo() (string, int) { return "yes", int(1) }
func bar() (string, int) {
  return foo()
}
`,
			},
			{
				err: true,
				data: `package main
func foo() (string, string, int) { return "yes", "no", int(1) }
func bar() (string, int) {
  return foo()
}
`,
			},
			{
				err: true,
				data: `package main
func foo() (string, string) { return "yes", "no" }
func bar() (string, int) {
  return foo()
}
`,
			},
			{
				err: true,
				data: `package main
func foo(a string) (string, int) { return "yes", int(1) }
func bar() (string, int) {
  return foo()
}
`,
			},
			{
				data: `package main
func foo(a string) (string, int) { return "yes", int(1) }
func bar() (string, int) {
  return foo("test")
}
`,
			},
			{
				err: true,
				data: `package main
func foo() (int, int) {
  return int(1), int(2), int(3)
}
`,
			},
			{
				err: true,
				data: `package main
func foo() (int, int, int) {
    return int(1), int(2)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			for _, v := range check.errors {
				fmt.Println(v.Err.Error())
			}
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x33", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
type User struct {}
func (u User) name(a string, b int32) (string, int32 ) { return a, b }
func (u User) test() {
  u.name("test", int32(10))
}
	`,
			},
			{
				data: `package main
type User struct {}
func (u User) name(a string, b int32) (string, int32 ) { return a, b }
func (u User) test() {
  a,b := u.name("test", int32(10))
}
	`,
			},
			{
				err: true,
				data: `package main
type test interface {
	foo() string
}
func f(u test) {
	u.foo()
}
`,
			},
			{
				data: `package main
type test interface {
	foo() string
}
func f(u test) {
	a := u.foo()
}
`,
			},
			{
				err: true,
				data: `package main
type test interface {
	foo
}
func f(u test) {
	x := u.foo()
}
`,
			},
			{
				err: true,
				data: `package main
type Reader interface {
  read() string
}

func f(r Reader) {
  fn := r.read
  x := fn()
}
`,
			},
			{
				data: `package main
type User struct {}
func (u User) save() {}
func f(u User) {
  u.save()
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) save(a int) {}
func f(u User) {
  u.save()
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}
func (u User) save() {}
func f(u User) {
  fn := u.save
}
`,
			},
			{
				err: true,
				data: `package main
type Writer interface {
  write(v string)
}

func f(w Writer) {
  w.write(int(123))
}
`,
			},
			{
				data: `package main
type ID int
func (id ID) reset() {}
func f(id ID) {
  id.reset()
}
`,
			},
			{
				err: true,
				data: `package main
type ID int
func (id ID) reset() int { return int(10_000)}
func f(id ID) {
  id.reset()
}
`,
			},
			{
				err: true,
				data: `package main
func w() (int, float) {
  return int(5), float(5)
}
func b() {}
func c() {}
func x(a int) {
  switch z:=w();z {
    case a:
      b()
    case 2:
      c()
  }
}
`,
			},
			{
				err: true,
				data: `package main
type User int
func (u User) foo() {}
func test(u User) {
  f := (u.foo)
}
`,
			},
			{
				err: true,
				data: `package main
func test(x int) {
  int64(x)
}
`,
			},
			{
				err: true,
				data: `package main
type UserID int
func f(x int) {
    UserID(x)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			for _, v := range check.errors {
				fmt.Println(v.Err.Error())
			}
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x34", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func foo(m map[string]string) (a int, b map[string]string) {
  return "yes",m
}

func bar() {
  var x map[string]string = make(map[string]string)
  a, b := foo(x)
}
`,
			},
			{
				data: `package main
func foo(m map[string]string) (a string, b map[string]string) {
  return "yes",m
}

func bar() {
  var x map[string]string = make(map[string]string)
  a, b := foo(x)
  b["a"] = "b"
}
`,
			},
			{
				data: `package main
func foo(m map[string]string) (a string, b map[string]string) {
	return "yes",m
}

func bar() {
  var x map[string]string = make(map[string]string, uint(10))
  a, b := foo(x)
  b["a"] = "b"
}
`,
			},
			{
				err: true,
				data: `package main
func foo(m map[string]string) (a string, b map[string]string) {
  return "yes",m
}

func bar() {
  var x map[string]string = make(map[string]string, uint(10))
  a, b := foo(x)
  b[uint(1)] = "b"
}
`,
			},
			{
				err: true,
				data: `package main
func foo(m map[string]string) (a string, b map[string]string) {
  return "yes",m
}

func bar() {
  var x map[string]string = make(map[string]string, "test")
  a, b := foo(x)
  b["a"] = "b"
}
`,
			},
			{
				err: true,
				data: `package main
func foo(m hashmap[string]string) (a int, b hashmap[string]string) {
  return "yes",m
}

func bar() {
  var x hashmap[string]string = make(hashmap[string]string)
  a, b := foo(x)
}
`,
			},
			{
				data: `package main
func foo(m hashmap[string]string) (a string, b hashmap[string]string) {
  return "yes",m
}

func bar() {
  var x hashmap[string]string = make(hashmap[string]string)
  a, b := foo(x)
  b["a"] = "b"
}
`,
			},
			{
				err: true,
				data: `package main
func bar() {
  var a map[float64]string = make(map[float64]string)
  a[float64(1.0)] = "b"
}
`,
			},
			{
				err: true,
				data: `package main
const xx hashmap[string]string = make(hashmap[string]string)
`,
			},
			{
				err: true,
				data: `package main
func bar() {
  const x hashmap[string]string = make(hashmap[string]string)
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  var x map[string]string = make(map[string]string)
  x["a"] = "b"
  const y map[string]string = x
}
`,
			},
			{
				err: true,
				data: `package main
type UsersByID map[int]string

func f(m UsersByID) string {
  return m[int(1)]
}
`,
			},
			{
				data: `package main
type UsersByID map[int]string

func f(m UsersByID) (string,bool) {
  return m[int(1)]
}
`,
			},
			{
				err: true,
				data: `package main
type UserID int

func f() {
    var m map[UserID]string = make(map[UserID]string, uint(10))
    var id UserID = UserID(1)
    m[id] = "yes"
    x := m[id]
}
`,
			},
			{
				err: true,
				data: `package main

func f() {
    var m map[string]string = make(map[string]string, uint(10))
    m["id"] = "yes"
    x := m["id"]
    var y string = m["id"]
}
`,
			},
			{
				err: true,
				data: `package main

func f() {
    var m map[string]string = make(map[string]string, uint(10))
    m["id"] = "yes"
    x, ok := m["id"]
    var y string = m["id"]
}
`,
			},
			{
				data: `package main
func f(m map[string]string) string {
  x, ok := "", false
  x, ok = m["x"]
  if ok {
    return x
  }
  return ""
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) string {
  x, ok := "", false
  x, _ = m["x"]
  return ""
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) string {
  x, ok := "", false
  _, _ = m["x"]
  return ""
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) string {
  x, _ := m["x"]
  return ""
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) string {
  _, _ := m["x"]
  return ""
}
`,
			},
			{
				data: `package main
func f(m map[string]string) string {
  x, ok := "", false
  _, ok = m["x"]
  return ""
}
`,
			},
			{
				data: `package main
func f(m map[string]string) string {
  const x string = "test"
  var ok bool = false
  _, ok = m["x"]
  return ""
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) string {
  var x string = "test"
  const ok string = "test"
  _, ok = m["x"]
  return ""
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) string {
  var x string = "test"
  var ok string = "test"
  _, ok = m["x"]
  return ""
}
`,
			},
			{
				data: `package main
func f(m map[string]string) (string, bool) {
  return m["x"]
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) (int, bool) {
  return m["x"]
}
`,
			},
			{
				err: true,
				data: `package main
func f(m map[string]string) {
  const x map[string]string = m
}
`,
			},
			{
				err: true,
				data: `package main
type Users map[string]string
const x Users = f()

func f() Users {
  var m Users = make(Users)
  return m
}
`,
			},
			{
				err: true,
				data: `package main
const x map[string]string = f()

func f() map[string]string {
  var m map[string]string = make(map[string]string)
  return m
}
`,
			},
			{
				err: true,
				data: `package main

func foo(a string) {}
func bar() {
  var m hashmap[string]string=make(hashmap[string]string)
  m["a"]="b"
  foo(m["a"])
}
`,
			},
			{
				err: true,
				data: `package main

func f() {
    var m hashmap[string]string = make(hashmap[string]string, uint(10))
    m["id"] = "yes"
    x := m["id"]
    var y string = m["id"]
}
`,
			},
			{
				err: true,
				data: `package main

func f() {
    var m hashmap[string]string = make(hashmap[string]string, uint(10))
    m["id"] = "yes"
    x, ok, z := m["id"], "z"
}
`,
			},
			{
				err: true,
				data: `package main

func f() (string, bool, string) {
    var m hashmap[string]string = make(hashmap[string]string, uint(10))
    m["id"] = "yes"
    return m["id"], "z"
}
`,
			},
			{
				err: true,
				data: `package main

func f() (string, bool, string) {
    var m hashmap[string]string = make(hashmap[string]string, uint(10))
    m["id"] = "yes"
    return m["id"], "z"
}
`,
			},
			{
				data: `package main
func f(m map[string]string) (string, bool) {
  x, ok := "", false
  x, ok = m["x"]
  return x, ok
}
`,
			},
			{
				data: `package main
func f(m map[string]string) (x string, ok bool) {
  x, ok = m["x"]
  return
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  var x string = ""
  var ok bool = false
  var m map[string]string = make(map[string]string)
  x, ok = m["a"], true
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  var m map[string]string = make(map[string]string)
  x, ok := m["a"], true
}
`,
			},
			{
				err: true,
				data: `package main
func f() (string, bool) {
  var m map[string]string = make(map[string]string)
  return m["a"], true
}
`,
			},
			{
				data: `package main
func f() map[string]string {
  m := make(map[string]string)
  return m
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x35", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
type UserID []string
func f() UserID {
  m := make(UserID, uint(5))
  return m
}
`,
			},
			{
				err: true,
				data: `package main
func foo(s []int, i int) int {
    return s[-1]
}
`,
			},
			{
				err: true,
				data: `package main
func foo(s []int, i int) int {
  return s[-int(1)]
}
`,
			},
			{
				err: true,
				data: `package main
func foo(s []int, i int) int {
  return s[-float(1)]
}
`,
			},
			{
				data: `package main
func foo(s []int, i int) int {
  return s[1]
}
`,
			},
			{
				err: true,
				data: `package main
func foo(s [3]int, i int) int {
  return s[-1]
}
`,
			},
			{
				err: true,
				data: `package main
func foo(s [3]int, i int) int {
  return s[-int(1)]
}
`,
			},
			{
				data: `package main
func foo(s [3]int, i int) int {
  return s[1]
}
`,
			},
			{
				data: `package main
func foo(s [3]int, i int) int {
  return s[int(1)]
}
`,
			},
			{
				err: true,
				data: `package main
func foo(s [3]int, i int) int {
  return s[int(1,2)]
}
`,
			},
			{
				err: true,
				data: `package main
func foo(s [-3]int, i int) int {
  return s[1]
}
`,
			},
			{
				err: true,
				data: `package main
func foo() int {
  s := [-3]int{1,2,3}
  return s[1]
}
`,
			},
			{
				err: true,
				data: `package main
func foo() int {
  s := [3]int{1,2,3}
  return s[5]
}
`,
			},
			{
				err: true,
				data: `package main
func foo() int {
  s := [3]int{1,2,3}
  return s[3]
}
`,
			},
			{
				err: true,
				data: `package main
func foo() int {
  s := [float(3)]int{1,2,3}
  return s[1]
}
`,
			},
			{
				err: true,
				data: `package main
type UserID []string
func (x UserID) f() UserID {
  return x
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x36", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
type UserID []string
func (x UserID) f() UserID {
  return x
}
`,
			},
			{
				err: true,
				data: `package main
type UserID [5]string
func (x UserID) f() UserID {
  return x
}
`,
			},
			{
				err: true,
				data: `package main
type UserID map[string]string
func (x UserID) f() UserID {
  return x
}
`,
			},
			{
				err: true,
				data: `package main
type UserID hashmap[string]string
func (x UserID) f() UserID {
  return x
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x37", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
type User struct {
  name string
  age  int
}

type Person User
func f(p Person) string {
  return p.name
}
`,
			},
			{
				data: `package main
type User struct {
  name string
}

type Person User
func f(p Person) string {
  (p).name = "x"
  return p.name
}
`,
			},
			{
				data: `package main
type User struct {
  name string
}

func f() string {
  type Person User
  p := Person{name: "zzz"}
  (p).name = "x"
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func f() User {
  u := User{}
  return u
}
func g() string {
  f().name = "test"
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  age  int
}

func f() User {
  u := User{}
  return u
}
func g() string {
  f().name = "test"
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  age  int
}

func f() User {
  u := User{name: "test",name: "test", age: int(0)}
  return u
}
func g() string {
  f().name = "test"
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  height int
}

func f() User {
  u := User{name: "test", age: int(0)}
  return u
}
func g() string {
  f().name = "test"
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  age  int
}

func f() User {
  u := User{name: "test",name: "test"}
  return u
}
func g() string {
  f().name = "test"
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  age  int
}

func f() User {
  u := User{name: "test",x: "test", age: int(0)}
  return u
}
func g() string {
  f().name = "test"
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  age  int
}

func f() User {
  u := User{name: "test", age: int(0)}
  return u
}
func g() string {
  f().name = "test"
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  age  int
}

func f() User {
  u := User{name: "test", age: int64(0)}
  return u
}
func g() string {
  f().name = "test"
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  u := User{name: "test", age: int64(0)}
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func f() User {
  return User{}
}
func g() string {
  f().name = "test"
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  age  int
}

func f() User {
  const u User = User{name: "test", age: int(0)}
  u.name = "x"
  return u
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  age  int
}

func f() User {
  u := User{name: "test"}
  return u
}
`,
			},
			{
				err: true,
				data: `package main
type ID int

func f() ID {
  return ID{}
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func f() User {
  return User
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func f(u User) {}

func g() {
  f(User)
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func f() {
 var x User = User
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func f() {
 const x User = User
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func f() {
 x := User
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func f() {
 var x User = User{}
 x = User
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {}

func f() User {
  return (User)
}
`,
			},
			{
				err: true,
				data: `package main
type Person struct {
    name string
}

func f() {
  var User Person = Person{name: "A"}
  x := User{name: "B"}
}
`,
			},
			{
				err: true,
				data: `package main

type User struct {}
func (u User) save() {}
func replacement() {}
func f(u User) {
  u.save = replacement
}
`,
			},
			{
				data: `package main
type User struct {
  name string
}

func f(u User) {
  x := User(u)
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
}

func f() {
  User{name: "a"}.name = "b"
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x38", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main
type User struct {
  name string = "test"
  age  int = int(0)
}

type Person User
func f(p Person) string {
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string = int(0)
  age  int
}

type Person User
func f(p Person) string {
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string = g()
  age  int
}

func g() string {
  return "test"
}

func f(p User) string {
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string
  m map[string]string = make(map[string]string, uint(10))
}


func f(p User) string {
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string = o.h()
}

type Owner struct {
  name string
}

func (o Owner) h() string {
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  type User struct {
    name string
    m map[string]string = make(map[string]string, uint(10))
  }
}
`,
			},
			{
				data: `package main
type User struct {
  name string = "test"
  age  int
}

func f() string {
  p := User{age: int(0)}
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string = "test"
  age  int
}

func f() string {
  p := User{age: int(0),age: int(0)}
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string = "test"
  age  int
}

func f() string {
  p := User{}
  return p.name
}
`,
			},
			{
				data: `package main
type User struct {
  name string = "test"
  age  int = int(0)
}

func f() string {
  p := User{name: "new"}
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string = "test"
  age  int = int(0)
}

func f() string {
  p := User{name: int(0)}
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string = "test"
  age  int = int(0)
}

func f() string {
  p := User{xname: int(0)}
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type s struct {
  a int
  b int
  c int = int(0)
  d int = int(1)
  e int = int(2)
}

func f() {
  p := s{a: int(0),c: int(0),d: int(0)}
}
`,
			},
			{
				data: `package main
type User struct {
  name string = "test"
  age  int = int(1) * int(2)
}

func f() string {
  p := User{}
  return p.name
}
`,
			},
			{
				data: `package main
type User struct {
  name string = "test"
  age  int = -(int(0))
}

func f() string {
  p := User{name: "new"}
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
type User struct {
  name string = "test"
  age  int = int(g())
}

func g() int {
  return int(0)
}

func f() string {
  p := User{name: "new"}
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  x := int(10)
  type S struct {
    value int = x
  }
  x = int(20)
  s := S{}
}
`,
			},
			{
				err: true,
				data: `package main
func f(x int) {
  type S struct {
    value int = x
  }
  x = int(20)
  s := S{}
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  type S struct {
    value []string = make([]string,5)
  }
}
`,
			},
			{
				err: true,
				data: `package main
func f() {
  type S struct {
    value string = g()
  }
}

func g() string {
 return "hello"
}
`,
			},
			{
				data: `package main
func f() {
 const x int = int(0)
  type S struct {
    value int = x
  }
}
`,
			},
			{
				data: `package main
func f() string {
  type User struct {
    name string = "test"
    age  int = int(0)
  }

  p := User{}
  return p.name
}
`,
			},
			{
				err: true,
				data: `package main
func f(x int) {
  const y int = int(4)

  type A struct {
    a int = y + int(1) // OK
    b int = x + int(1) // reject
  }
}
`,
			},
			{
				data: `package main
type UserID int
func f() {
  type A struct {
    a UserID = UserID(1)
  }
}
`,
			},
			{
				err: true,
				data: `package main
type X struct {
  value int = int(0)
}
func f() {
  x := X{}
  type S struct {
    value int = x.X
  }
}
`,
			},
			{
				data: `package main

type User struct {
  age int
}

func iprintln(age int) {}

func f(u User) {
  u.age = 1
  u.age++
  iprintln(u.age)
}
`,
			},
			{
				err: true,
				data: `package main

type User struct {
  age string
}

func iprintln(age int) {}

func f(u User) {
  u.age = 1
  u.age++
  iprintln(u.age)
}
`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("dummy_isValid_struct_default_type", func(t *testing.T) {
		assert.Equal(t, false, isValidStructDefaultType(nil))
		assert.Equal(t, false, isValidStructDefaultType(&MapType{}))
	})

	t.Run("x39", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func f(a int, b int) bool {
  for {
    if a == int(5) {
      continue
    } else if a > int(6) {
      continue
    }
  }
  return false
}`,
			},
			{
				err: true,
				data: `package main
func f(a int, b int) bool {
  for {
    if a == int(5) {
      continue
    } else {
      continue
    }
  }
  return false
}`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x40", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				err: true,
				data: `package main
func f(a int, b int) bool {
  for a, b = range int(5) {}
  return false
}`,
			},
			{
				err: true,
				data: `package main
func f() bool {
  for a, _ := range int(5) {}
  return false
}`,
			},
			{
				err: true,
				data: `package main
func f() bool {
  for _, v := range int(5) {}
  return false
}`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})

	t.Run("x41", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main

func main() {
  println("Hello World")
}`,
			},
			{
				err: true,
				data: `package main
func f() bool {
  p := println
  return false
}`,
			},
			{
				err: true,
				data: `package main

func f() bool {
  return println
}`,
			},
			{
				err: true,
				data: `package main

func f() bool {
  return println("hello")
}`,
			},
			{
				err: true,
				data: `package main

func f() {
  x := println("hello")
}`,
			},
			{
				err: true,
				data: `package main

func main() {
  println("Hello","World")
}`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := NewChecker()

			_, diagnostics := check.Check(pr)
			if tc.err {
				assert.Greater(t, len(diagnostics), 0, i)
			} else {
				assert.Equal(t, 0, len(diagnostics), i)
			}
		}
	})
}
