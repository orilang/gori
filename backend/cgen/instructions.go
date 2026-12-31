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
				if t.IsNamedDecl {
					fmt.Fprintf(c.functions, "const ori_string %s = %s;", t.Result, t.Value)
				} else {
					fmt.Fprintf(c.functions, "static const unsigned char %s_data[] = %s;", t.Result, t.Value)
					c.functions.Write(identation(IdentNewLine, ident+1))
					c.type_ori_string_init(t.Result, ident)
				}
				c.functions.Write(identation(IdentNewLine, ident))

			case "bool":
				if t.IsNamedDecl {
					c.functions.Write(identation(IdentTab, ident))
					fmt.Fprintf(c.functions, "const bool %s = %s;", t.Result, t.Value)
					c.functions.Write(identation(IdentNewLine, ident))
				}

			default:
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported const type %q for %q", t.Type, t.Result)})
			}

		case *ir.Call:
			switch t.Symbol.Kind {
			case semantic.SymBuiltinFunc:
				switch t.Symbol.BuiltinFunc {
				case semantic.BuiltinFuncPrintln:
					c.ori_println()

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

		case *ir.Assignment:
			switch t.Type {
			case "string", "bool":
				c.functions.Write(identation(IdentTab, ident))
				fmt.Fprintf(c.functions, "%s %s %s;", t.Result, t.Operator, t.Value)
				c.functions.Write(identation(IdentNewLine, ident+1))

			default:
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported assignment type %q for %q", t.Type, t.Result)})
			}

		case *ir.Var:
			switch t.Type {
			case "string":
				c.functions.Write(identation(IdentTab, ident))
				fmt.Fprintf(c.functions, "ori_string %s = %s;", t.Result, t.Value)
				c.functions.Write(identation(IdentNewLine, ident+1))

			case "bool":
				c.cHeaderSeen["stdbool"] = true

				c.functions.Write(identation(IdentTab, ident))
				fmt.Fprintf(c.functions, "bool %s = %s;", t.Result, t.Value)
				c.functions.Write(identation(IdentNewLine, ident+1))

			default:
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported var type %q for %q", t.Type, t.Result)})
			}

		default:
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported instruction %T", t)})
		}
	}
}
