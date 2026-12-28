package cgen

import (
	"bytes"
	"fmt"
	"maps"
	"slices"

	"github.com/orilang/gori/ir"
)

// Emit emits C output and returns diagnostics if any
func Emit(p ir.Program) (string, Diagnostics) {
	c := cgen{
		headers:       &bytes.Buffer{},
		types:         &bytes.Buffer{},
		builtins:      &bytes.Buffer{},
		functions:     &bytes.Buffer{},
		cHeaderSeen:   make(map[string]bool),
		typeSeen:      make(map[string]bool),
		funcSeen:      make(map[string]bool),
		blocksInsSeen: make(map[string]bool),
	}

	return c.emit(p)
}

// emit emits C output and returns diagnostics if any.
// It's a local call for Emit func.
func (c *cgen) emit(p ir.Program) (string, Diagnostics) {
	c.genFuncs(p.Funcs)

	if len(c.cHeaderSeen) > 0 {
		c.genHeader()
	}

	if len(c.errors) == 0 {
		data := c.headers.String() + c.types.String() + c.builtins.String() + c.functions.String()
		return data, c.errors
	}

	return "", c.errors
}

// HasErrors returns true when errors found
func (d Diagnostics) HasErrors() bool {
	return len(d) > 0
}

// genHeader generates specified C header in the stream
func (c *cgen) genHeader() {
	for _, h := range slices.Sorted(maps.Keys(c.cHeaderSeen)) {
		switch h {
		case "stdio":
			c.headers.WriteString("#include <stdio.h>")
			c.headers.Write(identation(IdentNewLine, 1))

		default:
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported C header %q", h)})
			return
		}
	}
	c.headers.Write(identation(IdentNewLine, 1))
}
