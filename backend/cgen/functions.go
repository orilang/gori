package cgen

import (
	"github.com/orilang/gori/ir"
)

// genFuncs loops over func statements for later use in C output
func (c *cgen) genFuncs(fn []*ir.Func) {
	if fn == nil {
		return
	}

	for _, f := range fn {
		if f.Name == "main" {
			c.genOriMain(f.Blocks)
			c.genMain()
		}
	}
}

// genMain generates main func for C and includes
// ori_main function call
func (c *cgen) genMain() {
	c.functions.WriteString("int main(void) {")
	c.functions.Write(identation(IdentNewLine, 1))

	c.functions.Write(identation(IdentTab, 1))
	c.functions.WriteString("ori_main();")
	c.functions.Write(identation(IdentNewLine, 1))

	c.functions.Write(identation(IdentTab, 1))
	c.functions.WriteString("return 0;")
	c.functions.Write(identation(IdentNewLine, 1))

	c.functions.WriteString("}")
	c.functions.Write(identation(IdentNewLine, 2))
}

// genOriMain generates Ori main func for C
func (c *cgen) genOriMain(blocks []*ir.Block) {
	c.functions.WriteString("static void ori_main(void) {")
	c.functions.Write(identation(IdentNewLine, 1))

	if len(blocks) > 0 {
		c.blocks(blocks, 1)
		c.functions.WriteString("}")
		c.functions.Write(identation(IdentNewLine, 2))
		return
	}

	c.functions.Write(identation(IdentTab, 1))
	c.functions.WriteString("return;")
	c.functions.Write(identation(IdentNewLine, 1))

	c.functions.WriteString("}")
	c.functions.Write(identation(IdentNewLine, 2))
}

// blocks loops over block statements for later use in C output
func (c *cgen) blocks(blocks []*ir.Block, ident int) {
	if blocks == nil {
		return
	}

	for _, b := range blocks {
		c.instructions(b.Instructions, ident)
	}

	c.blocksInsSeen = nil
}
