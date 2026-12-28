package cgen

import (
	"fmt"

	"github.com/orilang/gori/ir"
	"github.com/orilang/gori/semantic"
)

// instructions loops over all program instructions to write the C output
func (c *cgen) instructions(instructions []ir.Instruction, ident int) {
	for _, ins := range instructions {
		switch t := ins.(type) {
		case *ir.Const:
			switch t.Type {
			case "string":
				c.functions.Write(identation(IdentTab, ident))
				fmt.Fprintf(c.functions, "static const unsigned char %s_data[] = %s;", t.Result, t.Value)
				c.functions.Write(identation(IdentNewLine, ident+1))

			default:
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported const type %q for %q", t.Type, t.Result)})
			}

		case *ir.Call:
			switch t.Symbol.Kind {
			case semantic.SymBuiltinFunc:
				switch t.Symbol.BuiltinFunc {
				case semantic.BuiltinFuncPrintln:
					c.ori_println()

					if !c.blocksInsSeen[t.Args[0]] {
						c.blocksInsSeen[t.Args[0]] = true
						c.type_ori_string_init(t.Args[0], ident)
					}

					c.functions.Write(identation(IdentTab, ident))
					fmt.Fprintf(c.functions, "ori_println(%s);", t.Args[0])
					c.functions.Write(identation(IdentNewLine, ident))

				default:
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported builtin func %q", t.Name)})
				}

			default:
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported call func %q", t.Name)})
			}

		case *ir.Return:
			if len(t.Values) == 0 {
				c.functions.Write(identation(IdentTab, ident))
				fmt.Fprintf(c.functions, "return;")
				c.functions.Write(identation(IdentNewLine, ident))
			}
			// We only handle plain return for now

		default:
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported instruction %T", t)})
		}
	}
}
