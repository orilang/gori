package cgen

import (
	"fmt"
)

// Generates ori_string struct type definition
func (c *cgen) type_ori_string(ident int) {
	if !c.typeSeen["ori_string"] {
		c.typeSeen["ori_string"] = true

		c.types.WriteString("typedef struct {")
		c.types.Write(identation(IdentNewLine, ident))

		c.types.Write(identation(IdentTab, ident))
		c.types.WriteString("const unsigned char *data;")
		c.types.Write(identation(IdentNewLine, ident))

		c.types.Write(identation(IdentTab, ident))
		c.types.WriteString("size_t len;")
		c.types.Write(identation(IdentNewLine, ident))

		c.types.WriteString("} ori_string;")
		c.types.Write(identation(IdentNewLine, ident+1))
	}
}

func (c *cgen) type_ori_string_init(s string, ident int) {

	c.functions.Write(identation(IdentTab, ident))
	fmt.Fprintf(c.functions, "const ori_string %s = {", s)
	c.functions.Write(identation(IdentNewLine, ident))

	c.functions.Write(identation(IdentTab, ident+1))
	fmt.Fprintf(c.functions, ".data = %s_data,", s)
	c.functions.Write(identation(IdentNewLine, 1))

	c.functions.Write(identation(IdentTab, ident+1))
	fmt.Fprintf(c.functions, ".len = sizeof(%s_data) - 1", s)
	c.functions.Write(identation(IdentNewLine, 1))

	c.functions.Write(identation(IdentTab, 1))
	c.functions.WriteString("};")
	c.functions.Write(identation(IdentNewLine, ident+1))
}

// Generates ori_println func
func (c *cgen) ori_println() {
	if !c.funcSeen["ori_println"] {
		c.funcSeen["ori_println"] = true

		if !c.cHeaderSeen["stdio"] {
			c.cHeaderSeen["stdio"] = true
		}

		c.type_ori_string(1)
		c.builtins.WriteString("static void ori_println(ori_string s) {")
		c.builtins.Write(identation(IdentNewLine, 1))

		c.builtins.Write(identation(IdentTab, 1))
		c.builtins.WriteString("fwrite(s.data, 1, s.len, stdout);")
		c.builtins.Write(identation(IdentNewLine, 1))

		c.builtins.Write(identation(IdentTab, 1))
		c.builtins.WriteString("fputc('\\n', stdout);")
		c.builtins.Write(identation(IdentNewLine, 1))

		c.builtins.WriteString("}")
		c.builtins.Write(identation(IdentNewLine, 2))
	}
}
