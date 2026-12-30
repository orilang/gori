package semantic

import (
	"github.com/orilang/gori/token"
)

// High-Level Intermediate Representation (HIR) holds all HIR types.
// This is a safe (type checked) semantic representation of the AST
// that will be used by the Low Intermediate Representation (LIR)

type Program struct {
	Files []*File
}

type File struct {
	Package string
	Decls   []Decl
}

type Decl interface {
	declNode()
}

type Expr interface {
	exprNode()
}

type Stmt interface {
	stmtNode()
}

type ResolvedSymbol struct {
	Name                    string
	Kind                    SymbolKind
	Type                    Type
	BuiltinFunc             BuiltinFuncKind
	IsBlank                 bool
	IsFunc                  bool
	IsMethod                bool
	IsMultiValue            bool
	IsStructFieldAssignment bool
}

type ConstDecl struct {
	Name   string
	Symbol ResolvedSymbol
	Init   Expr
}

type VarDecl struct {
	Name   string
	Symbol ResolvedSymbol
	Init   Expr
}

type StructDecl struct {
	Name   string
	Symbol ResolvedSymbol
	Fields []FieldDecl
}

type FieldDecl struct {
	Name           string
	Type           Type
	RawType        string
	Default        Expr
	DefaultRawType string
}

type InterfaceDecl struct {
	Name    string
	Symbol  ResolvedSymbol
	Embeds  []Type
	Methods []InterfaceMethod
}

type InterfaceMethod struct {
	Name    string
	Symbol  ResolvedSymbol
	Params  []Param
	Results []Param
}

type ImplementsDecl struct {
	Implements string
	Symbol     ResolvedSymbol
	Interface  Type
	RawType    string
}

type EnumDecl struct {
	Name     string
	Symbol   ResolvedSymbol
	Variants []string
}

type SumDecl struct {
	Name     string
	Symbol   ResolvedSymbol
	Variants []SumVariant
}

type FuncDecl struct {
	Name     string
	Symbol   ResolvedSymbol
	Receiver *Receiver
	Params   []Param
	Results  []Param
	Body     *BlockStmt
}

type Receiver struct {
	Name    string
	Symbol  ResolvedSymbol
	Shared  bool
	Type    Type
	RawType string
}

type BlockStmt struct {
	Stmts []Stmt
}

type DeclStmt struct {
	Decl Decl
}

type DefinedTypeDecl struct {
	Name    string
	Symbol  ResolvedSymbol
	Type    Type
	RawType string
}

type ExprStmt struct {
	Expr Expr
}

type ReturnStmt struct {
	Values []Expr
}

type AssignmentStmt struct {
	Symbol   []ResolvedSymbol
	Operator token.Kind
	Left     []Expr
	Right    []Expr
}

type IfStmt struct {
	Condition Expr
	Then      []Stmt
	Else      []Stmt
}

type SwitchStmt struct {
	Init  Stmt
	Tag   Expr
	Cases []CaseClauseStmt
}

type CaseClauseStmt struct {
	Case   token.Kind
	Values []Expr
	Body   []Stmt
}

type FallThroughStmt token.Kind

type ConversionExpr struct {
	To    Type
	Value Expr
}

type IntLitExpr struct {
	Type  Type
	Value string
}

type FloatLitExpr struct {
	Type  Type
	Value string
}

type BoolLitExpr struct {
	Type  Type
	Value string
}

type StringLitExpr struct {
	Type  Type
	Value string
}

type IdentExpr struct {
	Type   Type
	Symbol ResolvedSymbol
	Value  string
}

type UnaryExpr struct {
	Type     Type
	Operator token.Kind
	Right    Expr
}

type BinaryExpr struct {
	Type     Type
	Left     Expr
	Operator token.Kind
	Right    Expr
}

type CallExpr struct {
	Callee             Expr
	CalleeType         Type
	Args               []Expr
	IsFunc             bool
	IsMethod           bool
	ReturnedValueCount int
}

type SelectorExpr struct {
	X                       Expr
	Type                    Type
	Selector                string
	LastFieldType           Type   // only used with struct field
	Args                    []Expr // only used with IsMethod
	IsMethod                bool
	IsStructFieldAssignment bool
	IsStructFieldRead       bool
	ReturnedValueCount      int
}

type SliceLitExpr struct {
	Type     Type
	Elements []Expr
}

type SliceExpr struct {
	X     Expr
	Low   Expr
	Colon token.Kind
	High  Expr
}

type IndexExpr struct {
	X     Expr
	Index Expr
}

type MakeExpr struct {
	Type Type
	Args []Expr
}

type MultiValueExpr struct {
	Type   Type
	Values []Expr
}

type StructExpr struct {
	Name   string
	Symbol ResolvedSymbol
	Fields []StructFieldExpr
}

type StructFieldExpr struct {
	Key            string
	Type           Type
	RawType        string
	Value          Expr
	Default        Expr
	DefaultRawType string
}

type ForStmt struct {
	Init      Stmt
	Condition Expr
	Post      Stmt
	Body      BlockStmt
}

type RangeStmt struct {
	Key   Expr
	Value Expr
	Op    token.Kind
	Range token.Kind
	X     Expr
	Body  BlockStmt
}

type BreakStmt token.Kind
type ContinueStmt token.Kind

type IncDecStmt struct {
	X        Expr
	Operator token.Kind
}
