package semantic

func (*ConstDecl) declNode()       {}
func (*VarDecl) declNode()         {}
func (*FuncDecl) declNode()        {}
func (*StructDecl) declNode()      {}
func (*InterfaceDecl) declNode()   {}
func (*EnumDecl) declNode()        {}
func (*SumDecl) declNode()         {}
func (*ImplementsDecl) declNode()  {}
func (*DefinedTypeDecl) declNode() {}

func (*ConversionExpr) exprNode() {}
func (*IdentExpr) exprNode()      {}
func (*IntLitExpr) exprNode()     {}
func (*FloatLitExpr) exprNode()   {}
func (*BoolLitExpr) exprNode()    {}
func (*StringLitExpr) exprNode()  {}
func (*UnaryExpr) exprNode()      {}
func (*BinaryExpr) exprNode()     {}
func (*CallExpr) exprNode()       {}
func (*SelectorExpr) exprNode()   {}
func (*SliceLitExpr) exprNode()   {}
func (*SliceExpr) exprNode()      {}
func (*IndexExpr) exprNode()      {}
func (*MakeExpr) exprNode()       {}
func (*MultiValueExpr) exprNode() {}
func (*StructExpr) exprNode()     {}

func (*DeclStmt) stmtNode()        {}
func (*ExprStmt) stmtNode()        {}
func (*ReturnStmt) stmtNode()      {}
func (*AssigmentStmt) stmtNode()   {}
func (*BlockStmt) stmtNode()       {}
func (*IfStmt) stmtNode()          {}
func (*SwitchStmt) stmtNode()      {}
func (*FallThroughStmt) stmtNode() {}
func (*ForStmt) stmtNode()         {}
func (*RangeStmt) stmtNode()       {}
func (*BreakStmt) stmtNode()       {}
func (*ContinueStmt) stmtNode()    {}
func (*IncDecStmt) stmtNode()      {}
