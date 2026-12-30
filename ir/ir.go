// ir holds intermediate representation (IR) of the AST
package ir

func (*Binary) instrNode()          {}
func (*Return) instrNode()          {}
func (*Const) instrNode()           {}
func (*Var) instrNode()             {}
func (*Convert) instrNode()         {}
func (*Call) instrNode()            {}
func (*CallMethod) instrNode()      {}
func (*MethodGet) instrNode()       {}
func (*Branch) instrNode()          {}
func (*Label) instrNode()           {}
func (*Jump) instrNode()            {}
func (*Assignment) instrNode()      {}
func (*Extract) instrNode()         {}
func (*Unary) instrNode()           {}
func (*IncDec) instrNode()          {}
func (*Index) instrNode()           {}
func (*Len) instrNode()             {}
func (*MapIter) instrNode()         {}
func (*IterNext) instrNode()        {}
func (*IterKey) instrNode()         {}
func (*IterValue) instrNode()       {}
func (*DefinedTypeDecl) instrNode() {}
func (*StructDecl) instrNode()      {}
func (*FieldGet) instrNode()        {}
func (*FieldSet) instrNode()        {}
func (*InterfaceDecl) instrNode()   {}
func (*ImplementsDecl) instrNode()  {}
func (*StructInit) instrNode()      {}
func (*Dummy) instrNode()           {}
