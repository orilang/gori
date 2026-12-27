package cgen

import (
	"fmt"
	"os"

	"github.com/orilang/gori/commons"
	"github.com/orilang/gori/lexer"
	"github.com/orilang/gori/lower"
	"github.com/orilang/gori/parser"
	"github.com/orilang/gori/semantic"
	"github.com/orilang/gori/walk"
)

// NewCgenCLI initialize cgen requirements
func NewCgenCLI(config commons.Config) (*Files, error) {
	w, err := walk.Walk(walk.Config{File: config.File, Directory: config.Directory})
	if err != nil {
		return nil, err
	}

	return &Files{
		Files:  w.Files,
		output: config.Output,
	}, nil
}

func (f *Files) StartCodeGen() error {
	for _, file := range f.Files {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}

		l := lexer.New(data)
		l.Tokenize()
		p := parser.New(l.Tokens)
		pr := p.ParseFile()

		if len(p.Errors) > 0 {
			return p.Errors[0]
		}

		check := semantic.NewChecker()
		program, cdiagnostics := check.Check(pr)
		if cdiagnostics.HasErrors() {
			for _, v := range cdiagnostics {
				return v.Err
			}
		}

		lower := lower.NewLower(false)
		lprogram, ldiagnostics := lower.Lower(program)
		if ldiagnostics.HasErrors() {
			for _, v := range ldiagnostics {
				return v.Err
			}
		}

		output, cgdiagnostics := Emit(lprogram)
		if cgdiagnostics.HasErrors() {
			for _, v := range cgdiagnostics {
				return v.Err
			}
		}

		if f.output {
			fmt.Printf("%s\n", output)
		}
	}
	return nil
}
