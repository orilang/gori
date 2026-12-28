package compiler

import "os"

// Files holds all files to use for tokenization
type Files struct {
	// Files holds the list of files to parse
	Files []string

	// outputs build result command
	output bool
}

type Diagnostics []Diagnostic
type Diagnostic struct {
	Err error
}

type compiler struct {
	errors    []Diagnostic
	buildDir  string
	writeFile func(name string, data []byte, perm os.FileMode) error
}
