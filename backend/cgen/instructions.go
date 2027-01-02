package cgen

import (
	"bytes"
	"errors"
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
					c.genCTypes(c.functions, true, true, false, t.Result, "ori_string", "=", t.Value)
				} else {
					fmt.Fprintf(c.functions, "static const unsigned char %s_data[] = %s;", t.Result, t.Value)
					c.functions.Write(identation(IdentNewLine, ident+1))
					c.type_ori_string_init(t.Result, ident)
				}
				c.functions.Write(identation(IdentNewLine, ident))

			case "bool":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, true, true, false, t.Result, t.Type, "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident))

			case "int", "int8", "int16", "int32", "int64":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, true, true, t.IsNamedDecl, t.Result, t.Type, "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident))

			case "uint", "uint8", "uint16", "uint32", "uint64":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, true, true, t.IsNamedDecl, t.Result, t.Type, "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident))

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
			} else {
				c.errors = append(c.errors, Diagnostic{Err: errors.New("unsupported return values")})
			}

		case *ir.Assignment:
			switch t.Type {
			case "string", "bool":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, false, false, t.Result, t.Type, t.Operator, t.Value)
				c.functions.Write(identation(IdentNewLine, ident+1))

			case "int", "int8", "int16", "int32", "int64":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, false, true, t.Result, t.Type, t.Operator, t.Value)
				c.functions.Write(identation(IdentNewLine, ident))

			case "uint", "uint8", "uint16", "uint32", "uint64":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, false, true, t.Result, t.Type, t.Operator, t.Value)
				c.functions.Write(identation(IdentNewLine, ident))

			default:
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported assignment type %q for %q", t.Type, t.Result)})
			}

		case *ir.Var:
			switch t.Type {
			case "string":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, true, false, t.Result, "ori_string", "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident+1))

			case "bool":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, true, false, t.Result, t.Type, "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident+1))

			case "int", "int8", "int16", "int32", "int64":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, true, true, t.Result, t.Type, "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident))

			case "uint", "uint8", "uint16", "uint32", "uint64":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, true, true, t.Result, t.Type, "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident))

			default:
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported var type %q for %q", t.Type, t.Result)})
			}

		case *ir.Convert:
			switch t.Type {
			case "string":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, true, false, t.Result, "ori_string", "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident+1))

			case "bool":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, true, false, t.Result, t.Type, "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident+1))

			case "int", "int8", "int16", "int32", "int64":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, true, false, t.Result, t.Type, "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident))

			case "uint", "uint8", "uint16", "uint32", "uint64":
				c.functions.Write(identation(IdentTab, ident))
				c.genCTypes(c.functions, false, true, false, t.Result, t.Type, "=", t.Value)
				c.functions.Write(identation(IdentNewLine, ident))

			default:
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported conversion type %q for %q", t.Type, t.Result)})
			}

		default:
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported instruction %T", t)})
		}
	}
}

// genCTypes builds C types.
// isNamedDecl must be used only for int64 and uint64 for C casting
func (c *cgen) genCTypes(buf *bytes.Buffer, isConst, isTyped, isNamedDecl bool, result, sourceType, operator, value string) {
	var (
		data     string
		isInt64  bool
		isUint64 bool
	)
	typ := sourceType

	switch sourceType {
	case "ori_string", "string":
	case "bool":
		c.cHeaderSeen["stdbool"] = true

	case "int", "int8", "int16", "int32", "int64":
		c.cHeaderSeen["stdint"] = true

		isInt64 = sourceType == "int64"
		if isInt64 && !isNamedDecl {
			value = fmt.Sprintf("INT64_C(%s)", value)
		}

		typ = sourceType + "_t"
		if sourceType == "int" {
			typ = sourceType
		}

	case "uint", "uint8", "uint16", "uint32", "uint64":
		c.cHeaderSeen["stdint"] = true

		isUint64 = sourceType == "uint64"
		if isUint64 && !isNamedDecl {
			value = fmt.Sprintf("UINT64_C(%s)", value)
		}

		typ = sourceType + "_t"
		if sourceType == "uint" {
			typ = "unsigned int"
		}

	default:
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported type %q", sourceType)})
	}

	data = fmt.Sprintf("%s %s %s;", result, operator, value)

	if isTyped {
		data = fmt.Sprintf("%s %s", typ, data)
	}

	if isConst {
		fmt.Fprintf(buf, "const %s", data)
		return
	}

	fmt.Fprintf(buf, "%s", data)
}
