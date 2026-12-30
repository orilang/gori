package ir

import "github.com/orilang/gori/semantic"

type Program struct {
	Types []Instruction
	Funcs []*Func
}

type Func struct {
	Name     string
	Receiver *Receiver
	Params   []Param
	Results  []Param
	Blocks   []*Block
	Label    string
}

type Receiver struct {
	Name string
	Type string
}

type Param struct {
	Name string
	Type string
}

type Block struct {
	Instructions []Instruction
}

type Instruction interface {
	instrNode()
}

type Value string

type Binary struct {
	Result string
	Op     string
	Left   string
	Right  string
}

type Return struct {
	Values []string
}

type Const struct {
	Result      string
	Type        string
	Value       string
	IsNamedDecl bool
}

type Var struct {
	Result string
	Type   string
	Value  string
}

type Convert struct {
	Result string
	Type   string
	Value  string
}

type Call struct {
	Result string
	Name   string
	Args   []string
	IsFunc bool
	Symbol semantic.ResolvedSymbol
}

type CallMethod struct {
	Result string
	Name   string
	Args   []string
}

type MethodGet struct {
	Result   string
	X        string
	Selector string
}

type BranchSub struct {
	Name     string
	Index    int
	NoSuffix bool
}
type Branch struct {
	Condition string
	List      []BranchSub
}

type Label struct {
	Name     string
	Index    int
	NoSuffix bool
}

type Jump struct {
	Name     string
	Index    int
	NoSuffix bool
}

type Assignment struct {
	Result   string
	Type     string
	Operator string
	Value    string
}

type Extract struct {
	Result string
	Value  string
	Index  int
}

type Unary struct {
	Result   string
	Operator string
	Value    string
}

type IncDec struct {
	Value    string
	Operator string
}

type Index struct {
	Result string
	Name   string
	Value  string
}

type Len struct {
	Result string
	Value  string
}

type MapIter struct {
	Result string
	Value  string
}

type IterNext struct {
	Result string
	Value  string
}

type IterKey struct {
	Result string
	Value  string
}

type IterValue struct {
	Result string
	Value  string
}

type DefinedTypeDecl struct {
	Name string
	Type string
}

type StructDecl struct {
	Name   string
	Fields []FieldDecl
}

type FieldDecl struct {
	Name    string
	Type    string
	Default string
}

type FieldGet struct {
	Result   string
	X        string
	Selector string
}

type FieldSet struct {
	Fields   []string
	Operator string
	Value    string
}

type InterfaceDecl struct {
	Name    string
	Embeds  []string
	Methods []InterfaceMethod
}

type InterfaceMethod struct {
	Name    string
	Params  []Param
	Results []Param
}

type ImplementsDecl struct {
	Implements string
	Interface  string
}

type StructInit struct {
	Result string
	Value  string
}

// This is for tests only
type Dummy struct{}
