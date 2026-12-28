package cgen

import "bytes"

// Files holds all files to use for tokenization
type Files struct {
	// Files holds the list of files to parse
	Files []string

	// output when set to true outputs the AST
	output bool
}

type Diagnostics []Diagnostic
type Diagnostic struct {
	Err error
}

type cgen struct {
	w             *bytes.Buffer
	headers       *bytes.Buffer
	types         *bytes.Buffer
	builtins      *bytes.Buffer
	functions     *bytes.Buffer
	errors        []Diagnostic
	cHeaderSeen   map[string]bool
	typeSeen      map[string]bool
	funcSeen      map[string]bool
	blocksInsSeen map[string]bool
}

type IdentKind int

const (
	IdentNewLine IdentKind = iota
	IdentTab
)
