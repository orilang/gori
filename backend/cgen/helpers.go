package cgen

import "strings"

func identation(kind IdentKind, ident int) []byte {
	if kind == IdentNewLine {
		return []byte(strings.Repeat("\n", ident))
	}
	return []byte(strings.Repeat("\t", ident))
}
