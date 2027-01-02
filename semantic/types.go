package semantic

import (
	"github.com/orilang/gori/ast"
	"github.com/orilang/gori/token"
)

type Type interface {
	typeNode()
	String() string
}

type BuiltInKind int

const (
	InvalidBuiltin BuiltInKind = iota
	Bool
	Int
	Int8
	Int16
	Int32
	Int64
	UInt
	UInt8
	UInt16
	UInt32
	UInt64
	Float
	Float32
	Float64
	String
)

type BuiltinType struct {
	Kind BuiltInKind
}

type BuiltinFuncKind int

const (
	BuiltinFuncNone BuiltinFuncKind = iota
	BuiltinFuncPrintln
)

type NamedType struct {
	Name           string
	UnderlyingType Type
	Decl           ast.TypeDecl
}

type ArrayType struct {
	Len  int64
	Elem Type
}

type SliceType struct {
	Elem Type
}

type MapType struct {
	Key   Type
	Value Type
}

type HashMapType struct {
	Key   Type
	Value Type
}

type multiValueTypeKind int

const (
	multiValueCommon multiValueTypeKind = iota
	multiValueMapX
)

type MultiValueType struct {
	Values []Type
	kind   multiValueTypeKind
}

type StructField struct {
	Name           string
	Type           Type
	RawType        string
	Default        Expr
	DefaultRawType string
}

type StructType struct {
	Fields []StructField
	Decl   ast.TypeDecl
}

type Param struct {
	Name    string
	Type    Type
	RawType string
}

type FuncType struct {
	Params  []Param
	Results []Param
}

type FuncMethod struct {
	Name     string
	FuncType *FuncType
}

type InterfaceType struct {
	Methods []FuncMethod
	Decl    ast.TypeDecl
}

type EnumType struct {
	Name     string
	Variants []string
	Decl     ast.TypeDecl
}

type SumVariant struct {
	Name  string
	Field []Param
}

type SumType struct {
	Name     string
	Variants []SumVariant
	Decl     ast.TypeDecl
}

type InvalidType struct{}
type UntypedNilType struct{}

type Scope struct {
	Parent  *Scope
	Symbols map[string]*Symbol
}

type Diagnostics []Diagnostic
type Diagnostic struct {
	Err error
}

type Checker struct {
	pkgScope                  *Scope // pkg only scope
	scope                     *Scope // lexical scope during statement/expression
	useScope                  bool
	errors                    []Diagnostic
	typeDecls                 []ast.TypeDecl
	funcDecls                 []*ast.FuncDecl
	methodDecls               []*ast.FuncDecl
	methods                   map[*NamedType]map[string]*FuncMethod
	constDecls                []*ast.ConstDecl
	implDecls                 []*ast.ImplementsDecl
	implInfos                 []ImplInfo
	comptimeDecls             []ast.Decl
	comptimeInfos             []ComptimeInfo
	currentFunc               *FuncType
	inSwitchCase              bool
	inComptimeFunc            bool
	breakFound                bool
	infiniteForStmt           bool
	breakInputVarsInitialized []string
	loopDepth                 int
	program                   Program
	programFileIndex          int
}

type constKind int

const (
	constInvalid constKind = iota
	constInt
	constFloat
	constBool
	constString
)

type constKey struct {
	typeID string
	kind   constKind
	value  string
}

type ImplInfo struct {
	TypeName      string
	Type          Type
	InterfaceName string
	Interface     *NamedType
	Decl          *ast.ImplementsDecl
}

type ComptimeInfo struct {
	Name string
	Kind SymbolKind
	Decl ast.Decl
}

type returnFlow uint8

const (
	// Execution may continue to the next statement
	flowFallsThrough returnFlow = iota

	// Every reachable path returns from the function
	flowReturns

	// Used in infinite for statement and within if statement
	// when both then and else continues
	flowBothIfContinuesInfFor

	// Used in infinite for statement and within if statement
	// when no break has been found
	flowInfForNoBreakFound
)

type stmtInfo struct {
	returnFlowResult             returnFlow
	returnedInputVarsInitialized []string
	switchCaseHasFallThrough     bool
	blockStmt                    []Stmt
	continues                    bool
}

// Config holds file or directory to use for tokenization
type Config struct {
	// File to parse
	File string

	// Directory to take as input and list files to parse
	Directory string

	// Output when set to true outputs the AST
	Output bool
}

// Files holds all files to use for tokenization
type Files struct {
	// Files holds the list of files to parse
	Files []string

	// output when set to true outputs the AST
	output bool
}

// Check holds requirements with the tokens from the Lexer/Parser to
// build the Abstract Syntax Tree (AST) and
// perform the type checking
type Check struct {
	Tokens []token.Token
	Errors []error
}

// exprConfig holds config that will be used by expressions
type exprConfig struct {
	// isWriteIndexingAssigment parameter must be only set to true for statements map/hashmaps like m["a"]="b".
	// Therefore, isWriteIndexingAssigment is only for index expression.
	isWriteIndexingAssigment bool

	// allowTypeIdentifier must be set to true if we want type used as value.
	allowTypeIdentifier bool

	// isStructFieldAssignment must be used only with struct field
	isStructFieldAssignment bool

	// isBuiltinFuncCallee must be set to true if we want to allow builtin func as value.
	isBuiltinFuncCallee bool
}

// structHasDefaults hold requirements struct that contains fields
// with default values
type structHasDefaults struct {
	// list of defaults found
	defaults []*ast.FieldDecl

	// list of overwritten defaults
	notSupplied []ast.StructFieldExpr
	hasErrors   bool
}

type resolvedSymbolConfig struct {
	isFunc                  bool
	isMethod                bool
	isMultiValue            bool
	isStructFieldAssignment bool
}
