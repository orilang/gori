package semantic

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/orilang/gori/ast"
	"github.com/orilang/gori/token"
)

// NewScope allows us to create new scope base on provided config.
// Scope must be used for
// - package level type names
// - function names
// - const/var names
// - function parameters
// - local variables
// - block scoped names
func NewScope(parent *Scope) *Scope {
	return &Scope{
		Parent:  parent,
		Symbols: make(map[string]*Symbol),
	}
}

// Declare declares new symbol and return true when NOT exists
func (s *Scope) Declare(sym *Symbol) bool {
	if _, exists := s.Symbols[sym.Name]; exists {
		return false
	}
	s.Symbols[sym.Name] = sym
	return true
}

// declareNoShadow declares new symbol by enforcing there is no shadowing
// and return true when NOT exists
func (c *Checker) declareNoShadow(scope *Scope, sym *Symbol, kind string) bool {
	if scope == nil {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot declare %q on nil scope", sym.Name)})
		return false
	}

	if isBlankOrEmpty(sym.Name) {
		return true
	}

	if scope.Lookup(sym.Name) != nil {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("%s %q already declared", kind, sym.Name)})
		return false
	}

	if !scope.Declare(sym) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("internal checker error: %s %q already declared in current scope", kind, sym.Name)})
		return false
	}

	return true
}

// Lookup allows us to loop over parent scope to find the provided symbol
// and returns its related Symbol if exists
func (s *Scope) Lookup(name string) *Symbol {
	for scope := s; scope != nil; scope = scope.Parent {
		if sym := scope.Symbols[name]; sym != nil {
			return sym
		}
	}
	return nil
}

// LookupLocal returns the symbol from map
func (s *Scope) LookupLocal(name string) *Symbol {
	return s.Symbols[name]
}

// NewChecker returns new checker pointer with pkgScope initialized to nil.
// pkgScope is set to nil because it's the parent scope.
// All new scopes will only be childrens
func NewChecker() *Checker {
	universe := NewScope(nil)
	universe.Declare(&Symbol{Name: "bool", Kind: SymType, Type: TBool})
	universe.Declare(&Symbol{Name: "int", Kind: SymType, Type: TInt})
	universe.Declare(&Symbol{Name: "int8", Kind: SymType, Type: TInt8})
	universe.Declare(&Symbol{Name: "int16", Kind: SymType, Type: TInt16})
	universe.Declare(&Symbol{Name: "int32", Kind: SymType, Type: TInt32})
	universe.Declare(&Symbol{Name: "int64", Kind: SymType, Type: TInt64})
	universe.Declare(&Symbol{Name: "uint", Kind: SymType, Type: TUInt})
	universe.Declare(&Symbol{Name: "uint8", Kind: SymType, Type: TUInt8})
	universe.Declare(&Symbol{Name: "uint16", Kind: SymType, Type: TUInt16})
	universe.Declare(&Symbol{Name: "uint32", Kind: SymType, Type: TUInt32})
	universe.Declare(&Symbol{Name: "uint64", Kind: SymType, Type: TUInt64})
	universe.Declare(&Symbol{Name: "float", Kind: SymType, Type: TFloat})
	universe.Declare(&Symbol{Name: "float32", Kind: SymType, Type: TFloat32})
	universe.Declare(&Symbol{Name: "float64", Kind: SymType, Type: TFloat64})
	universe.Declare(&Symbol{Name: "string", Kind: SymType, Type: TString})
	universe.Declare(&Symbol{
		Name:        "println",
		Kind:        SymBuiltinFunc,
		BuiltinFunc: BuiltinFuncPrintln,
		Type: &FuncMethod{
			Name: "println",
			FuncType: &FuncType{
				Params: []Param{{Name: "s", Type: TString, RawType: "string"}},
			},
		},
	})

	return &Checker{
		pkgScope: NewScope(universe),
	}
}

// Check performs the type checking step to validate
// all code definition structure and fill diagnostics when
// errors are found
func (c *Checker) Check(file *ast.File) (Program, Diagnostics) {
	pf := &File{Package: file.PackageKW.Value}
	c.program.Files = append(c.program.Files, pf)
	c.programFileIndex = 0

	c.collectTopLevelSymbols(file)
	c.createTypeObjects()
	c.resolveTypeDecls()
	c.declareComptimeDecls()
	c.resolveFuncSignatures()
	c.resolveMethodSignatures()
	c.checkImplementsDecls()
	c.checkComptimeValues()
	c.checkTopLevelValues(file)
	c.resolveStructTypeDefaultValues()
	c.checkFuncBodies()

	if len(c.errors) == 0 {
		return c.program, nil
	}
	return Program{}, c.errors
}

// HasErrors returns true when errors found
func (d Diagnostics) HasErrors() bool {
	return len(d) > 0
}

// collectTopLevelSymbols collects top levels symbols names first
// to make sure that all definitions exists before creating
// semantic objects and resolve remaining contents.
// This prevents having types that does not exists.
func (c *Checker) collectTopLevelSymbols(file *ast.File) {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case ast.TypeDecl:
			if !c.declareNoShadow(c.pkgScope, &Symbol{
				Name: typeDeclName(decl),
				Kind: SymType,
				Decl: decl,
			}, "symbol") {
				continue
			}
			c.typeDecls = append(c.typeDecls, d)

		case *ast.FuncDecl:
			if d.Receiver != nil {
				c.methodDecls = append(c.methodDecls, d)
			} else {
				if !c.declareNoShadow(c.pkgScope, &Symbol{
					Name: d.Name.Value,
					Kind: SymFunc,
					Decl: d,
				}, "symbol") {
					continue
				}
				c.funcDecls = append(c.funcDecls, d)
			}

		case *ast.ConstDecl:
			sym := &Symbol{
				Name: typeDeclName(decl),
				Kind: SymConst,
				Decl: decl,
			}
			if !c.declareNoShadow(c.pkgScope, sym, "symbol") {
				continue
			}
			c.constDecls = append(c.constDecls, d)

		case *ast.ImplementsDecl:
			c.implDecls = append(c.implDecls, d)

		case *ast.ComptimeBlockDecl:
			c.comptimeDecls = append(c.comptimeDecls, d.Decl)
		}
	}
}

// typeDeclName returns the name of the type declaration
func typeDeclName(decl ast.Decl) string {
	switch d := decl.(type) {
	case *ast.DefinedTypeDecl:
		return d.Name.Value
	case *ast.StructDecl:
		return d.Name.Value
	case *ast.InterfaceDecl:
		return d.Name.Value
	case *ast.EnumDecl:
		return d.Name.Value
	case *ast.SumDecl:
		return d.Name.Value
	case *ast.ConstDecl:
		return d.Name.Value
	default:
		return ""
	}
}

// exprName returns the name of the expression declaration.
// DO NOT PUT STRUCT expr here.
func exprName(decl ast.Expr) (string, bool) {
	switch d := decl.(type) {
	case *ast.IdentExpr:
		return d.Name.Value, true
	case *ast.IndexExpr:
		return exprName(d.X)
	case *ast.SelectorExpr:
		return exprName(d.X)
	case *ast.ParenExpr:
		return exprName(d.Inner)
	default:
		return "", false
	}
}

// declareMethodSymbol declares new type symbol with its name
// and append diagnostics errors when already exists
func (c *Checker) declareMethodSymbol(receiver *NamedType, fm *FuncMethod) {
	if c.methods == nil {
		c.methods = make(map[*NamedType]map[string]*FuncMethod)
	}

	rcv := c.methods[receiver]
	if rcv == nil {
		rcv = make(map[string]*FuncMethod)
		c.methods[receiver] = rcv
	}

	if _, exists := rcv[fm.Name]; exists {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("method %q already declared at %d:%d-%d", fm.Name, receiver.Decl.Start().Line, receiver.Decl.Start().Column, receiver.Decl.End().Column)})
		return
	}

	underlying := UnwrapNamed(receiver)
	if st, ok := underlying.(*StructType); ok {
		for _, f := range st.Fields {
			if f.Name == fm.Name {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("naming collision between method %q and struct field %q is forbidden at %d:%d-%d", fm.Name, f.Name, receiver.Decl.Start().Line, receiver.Decl.Start().Column, receiver.Decl.End().Column)})
				return
			}
		}
	}
	rcv[fm.Name] = fm
}

// createTypeObjects create structured type objects
// after declareTypeSymbol func call by filling its Type field.
// Each type declaration creates only one semantic type object.
func (c *Checker) createTypeObjects() {
	for _, decl := range c.typeDecls {
		name := typeDeclName(decl)
		sym := c.pkgScope.Lookup(name)
		if sym == nil {
			continue
		}

		switch d := decl.(type) {
		case *ast.DefinedTypeDecl:
			sym.Type = &NamedType{
				Name: d.Name.Value,
				Decl: d,
			}

		case *ast.StructDecl:
			sym.Type = &NamedType{
				Name: d.Name.Value,
				Decl: d,
				UnderlyingType: &StructType{
					Decl: d,
				},
			}

		case *ast.InterfaceDecl:
			sym.Type = &NamedType{
				Name: d.Name.Value,
				Decl: d,
				UnderlyingType: &InterfaceType{
					Decl: d,
				},
			}

		case
			*ast.EnumDecl:
			sym.Type = &NamedType{
				Name: d.Name.Value,
				Decl: d,
				UnderlyingType: &EnumType{
					Decl: d,
				},
			}

		case *ast.SumDecl:
			sym.Type = &NamedType{
				Name: d.Name.Value,
				Decl: d,
				UnderlyingType: &SumType{
					Decl: d,
				},
			}
		}
	}
}

// resolveTypeDecls resolves type declarations by binding the ast decl
// with semantic check declarations
func (c *Checker) resolveTypeDecls() {
	for _, decl := range c.typeDecls {
		name := typeDeclName(decl)
		sym := c.pkgScope.LookupLocal(name)
		if sym == nil || sym.Type == nil {
			continue
		}

		switch d := decl.(type) {
		case *ast.DefinedTypeDecl:
			t := sym.Type.(*NamedType)
			typ := c.resolveType(d.Type)
			t.UnderlyingType = typ

			x := &DefinedTypeDecl{Name: name, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{}), Type: typ, RawType: d.RawType}
			c.program.Files[c.programFileIndex].Decls = append(c.program.Files[c.programFileIndex].Decls, x)

		case *ast.StructDecl:
			fields := c.resolveStructFields(d.Fields, false)
			t := sym.Type.(*NamedType)
			st := t.UnderlyingType.(*StructType)
			st.Fields = fields

			x := &StructDecl{Name: name, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{})}
			for _, f := range fields {
				x.Fields = append(x.Fields, FieldDecl{Name: f.Name, Type: f.Type, RawType: f.RawType, DefaultRawType: f.DefaultRawType})
			}
			c.program.Files[c.programFileIndex].Decls = append(c.program.Files[c.programFileIndex].Decls, x)

		case *ast.InterfaceDecl:
			methods := c.resolveInterfaceMethods(d.Methods)
			t := sym.Type.(*NamedType)
			it := t.UnderlyingType.(*InterfaceType)
			it.Methods = methods

			x := &InterfaceDecl{Name: name, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{})}
			for _, m := range methods {
				im := InterfaceMethod{Name: m.Name}
				if m.FuncType != nil {
					im.Params = m.FuncType.Params
					im.Results = m.FuncType.Results
				}
				x.Methods = append(x.Methods, im)
			}
			c.program.Files[c.programFileIndex].Decls = append(c.program.Files[c.programFileIndex].Decls, x)

		case *ast.EnumDecl:
			variants := c.resolveEnumVariants(d.Variants)
			t := sym.Type.(*NamedType)
			et := t.UnderlyingType.(*EnumType)
			et.Variants = variants

			x := &EnumDecl{Name: name, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{})}
			x.Variants = append(x.Variants, variants...)
			c.program.Files[c.programFileIndex].Decls = append(c.program.Files[c.programFileIndex].Decls, x)

		case *ast.SumDecl:
			variants := c.resolveSumVariants(d.Variants)
			t := sym.Type.(*NamedType)
			st := t.UnderlyingType.(*SumType)
			st.Variants = variants

			x := &SumDecl{Name: name, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{})}
			x.Variants = append(x.Variants, variants...)
			c.program.Files[c.programFileIndex].Decls = append(c.program.Files[c.programFileIndex].Decls, x)
		}
	}
}

// resolveType resolves the type passed as parameter to fetch and
// return its semantic type
func (c *Checker) resolveType(t ast.Type) Type {
	switch v := t.(type) {
	case *ast.NamedType:
		return c.resolveNamedType(v)

	case *ast.ArrayType:
		elem := c.resolveType(v.Elem)
		// TODO: temporary keeping this
		if elem == nil {
			return TInvalid
		}

		len, ok := c.evalArrayLen(v.Len)
		if !ok || len < 0 {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid array length type at %d:%d-%d", v.Start().Line, v.Start().Column, v.End().Column)})
			return TInvalid
		}
		return &ArrayType{Len: len, Elem: elem}

	case *ast.SliceType:
		elem := c.resolveType(v.Elem)
		// TODO: temporary keeping this
		if elem == nil {
			return TInvalid
		}
		return &SliceType{Elem: elem}

	case *ast.MapType:
		key := c.resolveType(v.KeyType)
		if key == nil {
			return TInvalid
		}

		if !isMapKeyType(key) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid map key type %s at %d:%d-%d", stringifyType(key), v.KeyType.Start().Line, v.KeyType.Start().Column, v.KeyType.End().Column)})
			return TInvalid
		}

		value := c.resolveType(v.ValueType)
		if value == nil {
			return TInvalid
		}

		if v.KindKW.Kind == token.KWHashMap {
			return &HashMapType{
				Key:   key,
				Value: value,
			}
		}

		return &MapType{
			Key:   key,
			Value: value,
		}
	}
	return nil
}

// evalArrayLen validates array length
func (c *Checker) evalArrayLen(expr ast.Expr) (int64, bool) {
	switch t := expr.(type) {
	case *ast.IntLitExpr:
		v, err := strconv.ParseInt(t.Name.Value, 10, 64)
		if err != nil {
			return 0, false
		}
		return v, true

	case *ast.ParenExpr:
		return c.evalArrayLen(t.Inner)

	case *ast.BinaryExpr:
		left, lok := c.evalArrayLen(t.Left)
		right, rok := c.evalArrayLen(t.Right)
		if lok && rok {
			switch t.Operator.Kind {
			case token.Plus:
				return left + right, true
			case token.Minus:
				return left - right, true
			case token.Slash:
				if right == 0 {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("division by 0 is forbidden at %d:%d-%d", t.Right.Start().Line, t.Right.Start().Column, t.Right.End().Column)})
					return 0, false
				}
				return left / right, true
			case token.Star:
				return left * right, true
			}
		}
		return 0, false

	case *ast.UnaryExpr:
		v, ok := c.evalArrayLen(t.Right)
		if !ok {
			return 0, false
		}

		switch t.Operator.Kind {
		case token.Plus:
			return v, true

		case token.Minus:
			return -v, true
		}

	case *ast.CallExpr:
		typ, _ := c.checkExpr(t.Callee, exprConfig{allowTypeIdentifier: true})
		if !IsInteger(typ) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("callee must be an integer, got %q forbidden at %d:%d-%d", stringifyType(typ), t.Callee.Start().Line, t.Callee.Start().Column, t.Callee.End().Column)})
			return 0, false
		}
		return c.evalArrayLen(t.Args[0])
	}

	return 0, false
}

// resolveNamedType resolves named type to return a semantic type
func (c *Checker) resolveNamedType(t *ast.NamedType) Type {
	// we take only the first id for now
	if len(t.Parts) != 1 {
		return TInvalid
	}

	part := t.Parts[0]
	switch part.Kind {
	case token.KWBool:
		return TBool
	case token.KWInt:
		return TInt
	case token.KWInt8:
		return TInt8
	case token.KWInt16:
		return TInt16
	case token.KWInt32:
		return TInt32
	case token.KWInt64:
		return TInt64
	case token.KWUint:
		return TUInt
	case token.KWUint8:
		return TUInt8
	case token.KWUint16:
		return TUInt16
	case token.KWUint32:
		return TUInt32
	case token.KWUint64:
		return TUInt64
	case token.KWFloat:
		return TFloat
	case token.KWFloat32:
		return TFloat32
	case token.KWFloat64:
		return TFloat64
	case token.KWString:
		return TString
	case token.Ident:
		var sym *Symbol
		if c.useScope || c.inComptimeFunc {
			sym = c.scope.Lookup(part.Value)
		} else {
			sym = c.pkgScope.LookupLocal(part.Value)
		}
		if sym == nil || sym.Kind != SymType {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unknown %q type at %d:%d", part.Value, part.Line, part.Column)})
			return TInvalid
		}
		return sym.Type
	}
	return nil
}

// resolveStructFields resolves the ast struct field declaration to return
// the semantic view of the field list. A diagnostic is emitted when duplicates found.
// checkFieldsDefaults must set to true only for struct within funcs/methods
func (c *Checker) resolveStructFields(fields []*ast.FieldDecl, checkFieldsDefaults bool) []StructField {
	var out []StructField
	seen := make(map[string]*ast.FieldDecl)

	for _, field := range fields {
		if prev := seen[field.Name.Value]; prev != nil {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("struct field %q already declared at %d:%d", field.Name.Value, field.Name.Line, field.Name.Column)})
			continue
		}

		targetType := c.resolveType(field.Type)
		st := StructField{
			Name:    field.Name.Value,
			Type:    targetType,
			RawType: field.RawType,
		}

		if checkFieldsDefaults {
			if field.Default != nil {
				_, valueExpr := c.resolveStructTypeDefaultValue(targetType, field)
				st.Default = valueExpr
				st.DefaultRawType = field.DefaultRawType
			}
		}

		seen[field.Name.Value] = field
		out = append(out, st)
	}
	return out
}

// resolveStructTypeDefaultValues resolves struct fields with default values at package level scope
func (c *Checker) resolveStructTypeDefaultValues() {
	for _, decl := range c.typeDecls {
		if sd, ok := decl.(*ast.StructDecl); ok {
			name := typeDeclName(decl)
			sym := c.pkgScope.LookupLocal(name)
			if sym != nil && sym.Kind == SymType {
				if nt, nok := sym.Type.(*NamedType); nok {
					if st, stok := UnwrapNamed(nt).(*StructType); stok {
						for _, field := range sd.Fields {
							if field.Default != nil {
								if styp, sok, index := lookupStructField(st, field.Name.Value); sok {
									if _, expr := c.resolveStructTypeDefaultValue(styp, field); expr != nil {
										for _, pgr := range c.program.Files[c.programFileIndex].Decls {
											if sd, ok := pgr.(*StructDecl); ok && sd.Name == name && sd.Symbol == resolvedSymbol(sym, resolvedSymbolConfig{}) {
												sd.Fields[index].Default = expr
												sd.Fields[index].DefaultRawType = field.DefaultRawType
												st.Fields[index].Default = expr
												st.Fields[index].DefaultRawType = field.DefaultRawType
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}

// resolveStructTypeDefaultValue resolves struct field with default value
func (c *Checker) resolveStructTypeDefaultValue(targetType Type, field *ast.FieldDecl) (Type, Expr) {
	if !c.isValidStructDefaultExpr(field.Default) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("forbidden assigment to struct default field %q at %d:%d-%d", field.Name.Value, field.Name.Line, field.Default.Start().Column, field.Default.End().Column)})
		return nil, nil
	}

	valueType, valueExpr := c.checkExprInCurrentMode(field.Default, exprConfig{})
	if !isValidStructDefaultType(valueType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("forbidden assigment type %q to struct default field %q at %d:%d-%d", stringifyType(valueType), field.Name.Value, field.Name.Line, field.Default.Start().Column, field.Default.End().Column)})
		return nil, nil
	}

	if !IsAssignableTo(targetType, valueType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign value of type %q to type %q at %d:%d-%d", stringifyType(valueType), stringifyType(targetType), field.Name.Line, field.Default.Start().Column, field.Default.End().Column)})
		return nil, nil
	}

	return valueType, valueExpr
}

// resolveInterfaceMethods resolves the ast interface declaration to return
// the semantic view of the method list. A diagnostic is emitted when duplicates found
func (c *Checker) resolveInterfaceMethods(methods []ast.InterfaceMethod) []FuncMethod {
	var out []FuncMethod
	seen := make(map[string]*ast.InterfaceMethod)

	for _, fn := range methods {
		if prev := seen[fn.Name.Value]; prev != nil {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("method name %q already declared at %d:%d", fn.Name.Value, fn.Name.Line, fn.Name.Column)})
			continue
		}

		seen[fn.Name.Value] = &fn
		out = append(out, c.resolveInterfaceMethod(fn))
	}
	return out
}

// resolveInterfaceMethod resolves the ast InterfaceMethod declaration to return
// the semantic view of the FuncMethod. A diagnostic is emitted when duplicates found
func (c *Checker) resolveInterfaceMethod(m ast.InterfaceMethod) FuncMethod {
	return FuncMethod{
		Name: m.Name.Value,
		FuncType: &FuncType{
			Params:  c.resolveParams("param", m.Params),
			Results: c.resolveParams("result", m.Results.List),
		},
	}
}

// resolveFuncSignatures resolves the ast FuncDecl declaration to return
// the semantic view of the FuncMethod. A diagnostic is emitted when duplicates found
func (c *Checker) resolveFuncSignatures() {
	for _, fn := range c.funcDecls {
		if sym := c.pkgScope.Lookup(fn.Name.Value); sym != nil {
			sym.Type = &FuncMethod{
				Name: fn.Name.Value,
				FuncType: &FuncType{
					Params:  c.resolveParams("param", fn.Params),
					Results: c.resolveParams("result", fn.Results.List),
				},
			}
		}
	}
}

// resolveMethodSignatures resolves the ast FuncDecl declaration with receiver to return
// the semantic view of the FuncMethod. A diagnostic is emitted when duplicates found
func (c *Checker) resolveMethodSignatures() {
	for _, decl := range c.methodDecls {
		recvType := c.resolveType(decl.Receiver.Type)
		namedRcv, ok := recvType.(*NamedType)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("receiver must be a named type got %#v at %d:%d", namedRcv, decl.Name.Line, decl.Name.Column)})
			continue
		}

		if _, ok := UnwrapNamed(namedRcv).(*InterfaceType); ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("receiver cannot be an interface type at %d:%d", decl.Name.Line, decl.Name.Column)})
			continue
		}

		fm := &FuncMethod{
			Name: decl.Name.Value,
			FuncType: &FuncType{
				Params:  c.resolveParams("param", decl.Params),
				Results: c.resolveParams("result", decl.Results.List),
			},
		}

		c.declareMethodSymbol(namedRcv, fm)
	}
}

// checkImplementsDecls validates all "implements" declaration for interface
func (c *Checker) checkImplementsDecls() {
	for _, impl := range c.implDecls {
		if x := c.checkImplementsDecl(impl); x != nil {
			c.program.Files[c.programFileIndex].Decls = append(c.program.Files[c.programFileIndex].Decls, x)
		}
	}
}

// resolveParams resolves the ast FuncDecl declaration to return
// the semantic view of the Param list. A diagnostic is emitted when duplicates found
func (c *Checker) resolveParams(kind string, pr []ast.Param) []Param {
	var out []Param
	seen := make(map[string]*ast.Param)

	for _, p := range pr {
		if p.Name.Value != "" {
			if prev := seen[p.Name.Value]; prev != nil {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("%s name %q already declared at %d:%d", kind, p.Name.Value, p.Name.Line, p.Name.Column)})
				continue
			}

			seen[p.Name.Value] = &p
		}
		out = append(out, Param{
			Name:    p.Name.Value,
			Type:    c.resolveType(p.Type),
			RawType: p.RawType,
		})
	}
	return out
}

// resolveEnumVariants resolves the ast FuncDecl declaration to return
// the semantic view of the string list. A diagnostic is emitted when duplicates found
func (c *Checker) resolveEnumVariants(variants []token.Token) []string {
	var out []string
	seen := make(map[string]*token.Token)

	for _, v := range variants {
		if prev := seen[v.Value]; prev != nil {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variant %q already declared at %d:%d", v.Value, v.Line, v.Column)})
			continue
		}

		seen[v.Value] = &v
		out = append(out, v.Value)
	}
	return out
}

// resolveSumVariants resolves the ast FuncDecl declaration to return
// the semantic view of the SumVariant list. A diagnostic is emitted when duplicates found
func (c *Checker) resolveSumVariants(variants []ast.SumVariant) []SumVariant {
	var out []SumVariant
	seen := make(map[string]*ast.SumVariant)

	for _, v := range variants {
		if prev := seen[v.Name.Value]; prev != nil {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("sum variant %q already declared", v.Name.Value)})
			continue
		}

		seen[v.Name.Value] = &v
		out = append(out, SumVariant{
			Name:  v.Name.Value,
			Field: c.resolveParams("variant", v.Params),
		})
	}
	return out
}

// checkTopLevelValues checks const values
func (c *Checker) checkTopLevelValues(file *ast.File) {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.ConstDecl:
			c.checkConstDecl(d)
		}
	}
}

// checkConstDecl validates constant targetType and valueType.
// An error is emitted if any
func (c *Checker) checkConstDecl(decl *ast.ConstDecl) {
	if _, ok := decl.Init.(*ast.MakeExpr); ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("make expression is forbidden as assignment to const at %d:%d", decl.Init.Start().Line, decl.Init.Start().Column)})
		return
	}

	targetType := c.resolveType(decl.Type)
	valueType, expr := c.checkExprInCurrentMode(decl.Init, exprConfig{})

	if !IsAssignableTo(targetType, valueType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign value of type %q to const of type %q at %d:%d-%d", stringifyType(valueType), stringifyType(targetType), decl.Init.Start().Line, decl.Init.Start().Column, decl.Init.End().Column)})
		return
	}

	// We currently forbid map assigment because it's a mutable object.
	// To do that we need to clone this object which is not supported
	_, isMap := UnwrapNamed(targetType).(*MapType)
	_, isHashMap := UnwrapNamed(targetType).(*HashMapType)
	if isMap || isHashMap {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigning map/hashmap to const is forbidden at %d:%d-%d", decl.Init.Start().Line, decl.Init.Start().Column, decl.Init.End().Column)})
		return
	}

	sym := c.pkgScope.Lookup(typeDeclName(decl))
	sym.Type = targetType
	sym.Decl = decl

	c.program.Files[c.programFileIndex].Decls = append(c.program.Files[c.programFileIndex].Decls, &ConstDecl{Name: sym.Name, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{}), Init: expr})
}

// checkExpr returns the type of the expression.
// isWriteIndexingAssigment parameter must be only set to true for statements map/hashmaps like m["a"]="b".
// Therefore, isWriteIndexingAssigment is only for index expression.
func (c *Checker) checkExpr(expr ast.Expr, config exprConfig) (Type, Expr) {
	switch t := expr.(type) {
	case *ast.IntLitExpr:
		return TInt, &IntLitExpr{Type: TInt, Value: t.Name.Value}

	case *ast.FloatLitExpr:
		return TFloat, &FloatLitExpr{Type: TFloat, Value: t.Name.Value}

	case *ast.BoolLitExpr:
		return TBool, &BoolLitExpr{Type: TBool, Value: t.Name.Value}

	case *ast.StringLitExpr:
		return TString, &StringLitExpr{Type: TString, Value: t.Name.Value}

	case *ast.SliceLitExpr:
		var elm []Expr
		typ := c.resolveType(t.Type)
		for _, v := range t.Elements {
			_, ve := c.checkExprInCurrentMode(v, config)
			elm = append(elm, ve)
		}
		return typ, &SliceLitExpr{Type: typ, Elements: elm}

	case *ast.IdentExpr:
		var sym *Symbol
		if c.useScope {
			sym = c.scope.Lookup(t.Name.Value)
		} else {
			sym = c.pkgScope.Lookup(t.Name.Value)
		}
		if sym == nil || sym.Type == nil {
			return TInvalid, nil
		}

		if sym.Kind == SymType && !config.allowTypeIdentifier {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use %q type as value, expected expression at %d:%d-%d", t.Name.Value, t.Start().Line, t.Start().Column, t.End().Column)})
			return TInvalid, nil
		}

		if sym.Kind == SymBuiltinFunc && !config.isBuiltinFuncCallee {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use %q builtin func as value, expected expression at %d:%d-%d", t.Name.Value, t.Start().Line, t.Start().Column, t.End().Column)})
			return TInvalid, nil
		}

		return sym.Type, &IdentExpr{Type: sym.Type, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{}), Value: t.Name.Value}

	case *ast.UnaryExpr:
		right, ex := c.checkExprInCurrentMode(t.Right, exprConfig{})
		if SupportsUnaryOp(right, t.Operator.Kind) {
			return right, &UnaryExpr{Type: right, Operator: t.Operator.Kind, Right: ex}
		}
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid unary operatation %q with type %s at %d:%d", t.Operator.Value, right.String(), t.Operator.Line, t.Operator.Column)})
		return TInvalid, nil

	case *ast.BinaryExpr:
		left, lex := c.checkExprInCurrentMode(t.Left, exprConfig{})
		right, rex := c.checkExprInCurrentMode(t.Right, exprConfig{})

		if IsIdentical(left, right) && SupportsBinaryOp(left, t.Operator.Kind) {
			switch t.Operator.Kind {
			case token.Eq, token.Neq, token.And, token.Or, token.Lt, token.Lte, token.Gt, token.Gte:
				return TBool, &BinaryExpr{Type: TBool, Left: lex, Operator: t.Operator.Kind, Right: rex}

			default:
				return left, &BinaryExpr{Type: left, Left: lex, Operator: t.Operator.Kind, Right: rex}
			}
		}
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid binary operation %q of type %q with type %q at %d:%d", t.Operator.Value, left.String(), right.String(), t.Operator.Line, t.Operator.Column)})
		return TInvalid, nil

	case *ast.CallExpr:
		var ce CallExpr
		if sel, ok := t.Callee.(*ast.SelectorExpr); ok {
			var selx SelectorExpr
			selType, selExpr := c.checkExprInCurrentMode(sel.X, exprConfig{})
			if named, isNamed := selType.(*NamedType); isNamed {
				if method, isMethod := c.lookupMethodType(named, sel.Selector.Value); isMethod {
					selx.IsMethod = true
					if len(t.Args) != len(method.FuncType.Params) {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("too many arguments for %q func params, expected %d got %d at %d:%d-%d", method.Name, len(method.FuncType.Params), len(t.Args), t.Start().Line, t.LParen.Column, t.RParen.Column)})
						return TInvalid, nil
					}
					selx.X = selExpr
					selx.Selector = sel.Selector.Value
					ce.IsMethod = isMethod
					for k, v := range method.FuncType.Params {
						x, argExpr := c.checkExprInCurrentMode(t.Args[k], exprConfig{})
						if !IsAssignableTo(v.Type, x) {
							c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign value of type %q to const of type %q at %d:%d-%d", stringifyType(v.Type), stringifyType(x), t.LParen.Line, t.LParen.Column, t.RParen.Column)})
							return TInvalid, nil
						}
						selx.Args = append(selx.Args, argExpr)
					}
					selx.ReturnedValueCount = len(method.FuncType.Results)
					ce.Callee = &selx
					ce.CalleeType = method
					ce.ReturnedValueCount = len(method.FuncType.Results)
					if len(method.FuncType.Results) == 0 {
						return nil, &ce
					}
					if len(method.FuncType.Results) > 1 {
						return method, &ce
					}
					return method.FuncType.Results[0].Type, &ce
				}
			}
		}

		calleeType, calleeExpr := c.checkExpr(t.Callee, exprConfig{allowTypeIdentifier: true, isBuiltinFuncCallee: true})
		if named, ok := calleeType.(*NamedType); ok {
			if len(t.Args) != 1 {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("too many arguments in %q, expected 1 got %d at %d:%d-%d", named.Name, len(t.Args), t.Callee.Start().Line, t.Callee.Start().Column, t.Callee.End().Column)})
				return TInvalid, nil
			}
			arg, _ := c.checkExprInCurrentMode(t.Args[0], exprConfig{})
			if IsConvertibleTo(arg, named) {
				return named, calleeExpr
			}
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot convert %q to %q at %d:%d-%d", stringifyType(arg), named.Name, t.Args[0].Start().Line, t.Args[0].Start().Column, t.Args[0].End().Column)})
			return TInvalid, nil
		}

		if builtin, ok := calleeType.(*BuiltinType); ok {
			if len(t.Args) != 1 {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("too many arguments in %#v, expected 1 got %d at %d:%d-%d", expr, len(t.Args), t.LParen.Line, t.LParen.Column, t.RParen.Column)})
				return TInvalid, nil
			}

			arg, ex := c.checkExprInCurrentMode(t.Args[0], exprConfig{})
			if IsConvertibleTo(arg, builtin) {
				return calleeType, &ConversionExpr{To: calleeType, Value: ex}
			}
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot convert %q to %q at %d:%d-%d", stringifyType(arg), stringifyType(builtin), t.Args[0].Start().Line, t.Args[0].Start().Column, t.Args[0].End().Column)})
			return TInvalid, nil
		}

		fn, ok := calleeType.(*FuncMethod)
		if !ok {
			return TInvalid, nil
		}
		if len(t.Args) != len(fn.FuncType.Params) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("too many arguments for %q func params, expected %d got %d at %d:%d-%d", fn.Name, len(fn.FuncType.Params), len(t.Args), t.LParen.Line, t.LParen.Column, t.RParen.Column)})
			return TInvalid, nil
		}

		ce.IsFunc = ok
		for k, v := range fn.FuncType.Params {
			x, argExpr := c.checkExprInCurrentMode(t.Args[k], exprConfig{})
			if !IsAssignableTo(v.Type, x) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign value of type %q to var of type %q at %d:%d-%d", stringifyType(v.Type), stringifyType(x), t.Args[k].Start().Line, t.Args[k].Start().Column, t.Args[k].End().Column)})
				return TInvalid, nil
			}
			ce.Args = append(ce.Args, argExpr)
		}
		ce.Callee = calleeExpr
		ce.CalleeType = calleeType
		ce.ReturnedValueCount = len(fn.FuncType.Results)
		if len(fn.FuncType.Results) == 0 {
			return nil, &ce
		}
		if len(fn.FuncType.Results) > 1 {
			return calleeType, &ce
		}
		return fn.FuncType.Results[0].Type, &ce

	case *ast.ParenExpr:
		return c.checkExprInCurrentMode(t.Inner, config)

	case *ast.IndexExpr:
		baseType, baseExpr := c.checkExprInCurrentMode(t.X, exprConfig{})
		underlying := UnwrapNamed(baseType)
		indexType, indexExpr := c.checkExprInCurrentMode(t.Index, exprConfig{})
		idxExpr := &IndexExpr{X: baseExpr, Index: indexExpr}

		switch decl := underlying.(type) {
		case *SliceType:
			if !IsIdentical(indexType, TInt) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid index expression of type %q at %d:%d-%d", stringifyType(indexType), t.Index.Start().Line, t.Index.Start().Column, t.Index.End().Column)})
				return TInvalid, nil
			}

			if indeX, ok := c.evalArrayLen(t.Index); ok {
				if indeX < 0 {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("negative index expression is forbidden at %d:%d-%d", t.Index.Start().Line, t.Index.Start().Column, t.Index.End().Column)})
					return TInvalid, nil
				}
			}
			return decl.Elem, idxExpr

		case *ArrayType:
			if !IsIdentical(indexType, TInt) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid index expression of type %q at %d:%d-%d", stringifyType(indexType), t.Index.Start().Line, t.Index.Start().Column, t.Index.End().Column)})
				return TInvalid, nil
			}

			if indeX, ok := c.evalArrayLen(t.Index); ok {
				if indeX < 0 {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("negative index expression is forbidden at %d:%d-%d", t.Index.Start().Line, t.Index.Start().Column, t.Index.End().Column)})
					return TInvalid, nil
				}

				if indeX >= decl.Len {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unbound index expression, %d > %d at %d:%d-%d", indeX, decl.Len, t.Index.Start().Line, t.Index.Start().Column, t.Index.End().Column)})
					return TInvalid, nil
				}
			}

			return decl.Elem, idxExpr

		case *MapType:
			if !IsIdentical(decl.Key, indexType) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid map index expression of type %q at %d:%d-%d", stringifyType(indexType), t.Index.Start().Line, t.Index.Start().Column, t.Index.End().Column)})
				return TInvalid, nil
			}
			if config.isWriteIndexingAssigment {
				return decl.Value, idxExpr
			}
			typ := &MultiValueType{Values: []Type{decl.Value, TBool}, kind: multiValueMapX}
			return typ, &MultiValueExpr{Type: typ, Values: []Expr{idxExpr}}

		case *HashMapType:
			if !IsIdentical(decl.Key, indexType) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid hashmap index expression of type %q at %d:%d-%d", stringifyType(indexType), t.Index.Start().Line, t.Index.Start().Column, t.Index.End().Column)})
				return TInvalid, nil
			}
			if config.isWriteIndexingAssigment {
				return decl.Value, idxExpr
			}
			typ := &MultiValueType{Values: []Type{decl.Value, TBool}, kind: multiValueMapX}
			return typ, &MultiValueExpr{Type: typ, Values: []Expr{idxExpr}}

		default:
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported expression %#v at %d:%d-%d", t.X, t.X.Start().Line, t.X.Start().Column, t.X.End().Column)})
			return TInvalid, nil
		}

	case *ast.SelectorExpr:
		return c.checkSelectorExpr(t, exprConfig{isStructFieldAssignment: config.isStructFieldAssignment})

	case *ast.MakeExpr:
		typ := c.resolveType(t.Type)
		makeExpr := &MakeExpr{Type: typ}

		if len(t.Args) == 1 {
			capacityType, capacityExpr := c.checkExprInCurrentMode(t.Args[0], exprConfig{})
			if !IsIdentical(TUInt, capacityType) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid capacity type, expected %q, got %q at %d:%d-%d", stringifyType(TUInt), stringifyType(capacityType), t.Args[0].Start().Line, t.Args[0].Start().Column, t.Args[0].End().Column)})
				return TInvalid, nil
			}
			makeExpr.Args = append(makeExpr.Args, capacityExpr)
		}

		return typ, makeExpr

	case *ast.StructExpr:
		var sym *Symbol
		if c.useScope {
			sym = c.scope.Lookup(t.Name.Value)
		} else {
			sym = c.pkgScope.Lookup(t.Name.Value)
		}

		if sym == nil || sym.Type == nil {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("struct %q not found at %d:%d-%d", t.Name.Value, t.Start().Line, t.Start().Column, t.End().Column)})
			return TInvalid, nil
		}

		if sym.Kind != SymType {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("%q must be a type at %d:%d-%d", t.Name.Value, t.Start().Line, t.Start().Column, t.End().Column)})
			return TInvalid, nil
		}

		nt, nok := sym.Type.(*NamedType)
		if !nok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("%q must be a named type got %q at %d:%d-%d", t.Name.Value, stringifyType(nt), t.Start().Line, t.Start().Column, t.End().Column)})
			return TInvalid, nil
		}

		st, ok := UnwrapNamed(nt).(*StructType)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("%q is not a struct, got %q at %d:%d-%d", t.Name.Value, stringifyType(st), t.Start().Line, t.Start().Column, t.End().Column)})
			return TInvalid, nil
		}

		structExpr := &StructExpr{Name: t.Name.Value, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{})}
		if len(st.Fields) != len(t.Fields) {
			if shd := c.isStructHasDefaults(st.Decl, t, st); len(shd.defaults) > 0 {
				if shd.hasErrors {
					return TInvalid, nil
				}

				for _, v := range t.Fields {
					ftyp, fexpr := c.checkExprInCurrentMode(v.Value, exprConfig{})
					styp, _, index := lookupStructField(st, v.Key.Value)
					if !IsAssignableTo(styp, ftyp) {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid field %q type in struct %q, expected %q, got %q at %d:%d-%d", v.Key.Value, t.Name.Value, stringifyType(styp), stringifyType(ftyp), v.Value.Start().Line, v.Value.Start().Column, v.Value.End().Column)})
						return TInvalid, nil
					}

					structExpr.Fields = append(structExpr.Fields, StructFieldExpr{
						Key:     v.Key.Value,
						Type:    ftyp,
						RawType: st.Fields[index].RawType,
						Value:   fexpr,
					})
				}

				for _, v := range shd.defaults {
					styp, _, index := lookupStructField(st, v.Name.Value)
					structExpr.Fields = append(structExpr.Fields, StructFieldExpr{
						Key:     v.Name.Value,
						Type:    styp,
						RawType: st.Fields[index].RawType,
						Value:   st.Fields[index].Default,
					})
				}

				if len(shd.notSupplied) == 0 {
					return sym.Type, structExpr
				}
			}

			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid struct %q signature, expected %d fields, got %d at %d:%d-%d", t.Name.Value, len(st.Fields), len(t.Fields), t.Start().Line, t.Start().Column, t.End().Column)})
			return TInvalid, nil
		}

		seen := make(map[string]bool, len(t.Fields))
		for _, v := range t.Fields {
			if seen[v.Key.Value] {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("duplicate field %q in struct expression %q at %d:%d", v.Key.Value, t.Name.Value, v.Key.Line, v.Key.Column)})
				return TInvalid, nil
			}

			ftyp, fexpr := c.checkExprInCurrentMode(v.Value, exprConfig{})
			styp, sok, index := lookupStructField(st, v.Key.Value)
			if !sok {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unknown field %q in struct %q at %d:%d", v.Key.Value, t.Name.Value, v.Key.Line, v.Key.Column)})
				return TInvalid, nil
			}

			if !IsAssignableTo(styp, ftyp) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid field %q type in struct %q, expected %q, got %q at %d:%d-%d", v.Key.Value, t.Name.Value, stringifyType(styp), stringifyType(ftyp), v.Value.Start().Line, v.Value.Start().Column, v.Value.End().Column)})
				return TInvalid, nil
			}

			structExpr.Fields = append(structExpr.Fields, StructFieldExpr{
				Key:     v.Key.Value,
				Type:    ftyp,
				RawType: st.Fields[index].RawType,
				Value:   fexpr,
			})

			seen[v.Key.Value] = true
		}

		return sym.Type, structExpr

	default:
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported expression %#v", expr)})
		return TInvalid, nil
	}
}

// isMapKeyType validates provided type as key type
func isMapKeyType(t Type) bool {
	// floats are strictly forbidden as map keys because of precision issues
	// and other behaviours defined by IEEE-754 with floating points
	if IsInteger(t) || IsBool(t) || IsString(t) {
		return true
	}
	return false
}

// checkFuncBodies validates functions bodies.
// An error is emitted if any
func (c *Checker) checkFuncBodies() {
	for _, fn := range c.funcDecls {
		c.checkFuncBody(fn)
	}

	for _, fn := range c.methodDecls {
		c.checkMethodBody(fn)
	}
}

// checkFuncBody validates function body.
// An error is emitted if any
func (c *Checker) checkFuncBody(fn *ast.FuncDecl) {
	oldScope := c.scope
	oldFunc := c.currentFunc
	oldUseScope := c.useScope
	oldInComptimeFunc := c.inComptimeFunc
	defer func() {
		c.scope = oldScope
		c.currentFunc = oldFunc
		c.useScope = oldUseScope
		c.inComptimeFunc = oldInComptimeFunc
	}()

	sym := c.pkgScope.Lookup(fn.Name.Value)
	if sym == nil {
		return
	}

	fnType, ok := sym.Type.(*FuncMethod)
	if !ok {
		return
	}

	c.currentFunc = fnType.FuncType
	c.scope = NewScope(c.pkgScope)
	c.useScope = true
	c.inComptimeFunc = sym.IsComptime

	for _, p := range fnType.FuncType.Params {
		if !c.declareNoShadow(c.scope, &Symbol{
			Name:       p.Name,
			Kind:       SymVar,
			Type:       p.Type,
			IsComptime: c.inComptimeFunc,
		}, "variable") {
			continue
		}
	}

	for _, p := range fnType.FuncType.Results {
		if !c.declareNoShadow(c.scope, &Symbol{
			Name:       p.Name,
			Kind:       SymVar,
			Type:       p.Type,
			IsComptime: c.inComptimeFunc,
		}, "variable") {
			continue
		}
	}

	blockStmt := c.checkBlockStmt(fn.Body, nil)
	if len(fnType.FuncType.Results) > 0 && blockStmt.returnFlowResult == flowFallsThrough {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("missing return statement")})
		return
	}

	fd := &FuncDecl{
		Name:    sym.Name,
		Symbol:  resolvedSymbol(sym, resolvedSymbolConfig{isFunc: true, isMultiValue: len(fnType.FuncType.Results) > 1}),
		Params:  fnType.FuncType.Params,
		Results: fnType.FuncType.Results,
	}

	if blockStmt.blockStmt != nil {
		fd.Body = &BlockStmt{blockStmt.blockStmt}
	}
	c.program.Files[c.programFileIndex].Decls = append(c.program.Files[c.programFileIndex].Decls, fd)
}

// checkMethodBody validates method.
// An error is emitted if any
func (c *Checker) checkMethodBody(fn *ast.FuncDecl) {
	oldScope := c.scope
	oldFunc := c.currentFunc
	oldUseScope := c.useScope
	defer func() {
		c.scope = oldScope
		c.currentFunc = oldFunc
		c.useScope = oldUseScope
	}()

	recvType := c.resolveType(fn.Receiver.Type)
	namedRcv, ok := recvType.(*NamedType)
	if !ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("receiver must be a named type got %#v at %d:%d-%d", namedRcv, fn.Receiver.LParen.Line, fn.Receiver.LParen.Column, fn.Receiver.RParen.Column)})
		return
	}

	if _, ok := UnwrapNamed(namedRcv).(*SliceType); ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("slice type receiver is forbidden at %d:%d-%d", fn.Receiver.LParen.Line, fn.Receiver.LParen.Column, fn.Receiver.RParen.Column)})
		return
	}

	if _, ok := UnwrapNamed(namedRcv).(*ArrayType); ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("array type receiver is forbidden at %d:%d-%d", fn.Receiver.LParen.Line, fn.Receiver.LParen.Column, fn.Receiver.RParen.Column)})
		return
	}

	if _, ok := UnwrapNamed(namedRcv).(*MapType); ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("map type receiver is forbidden at %d:%d-%d", fn.Receiver.LParen.Line, fn.Receiver.LParen.Column, fn.Receiver.RParen.Column)})
		return
	}

	if _, ok := UnwrapNamed(namedRcv).(*HashMapType); ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("hashmap type receiver is forbidden at %d:%d-%d", fn.Receiver.LParen.Line, fn.Receiver.LParen.Column, fn.Receiver.RParen.Column)})
		return
	}

	method, ok := c.lookupMethodType(namedRcv, fn.Name.Value)
	if !ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("method type undefined at %d:%d", fn.Name.Line, fn.Name.Column)})
		return
	}

	c.currentFunc = method.FuncType
	c.scope = NewScope(c.pkgScope)
	c.useScope = true

	symr := &Symbol{
		Name: fn.Receiver.Name.Value,
		Kind: SymVar,
		Type: recvType,
	}

	if !c.declareNoShadow(c.scope, symr, "receiver") {
		return
	}

	for _, p := range method.FuncType.Params {
		if !c.declareNoShadow(c.scope, &Symbol{
			Name: p.Name,
			Kind: SymVar,
			Type: p.Type,
		}, "variable") {
			return
		}
	}

	for _, p := range method.FuncType.Results {
		if !c.declareNoShadow(c.scope, &Symbol{
			Name: p.Name,
			Kind: SymVar,
			Type: p.Type,
		}, "variable") {
			continue
		}
	}

	blockStmt := c.checkBlockStmt(fn.Body, nil)
	if len(method.FuncType.Results) > 0 && blockStmt.returnFlowResult == flowFallsThrough {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("missing return statement")})
		return
	}

	rcv := &Receiver{
		Name:    fn.Receiver.Name.Value,
		Symbol:  resolvedSymbol(symr, resolvedSymbolConfig{isMethod: true, isMultiValue: len(method.FuncType.Results) > 1}),
		Type:    recvType,
		RawType: fn.Receiver.RawType,
	}

	fd := &FuncDecl{
		Name:     fn.Name.Value,
		Symbol:   resolvedSymbol(c.pkgScope.Lookup(fn.Name.Value), resolvedSymbolConfig{isMethod: true, isMultiValue: len(method.FuncType.Results) > 1}),
		Receiver: rcv,
		Params:   method.FuncType.Params,
		Results:  method.FuncType.Results,
	}

	if blockStmt.blockStmt != nil {
		fd.Body = &BlockStmt{blockStmt.blockStmt}
	}
	c.program.Files[c.programFileIndex].Decls = append(c.program.Files[c.programFileIndex].Decls, fd)
}

// checkBlockStmt loops over block statements to check/declare them
// within its dedicated local scope
func (c *Checker) checkBlockStmt(block *ast.BlockStmt, returnInputVarsInitialized []string) (st stmtInfo) {
	if block == nil {
		st.returnFlowResult = flowFallsThrough
		st.returnedInputVarsInitialized = nil
		return
	}

	oldScope := c.scope
	defer func() {
		c.scope = oldScope
	}()

	blockScope := NewScope(c.scope)
	c.scope = blockScope

	var (
		cStmt stmtInfo
		bStmt []Stmt
	)
	flow := flowFallsThrough
	flowInfFor := flowFallsThrough
	flowInfForIndex := 0
	for i, stmt := range block.Stmts {
		if flow == flowReturns || flow == flowBothIfContinuesInfFor || flowInfFor == flowInfForNoBreakFound {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unreachable code at %d:%d-%d", stmt.Start().Line, stmt.Start().Column, stmt.End().Column)})
			return
		}

		if _, ok := stmt.(*ast.BreakStmt); ok {
			if i != len(block.Stmts)-1 {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("break must be the last statement of this block at %d:%d-%d", stmt.Start().Line, stmt.Start().Column, stmt.End().Column)})
				return
			}
		}

		if _, ok := stmt.(*ast.ContinueStmt); ok {
			if i != len(block.Stmts)-1 {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("continue must be the last statement of this block at %d:%d-%d", stmt.Start().Line, stmt.Start().Column, stmt.End().Column)})
				return
			}
		}

		// At first iteration, we need to hace block stmt return values
		// but after that we need to take result from statement iteration
		// and pass it down to the next one not to loose context
		if i == 0 {
			cStmt = c.checkStmt(stmt, returnInputVarsInitialized)
		} else {
			cStmt = c.checkStmt(stmt, cStmt.returnedInputVarsInitialized)
		}

		returnInputVarsInitialized = slices.Clone(cStmt.returnedInputVarsInitialized)
		bStmt = append(bStmt, cStmt.blockStmt...)
		st.continues = cStmt.continues

		if flow == flowFallsThrough {
			switch cStmt.returnFlowResult {
			case flowBothIfContinuesInfFor:
				flow = flowBothIfContinuesInfFor
			case flowInfForNoBreakFound:
				flow = flowFallsThrough
				flowInfFor = flowInfForNoBreakFound
				flowInfForIndex = i
			case flowReturns:
				flow = flowReturns
			}
		}
		if i > flowInfForIndex {
			flowInfFor = flowFallsThrough
		}
	}

	st.returnFlowResult = flow
	st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	st.blockStmt = bStmt
	return
}

// checkStmt checks all possible statements kind.
// This is splitted here for reusability
func (c *Checker) checkStmt(stmt ast.Stmt, returnInputVarsInitialized []string) (st stmtInfo) {
	flow := flowFallsThrough

	switch t := stmt.(type) {
	case *ast.DeclStmt:
		switch decl := t.Decl.(type) {
		case *ast.ConstDecl:
			st.blockStmt = append(st.blockStmt, &DeclStmt{c.checkScopeConstDecl(decl)})

		case *ast.VarDecl:
			st.blockStmt = append(st.blockStmt, &DeclStmt{c.checkScopeVarDecl(decl)})

		case *ast.DefinedTypeDecl:
			if x := c.checkDefinedTypeDecl(decl); x != nil {
				st.blockStmt = append(st.blockStmt, &DeclStmt{x})
			}

		case *ast.StructDecl:
			if x := c.checkStructDecl(decl); x != nil {
				st.blockStmt = append(st.blockStmt, &DeclStmt{x})
			}

		case *ast.EnumDecl:
			if x := c.checkEnumDecl(decl); x != nil {
				st.blockStmt = append(st.blockStmt, &DeclStmt{x})
			}

		case *ast.SumDecl:
			if x := c.checkSumDecl(decl); x != nil {
				st.blockStmt = append(st.blockStmt, &DeclStmt{x})
			}

		case *ast.InterfaceDecl:
			if x := c.checkInterfaceDecl(decl); x != nil {
				st.blockStmt = append(st.blockStmt, &DeclStmt{x})
			}

		default:
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported declaration %#v at %d:%d-%d", decl, decl.Start().Line, decl.Start().Column, decl.End().Column)})
		}

	case *ast.AssignStmt:
		rvi, cStmt := c.checkAssignmentStmt(t, returnInputVarsInitialized)
		returnInputVarsInitialized = slices.Clone(rvi)
		st.blockStmt = append(st.blockStmt, cStmt)

	case *ast.ReturnStmt:
		rflow, expr := c.checkReturnStmt(t, returnInputVarsInitialized)
		flow = rflow
		st.blockStmt = append(st.blockStmt, &ReturnStmt{expr})

	case *ast.IncDecStmt:
		if incDec := c.checkIncDecStmt(t); incDec != nil {
			st.blockStmt = append(st.blockStmt, incDec)
		}

	case *ast.ExprStmt:
		st.blockStmt = append(st.blockStmt, c.checkExprStmt(t))

	case *ast.IfStmt:
		return c.checkIfStmt(t, returnInputVarsInitialized)

	case *ast.ForStmt:
		return c.checkForStmt(t, returnInputVarsInitialized)

	case *ast.RangeStmt:
		return c.checkRangeStmt(t, returnInputVarsInitialized)

	case *ast.SwitchStmt:
		return c.checkSwitchStmt(t, returnInputVarsInitialized)

	case *ast.FallThroughStmt:
		c.checkFallThroughStmt(t)

	case *ast.BreakStmt:
		returnInputVarsInitialized = c.checkBreakStmt(t, returnInputVarsInitialized)
		brk := BreakStmt(token.KWBreak)
		st.blockStmt = append(st.blockStmt, &brk)

	case *ast.ContinueStmt:
		st.continues = c.checkContinueStmt(t)
		cte := ContinueStmt(token.KWContinue)
		st.blockStmt = append(st.blockStmt, &cte)

	default:
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported statement %#v at %d:%d-%d", stmt, stmt.Start().Line, stmt.Start().Column, stmt.End().Column)})
	}

	st.returnFlowResult = flow
	st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	return
}

// checkScopeConstDecl validates constant targetType and valueType.
// An error is emitted if any
func (c *Checker) checkScopeConstDecl(decl *ast.ConstDecl) Decl {
	if _, ok := decl.Init.(*ast.MakeExpr); ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("make expression is forbidden as assignment to const at %d:%d-%d", decl.Init.Start().Line, decl.Init.Start().Column, decl.Init.End().Column)})
		return nil
	}

	targetType := c.checkTypeInCurrentMode(c.resolveType(decl.Type))
	valueType, expr := c.checkExprInCurrentMode(decl.Init, exprConfig{})

	if !IsAssignableTo(targetType, valueType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot (re)assign value of type %s to const of type %s at %d:%d-%d", stringifyType(valueType), stringifyType(targetType), decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return nil
	}

	// We currently forbid map assigment because it's a mutable object.
	// To do that we need to clone this object which is not supported
	_, isMap := UnwrapNamed(targetType).(*MapType)
	_, isHashMap := UnwrapNamed(targetType).(*HashMapType)
	if isMap || isHashMap {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigning map/hashmap to const is forbidden at %d:%d-%d", decl.Init.Start().Line, decl.Init.Start().Column, decl.Init.End().Column)})
		return nil
	}

	if !c.declareNoShadow(c.scope, &Symbol{
		Name:       decl.Name.Value,
		Kind:       SymConst,
		Type:       targetType,
		Decl:       decl,
		IsComptime: c.inComptimeFunc,
	}, "const") {
		return nil
	}

	sym := c.scope.Lookup(decl.Name.Value)
	return &ConstDecl{Name: sym.Name, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{}), Init: expr}
}

// checkScopeVarDecl validates constant targetType and valueType.
// An error is emitted if any
func (c *Checker) checkScopeVarDecl(decl *ast.VarDecl) Decl {
	targetType := c.checkTypeInCurrentMode(c.resolveType(decl.Type))
	valueType, expr := c.checkExprInCurrentMode(decl.Init, exprConfig{})

	if !IsAssignableTo(targetType, valueType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign value of type %q to var of type %q at %d:%d-%d", stringifyType(valueType), stringifyType(targetType), decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return nil
	}

	if !c.declareNoShadow(c.scope, &Symbol{
		Name:       decl.Name.Value,
		Kind:       SymVar,
		Type:       targetType,
		Decl:       decl,
		IsComptime: c.inComptimeFunc,
	}, "variable") {
		return nil
	}

	sym := c.scope.Lookup(decl.Name.Value)
	return &VarDecl{Name: sym.Name, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{}), Init: expr}
}

// checkAssignableExpr returns valid assignable expression.
// exprConfig.isWriteIndexingAssigment parameter must be only set to true for statements map/hashmaps like m["a"]="b".
// Therefore, exprConfig.isWriteIndexingAssigment is only for index expression.
// An error is emitted if any.
func (c *Checker) checkAssignableExpr(expr ast.Expr, config exprConfig) (Type, Expr) {
	switch t := expr.(type) {
	case *ast.IdentExpr:
		return c.checkExprInCurrentMode(t, exprConfig{})

	case *ast.IndexExpr:
		return c.checkExprInCurrentMode(t, config)

	case *ast.SelectorExpr:
		typ, selx := c.checkSelectorExpr(t, config)
		if _, ok := typ.(*FuncMethod); ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("methods are not assignable at %d:%d-%d", expr.Start().Line, expr.Start().Column, expr.End().Column)})
			return TInvalid, nil
		}
		return typ, selx

	default:
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported expression %#v at %d:%d-%d", expr, expr.Start().Line, expr.Start().Column, expr.End().Column)})
		return TInvalid, nil
	}
}

// checkSimpleAssignStmt validates simple assigment statements like x = 1 where x has already been defined.
// An error is emitted if any
func (c *Checker) checkSimpleAssignStmt(decl *ast.AssignStmt, returnInputVarsInitialized []string) ([]string, Stmt) {
	/* the rule for multiple assigment:
	ex: f() (int, int)
	a, b = f() // OK
	a, _ = f() // OK
	_, b = f() // OK
	_, _ = f() // OK
	a, b, c, d = f(), f() // NOK to prevent user errors

	ex: f() int
	a, b = f(), f() // OK
	a, b = f(), f() // OK

	others:
	a = int(0) // OK
	a, b = int(0), int(1) // OK
	*/

	stmt := &AssignmentStmt{Operator: decl.Operator.Kind}
	for index, right := range decl.Right {
		valueType, valueExpr := c.checkExprInCurrentMode(right, exprConfig{})
		if IsInvalid(valueType) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("expression type is invalid %q at %d:%d-%d", stringifyType(valueType), right.Start().Line, right.Start().Column, right.End().Column)})
			return nil, nil
		}

		var (
			fm     *FuncMethod
			isFunc bool
		)
		fn, isCallExpr := valueExpr.(*CallExpr)
		if isCallExpr {
			fm, isFunc = fn.CalleeType.(*FuncMethod)
		}
		isValidCall := isCallExpr && (fn.IsFunc || fn.IsMethod) && isFunc
		isMultiValueCall := isCallExpr && (fn.IsFunc || fn.IsMethod) && isFunc && fn.ReturnedValueCount > 1
		if isMultiValueCall {
			if len(fm.FuncType.Results) > 1 && len(decl.Right) > 1 {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("multiple assignments with multiple funcs return values are forbidden, expected 1 value type, got %d at %d:%d-%d", len(fm.FuncType.Results), decl.Start().Line, decl.Start().Column, decl.End().Column)})
				return nil, nil
			}

			// single/multiple lhs and 1 rhs
			if len(decl.Right) == 1 {
				if len(fm.FuncType.Results) != len(decl.Left) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assignment mismatch, expected %d variables, got %d at %d:%d-%d", len(fm.FuncType.Results), len(decl.Left), decl.Start().Line, decl.Start().Column, decl.End().Column)})
					return nil, nil
				}

				for k, fnv := range fm.FuncType.Results {
					var (
						sym                     *Symbol
						isStructFieldAssignment bool
					)
					valueType := c.checkTypeInCurrentMode(fnv.Type)
					left := decl.Left[k]
					name, found := exprName(left)
					if !found {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign values to %q at %d:%d-%d", name, left.Start().Line, left.Start().Column, left.End().Column)})
						return nil, nil
					}

					if IsBlank(name) {
						sym = &Symbol{
							Kind: SymVar,
							Type: valueType,
						}
						// Appending with nil is done on purpose for blank vars
						// when having multiple LHS values.
						// This prevents index out of range
						stmt.Left = append(stmt.Left, nil)
					} else {
						sym = c.scope.Lookup(name)
						if sym == nil {
							c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigment %q is undefined at %d:%d-%d", name, left.Start().Line, left.Start().Column, left.End().Column)})
							return nil, nil
						}

						if sym.Kind == SymConst {
							c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("reassign const %q value is forbidden at %d:%d-%d", name, left.Start().Line, left.Start().Column, left.End().Column)})
							return nil, nil
						}

						targetType, targetExpr := c.checkAssignableExpr(left, exprConfig{isWriteIndexingAssigment: true, isStructFieldAssignment: true})
						if !IsAssignableTo(targetType, valueType) {
							c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign value of type %s to variable of type %s at %d:%d-%d", stringifyType(valueType), stringifyType(targetType), right.Start().Line, right.Start().Column, right.End().Column)})
							return nil, nil
						}

						underlying := UnwrapNamed(sym.Type)
						if _, ok := underlying.(*StructType); ok {
							isStructFieldAssignment = true
						}

						if c.currentFunc != nil && decl.Operator.Kind == token.Assign {
							for _, v := range c.currentFunc.Results {
								if v.Name != "" && v.Name == name {
									returnInputVarsInitialized = c.checkReturnVarsInitialized(returnInputVarsInitialized, name)
								}
							}
						}
						stmt.Left = append(stmt.Left, targetExpr)
					}
					stmt.Symbol = append(stmt.Symbol, resolvedSymbol(sym, resolvedSymbolConfig{
						isFunc:                  isValidCall && fn.IsFunc,
						isMethod:                isValidCall && fn.IsMethod,
						isMultiValue:            isMultiValueCall,
						isStructFieldAssignment: isStructFieldAssignment,
					}))
				}

				stmt.Right = append(stmt.Right, valueExpr)
				return returnInputVarsInitialized, stmt
			}
		}

		var sym *Symbol
		multiValue, isMultiValueType := valueType.(*MultiValueType)
		if isMultiValueType {
			if len(decl.Left) != len(multiValue.Values) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assignment mismatch, expected %d variables, got %d at %d:%d-%d", len(multiValue.Values), len(decl.Left), decl.Start().Line, decl.Start().Column, decl.End().Column)})
				return nil, nil
			}

			if len(decl.Left) == len(multiValue.Values) && len(decl.Left) == len(decl.Right) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigning multiple return values plus single one is forbidden at %d:%d", right.Start().Line, right.Start().Column)})
				return nil, nil
			}

			for k, left := range decl.Left {
				var isStructFieldAssignment bool
				name, found := exprName(left)
				if !found {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign values to %q at %d:%d-%d", name, left.Start().Line, left.Start().Column, left.End().Column)})
					return nil, nil
				}

				// TODO: we currenly forbid x,_ := m["id"] and _,_ := m["id"] on purpose
				// BUT we still need to figure out how to enforce the value of x
				// depending on the value of the boolean and how to enforce the boolean check
				nameFirst, foundFirst := exprName(decl.Left[0])
				nameLast, foundLast := exprName(decl.Left[len(multiValue.Values)-1])
				isBlankValueAssigmentMap := multiValue.kind == multiValueMapX && k == 0 && foundFirst && IsBlank(nameFirst)
				isBlankBoolAssigmentMap := multiValue.kind == multiValueMapX && foundLast && IsBlank(nameLast)

				if isBlankValueAssigmentMap && isBlankBoolAssigmentMap {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("both blank identifiers assignment is forbidden for map/hashmap read index at %d:%d-%d", decl.Left[0].Start().Line, decl.Left[0].Start().Column, decl.Left[0].End().Column)})
					return nil, nil
				}

				if isBlankBoolAssigmentMap {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("blank identifier assignment on boolean is forbidden for map/hashmap read index at %d:%d-%d", left.Start().Line, left.Start().Column, left.End().Column)})
					return nil, nil
				}

				valueType := multiValue.Values[k]
				if IsBlank(name) {
					sym = &Symbol{
						Kind:       SymVar,
						Type:       valueType,
						IsComptime: c.inComptimeFunc,
					}
					// Appending with nil is done on purpose for blank vars
					// when having multiple LHS values.
					// This prevents index out of range
					stmt.Left = append(stmt.Left, nil)
				} else {
					sym = c.scope.Lookup(name)
					if sym == nil {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigment %q is undefined at %d:%d-%d", name, left.Start().Line, left.Start().Column, left.End().Column)})
						return nil, nil
					}

					if sym.Kind == SymConst {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("reassign const %q value is forbidden at %d:%d-%d", name, left.Start().Line, left.Start().Column, left.End().Column)})
						return nil, nil
					}

					targetType, targetExpr := c.checkAssignableExpr(left, exprConfig{isWriteIndexingAssigment: true, isStructFieldAssignment: true})
					if IsInvalid(targetType) {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid variable type %s at %d:%d-%d", stringifyType(targetType), left.Start().Line, left.Start().Column, left.End().Column)})
						return nil, nil
					}

					if !IsAssignableTo(targetType, valueType) {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign value of type %s to variable of type %s at %d:%d-%d", stringifyType(valueType), stringifyType(targetType), right.Start().Line, right.Start().Column, right.End().Column)})
						return nil, nil
					}

					underlying := UnwrapNamed(sym.Type)
					if _, ok := underlying.(*StructType); ok {
						isStructFieldAssignment = true
					}

					if c.currentFunc != nil && decl.Operator.Kind == token.Assign {
						for _, v := range c.currentFunc.Results {
							if v.Name != "" && v.Name == name {
								returnInputVarsInitialized = c.checkReturnVarsInitialized(returnInputVarsInitialized, name)
							}
						}
					}
					stmt.Left = append(stmt.Left, targetExpr)
				}
				stmt.Symbol = append(stmt.Symbol, resolvedSymbol(sym, resolvedSymbolConfig{isStructFieldAssignment: isStructFieldAssignment}))
			}
		} else {
			if len(decl.Left) != len(decl.Right) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assignment mismatch, expected %d variable, got %d at %d:%d", len(decl.Right), len(decl.Left), decl.Start().Line, decl.End().Line)})
				return nil, nil
			}

			var isStructFieldAssignment bool
			name, found := exprName(decl.Left[index])
			if !found {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign values to %q at %d:%d-%d", name, decl.Left[index].Start().Line, decl.Left[index].Start().Column, decl.Left[index].End().Column)})
				return nil, nil
			}

			if IsBlank(name) {
				sym = &Symbol{
					Kind:       SymVar,
					Type:       valueType,
					IsComptime: c.inComptimeFunc,
				}
				// Appending with nil is done on purpose for blank vars
				// when having multiple LHS values.
				// This prevents index out of range
				stmt.Left = append(stmt.Left, nil)
			} else {
				sym = c.scope.Lookup(name)
				if sym == nil {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigment %q is undefined at %d:%d-%d", name, decl.Left[index].Start().Line, decl.Left[index].Start().Column, decl.Left[index].End().Column)})
					return nil, nil
				}

				if sym.Kind == SymConst {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("reassign const %q value is forbidden at %d:%d-%d", name, decl.Left[index].Start().Line, decl.Left[index].Start().Column, decl.Left[index].End().Column)})
					return nil, nil
				}

				targetType, targetExpr := c.checkAssignableExpr(decl.Left[index], exprConfig{isWriteIndexingAssigment: true, isStructFieldAssignment: true})
				if !IsAssignableTo(targetType, valueType) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign value of type %s to variable of type %s at %d:%d-%d", stringifyType(valueType), stringifyType(targetType), right.Start().Line, right.Start().Column, right.End().Column)})
					return nil, nil
				}

				underlying := UnwrapNamed(sym.Type)
				if _, ok := underlying.(*StructType); ok {
					isStructFieldAssignment = true
				}

				if c.currentFunc != nil && decl.Operator.Kind == token.Assign {
					for _, v := range c.currentFunc.Results {
						if v.Name != "" && v.Name == name {
							returnInputVarsInitialized = c.checkReturnVarsInitialized(returnInputVarsInitialized, name)
						}
					}
				}
				stmt.Left = append(stmt.Left, targetExpr)
			}
			stmt.Symbol = append(stmt.Symbol, resolvedSymbol(sym, resolvedSymbolConfig{isStructFieldAssignment: isStructFieldAssignment}))
		}

		stmt.Right = append(stmt.Right, valueExpr)
	}

	return returnInputVarsInitialized, stmt
}

// isNumericExpr detects if expression is a numeric only expression
func isNumericExpr(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.IntLitExpr, *ast.FloatLitExpr:
		return true

	case *ast.ParenExpr:
		return isNumericExpr(t.Inner)

	case *ast.BinaryExpr:
		return isNumericExpr(t.Left) && isNumericExpr(t.Right)

	case *ast.UnaryExpr:
		return isNumericExpr(t.Right)

	default:
		return false
	}
}

// checkDefineAssignStmt defines new assigment statement where x := y and y has already been defined.
// define assigment like x := 1 is forbidden as we cannot infer the value type. Is it an int? int32 etc?
// An error is emitted if any
func (c *Checker) checkDefineAssignStmt(decl *ast.AssignStmt) Stmt {
	if len(decl.Right) == 1 {
		stmt := &AssignmentStmt{Operator: decl.Operator.Kind}
		right := decl.Right[0]

		valueType, valueExpr := c.checkExprInCurrentMode(right, exprConfig{})
		fn, isCallExpr := valueExpr.(*CallExpr)
		if IsInvalid(valueType) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("expression type is invalid %q at %d:%d-%d", stringifyType(valueType), right.Start().Line, right.Start().Column, right.End().Column)})
			return nil
		}
		stmt.Right = append(stmt.Right, valueExpr)

		if isNumericExpr(right) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use numeric only expression with define assigment declaration (:=) at %d:%d-%d", right.Start().Line, right.Start().Column, right.End().Column)})
			return nil
		}

		var (
			fm     *FuncMethod
			isFunc bool
		)
		if isCallExpr {
			fm, isFunc = fn.CalleeType.(*FuncMethod)
		}
		isValidCall := isCallExpr && (fn.IsFunc || fn.IsMethod) && isFunc
		isMultiValueCall := isCallExpr && (fn.IsFunc || fn.IsMethod) && isFunc && fn.ReturnedValueCount > 1
		for index, left := range decl.Left {
			x, ok := left.(*ast.IdentExpr)
			if !ok {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variable %#v is not an identifier at %d:%d-%d", left, left.Start().Line, left.Start().Column, left.End().Column)})
				return nil
			}

			var sym *Symbol
			if isValidCall {
				if fn.ReturnedValueCount != len(decl.Left) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assignment mismatch, expected %d variables, got %d at %d:%d-%d", fn.ReturnedValueCount, len(decl.Left), decl.Start().Line, decl.Start().Column, decl.End().Column)})
					return nil
				}

				sym = &Symbol{
					Name:       x.Name.Value,
					Kind:       SymVar,
					Type:       fm.FuncType.Results[index].Type,
					IsComptime: c.inComptimeFunc,
				}
			} else {
				multiValue, isMultiValueType := valueType.(*MultiValueType)
				if isMultiValueType {
					if len(decl.Left) != len(multiValue.Values) {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assignment mismatch, expected %d variables, got %d at %d:%d-%d", len(multiValue.Values), len(decl.Left), decl.Start().Line, decl.Start().Column, decl.End().Column)})
						return nil
					}

					// TODO: we currenly forbid x,_ := m["id"] and _,_ := m["id"] on purpose
					// BUT we still need to figure out how to enforce the value of x
					// depending on the value of the boolean and how to enforce the boolean check
					nameLast, foundLast := exprName(decl.Left[len(multiValue.Values)-1])
					isBlankValueAssigmentMap := multiValue.kind == multiValueMapX && index == 0 && IsBlank(x.Name.Value)
					isBlankBoolAssigmentMap := multiValue.kind == multiValueMapX && foundLast && IsBlank(nameLast)

					if isBlankValueAssigmentMap && isBlankBoolAssigmentMap {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("both blank identifiers assignment is forbidden for map/hashmap read index at %d:%d-%d", decl.Left[0].Start().Line, decl.Left[0].Start().Column, decl.Left[0].End().Column)})
						return nil
					}

					if isBlankBoolAssigmentMap {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("blank identifier assignment on boolean is forbidden for map/hashmap read index at %d:%d-%d", left.Start().Line, left.Start().Column, left.End().Column)})
						return nil
					}

					sym = &Symbol{
						Name:       x.Name.Value,
						Kind:       SymVar,
						Type:       multiValue.Values[index],
						IsComptime: c.inComptimeFunc,
					}
				} else {
					if len(decl.Left) != len(decl.Right) {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assignment mismatch, expected %d variable, got %d at %d:%d-%d", len(decl.Right), len(decl.Left), decl.Start().Line, decl.Start().Column, decl.End().Column)})
						return nil
					}

					sym = &Symbol{
						Name:       x.Name.Value,
						Kind:       SymVar,
						Type:       valueType,
						IsComptime: c.inComptimeFunc,
					}
				}
			}

			if !c.declareNoShadow(c.scope, sym, "variable") {
				return nil
			}
			stmt.Symbol = append(stmt.Symbol, resolvedSymbol(sym, resolvedSymbolConfig{
				isFunc:       isValidCall && fn.IsFunc,
				isMethod:     isValidCall && fn.IsMethod,
				isMultiValue: isMultiValueCall,
			}))
		}
		return stmt
	}

	if len(decl.Left) != len(decl.Right) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assignment mismatch, expected %d variables, got %d at %d:%d-%d", len(decl.Right), len(decl.Left), decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return nil
	}

	stmt := &AssignmentStmt{Operator: decl.Operator.Kind}
	for k, right := range decl.Right {
		valueType, expr := c.checkExprInCurrentMode(right, exprConfig{})
		fn, isCallExpr := expr.(*CallExpr)
		if IsInvalid(valueType) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("expression type is invalid %q at %d:%d-%d", stringifyType(valueType), right.Start().Line, right.Start().Column, right.End().Column)})
			return nil
		}
		stmt.Right = append(stmt.Right, expr)

		if isNumericExpr(right) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use numeric only expression with define assigment declaration (:=) at %d:%d-%d", right.Start().Line, right.Start().Column, right.End().Column)})
			return nil
		}

		x, ok := decl.Left[k].(*ast.IdentExpr)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variable %#v not an identifier at %d:%d-%d", decl.Left[k], decl.Left[k].Start().Line, decl.Left[k].Start().Column, decl.Left[k].End().Column)})
			return nil
		}

		isValidCall := isCallExpr && (fn.IsFunc || fn.IsMethod)
		isMultiValueCall := isCallExpr && (fn.IsFunc || fn.IsMethod) && fn.ReturnedValueCount > 1
		if isMultiValueCall {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("multiple assignments with multiple funcs return values are forbidden, expected 1 value type, got %d at %d:%d-%d", fn.ReturnedValueCount, decl.Start().Line, decl.Start().Column, decl.End().Column)})
			return nil
		}

		multiValue, isMultiValueType := valueType.(*MultiValueType)
		if isMultiValueType {
			if len(decl.Left) == len(multiValue.Values) && len(decl.Left) == len(decl.Right) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigning multiple return values plus single one is forbidden at %d:%d-%d", right.Start().Line, right.Start().Column, right.End().Column)})
				return nil
			}
		}

		sym := &Symbol{
			Name:       x.Name.Value,
			Kind:       SymVar,
			Type:       valueType,
			IsComptime: c.inComptimeFunc,
		}
		if !c.declareNoShadow(c.scope, sym, "variable") {
			return nil
		}
		stmt.Symbol = append(stmt.Symbol, resolvedSymbol(sym, resolvedSymbolConfig{
			isFunc:       isValidCall && fn.IsFunc,
			isMethod:     isValidCall && fn.IsMethod,
			isMultiValue: isMultiValueCall,
		}))
	}
	return stmt
}

// checkReturnStmt checks returned values statement types and length.
// An error is emitted if any
func (c *Checker) checkReturnStmt(decl *ast.ReturnStmt, returnInputVarsInitialized []string) (returnFlow, []Expr) {
	if decl == nil {
		return flowFallsThrough, nil
	}

	// This is needed when we have named returned values initialized and only use "return" keyword.
	// returnInputVarsInitialized have already been validated semanticly so
	// it's safe to compare lengths and return "flowReturns"
	if len(decl.Values) == 0 {
		if c.currentFunc != nil {
			for _, result := range c.currentFunc.Results {
				if isBlankOrEmpty(result.Name) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("naked return requires named return values at %d:%d-%d", decl.Start().Line, decl.Start().Column, decl.End().Column)})
					return flowFallsThrough, nil
				}

				if !slices.Contains(returnInputVarsInitialized, result.Name) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("returning uninitialized variable %q at %d:%d-%d", result.Name, decl.Start().Line, decl.Start().Column, decl.End().Column)})
					return flowFallsThrough, nil
				}
			}
			return flowReturns, nil
		}
	}

	if len(c.currentFunc.Results) != len(decl.Values) {
		if len(decl.Values) == 1 {
			right := decl.Values[0]
			valueType, _ := c.checkExprInCurrentMode(right, exprConfig{})
			fn, isFunc := valueType.(*FuncMethod)
			_, isCall := right.(*ast.CallExpr)
			isValidCall := isFunc && isCall
			if isValidCall && len(c.currentFunc.Results) != len(fn.FuncType.Results) || !isValidCall {
				if mv, ok := valueType.(*MultiValueType); ok {
					if len(mv.Values) != len(c.currentFunc.Results) {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("number of returned values is invalid, expected %d got %d at %d:%d-%d", len(mv.Values), len(c.currentFunc.Results), right.Start().Line, right.Start().Column, right.End().Column)})
						return flowFallsThrough, nil
					}

					for k, v := range c.currentFunc.Results {
						if !IsIdentical(v.Type, mv.Values[k]) {
							c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use a value of type %q as %q in return statement", stringifyType(mv.Values[k]), stringifyType(v.Type))})
							return flowFallsThrough, nil
						}
					}
				} else {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("number of returned values is invalid, expected %d got %d at %d:%d-%d", len(c.currentFunc.Results), len(decl.Values), decl.Values[0].Start().Line, decl.Values[0].Start().Column, decl.Values[0].End().Column)})
					return flowFallsThrough, nil
				}
			}

			if isValidCall {
				for k, v := range fn.FuncType.Results {
					vType := c.checkTypeInCurrentMode(v.Type)
					if !IsIdentical(c.currentFunc.Results[k].Type, vType) {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use a value of type %q as %q in return statement", stringifyType(vType), stringifyType(c.currentFunc.Results[k].Type))})
						return flowFallsThrough, nil
					}
				}
			}
		} else {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("number of returned values is invalid, expected %d got %d at %d:%d-%d", len(c.currentFunc.Results), len(decl.Values), decl.Values[0].Start().Line, decl.Values[0].Start().Column, decl.Values[0].End().Column)})
			return flowFallsThrough, nil
		}
	} else {
		// TODO: a small refactor will be needed later with this and var expr []Expr
		for k, right := range decl.Values {
			valueType, _ := c.checkExprInCurrentMode(right, exprConfig{})
			var x Type
			if mv, ok := valueType.(*MultiValueType); ok {
				if len(mv.Values) != len(decl.Values) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("number of returned values is invalid, expected %d got %d at %d:%d-%d", len(mv.Values), len(c.currentFunc.Results), decl.Values[k].Start().Line, decl.Values[k].Start().Column, decl.Values[k].End().Column)})
					return flowFallsThrough, nil
				}

				if len(decl.Values) == len(mv.Values) && len(decl.Values) == len(c.currentFunc.Results) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("returning multiple return values plus single one is forbidden at %d:%d-%d", decl.Values[k].Start().Line, decl.Values[k].Start().Column, decl.Values[k].End().Column)})
					return flowFallsThrough, nil
				}
			} else {
				x = valueType
				if !IsIdentical(c.currentFunc.Results[k].Type, x) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use a value of type %q as %q in return statement", stringifyType(x), stringifyType(c.currentFunc.Results[k].Type))})
					return flowFallsThrough, nil
				}
			}
		}
	}

	var expr []Expr
	for _, dv := range decl.Values {
		if x, ok := dv.(*ast.IdentExpr); ok {
			for _, r := range c.currentFunc.Results {
				if r.Name == x.Name.Value && !slices.Contains(returnInputVarsInitialized, x.Name.Value) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("returning uninitialized variable %q at %d:%d-%d", x.Name.Value, dv.Start().Line, dv.Start().Column, dv.End().Column)})
				}
			}
		}

		_, e := c.checkExpr(dv, exprConfig{})
		expr = append(expr, e)
	}

	return flowReturns, expr
}

// checkIncDecStmt validates increment/decrement statement.
// An error is emitted if any
func (c *Checker) checkIncDecStmt(decl *ast.IncDecStmt) Stmt {
	switch t := decl.X.(type) {
	case *ast.IdentExpr:
		sym := c.scope.Lookup(t.Name.Value)
		if sym == nil {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigment %q is undefined at %d:%d-%d", t.Name.Value, decl.Start().Line, decl.Start().Column, decl.End().Column)})
			return nil
		}

		if sym.Kind == SymConst {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("const %q cannot be modified at %d:%d-%d", t.Name.Value, decl.Start().Line, decl.Start().Column, decl.End().Column)})
		}

		if !IsNumeric(sym.Type) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variable %q is a non-numeric type at %d:%d-%d", t.Name.Value, decl.Start().Line, decl.Start().Column, decl.End().Column)})
			return nil
		}

		return &IncDecStmt{
			X: &IdentExpr{
				Type:   sym.Type,
				Symbol: resolvedSymbol(sym, resolvedSymbolConfig{}),
				Value:  t.Name.Value,
			},
			Operator: decl.Operator.Kind,
		}

	case *ast.SelectorExpr:
		_, baseExpr := c.checkExprInCurrentMode(decl.X, exprConfig{isStructFieldAssignment: true})

		if selx, ok := baseExpr.(*SelectorExpr); ok {
			if !IsNumeric(selx.LastFieldType) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variable %q is a non-numeric type at %d:%d-%d", selx.Selector, decl.Start().Line, decl.Start().Column, decl.End().Column)})
				return nil
			}

			return &IncDecStmt{
				X:        selx,
				Operator: decl.Operator.Kind,
			}
		}
	}

	c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("BBBvariable %#v is not an identifier at %d:%d-%d", decl, decl.Start().Line, decl.Start().Column, decl.End().Column)})
	return nil
}

// checkDefinedTypeDecl validates type declaration statement.
// An error is emitted if any
func (c *Checker) checkDefinedTypeDecl(decl *ast.DefinedTypeDecl) Decl {
	typ := c.resolveType(decl.Type)
	sym := &Symbol{
		Name: decl.Name.Value,
		Kind: SymType,
		Type: &NamedType{
			Name:           decl.Name.Value,
			Decl:           decl,
			UnderlyingType: typ,
		},
	}
	if !c.declareNoShadow(c.scope, sym, "type") {
		return nil
	}

	return &DefinedTypeDecl{Name: decl.Name.Value, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{}), Type: typ, RawType: decl.RawType}
}

// checkStructDecl validates struct statement.
// An error is emitted if any
func (c *Checker) checkStructDecl(decl *ast.StructDecl) Decl {
	fields := c.resolveStructFields(decl.Fields, true)
	sym := &Symbol{
		Name: decl.Name.Value,
		Kind: SymType,
		Type: &NamedType{
			Name: decl.Name.Value,
			Decl: decl,
			UnderlyingType: &StructType{
				Decl:   decl,
				Fields: fields,
			},
		},
	}
	if !c.declareNoShadow(c.scope, sym, "type") {
		return nil
	}

	sd := &StructDecl{Name: decl.Name.Value, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{})}
	for _, f := range fields {
		sd.Fields = append(sd.Fields, FieldDecl{Name: f.Name, Type: f.Type, Default: f.Default})
	}

	return sd
}

// checkEnumDecl validates struct statement.
// An error is emitted if any
func (c *Checker) checkEnumDecl(decl *ast.EnumDecl) Decl {
	variants := c.resolveEnumVariants(decl.Variants)
	sym := &Symbol{
		Name: decl.Name.Value,
		Kind: SymType,
		Type: &NamedType{
			Name: decl.Name.Value,
			Decl: decl,
			UnderlyingType: &EnumType{
				Decl:     decl,
				Variants: variants,
			},
		},
	}

	if !c.declareNoShadow(c.scope, sym, "type") {
		return nil
	}

	ed := &EnumDecl{Name: decl.Name.Value, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{})}
	ed.Variants = append(ed.Variants, variants...)

	return ed
}

// checkSumDecl validates struct statement.
// An error is emitted if any
func (c *Checker) checkSumDecl(decl *ast.SumDecl) Decl {
	variants := c.resolveSumVariants(decl.Variants)
	sym := &Symbol{
		Name: decl.Name.Value,
		Kind: SymType,
		Type: &NamedType{
			Name: decl.Name.Value,
			Decl: decl,
			UnderlyingType: &SumType{
				Decl:     decl,
				Variants: variants,
			},
		},
	}

	if !c.declareNoShadow(c.scope, sym, "type") {
		return nil
	}

	sd := &SumDecl{Name: decl.Name.Value, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{})}
	sd.Variants = append(sd.Variants, variants...)

	return sd
}

// checkInterfaceDecl validates interface declaration statement.
// An error is emitted if any
func (c *Checker) checkInterfaceDecl(decl *ast.InterfaceDecl) Decl {
	methods := c.resolveInterfaceMethods(decl.Methods)
	sym := &Symbol{
		Name: decl.Name.Value,
		Kind: SymType,
		Type: &NamedType{
			Name: decl.Name.Value,
			Decl: decl,
			UnderlyingType: &InterfaceType{
				Decl:    decl,
				Methods: methods,
			},
		},
	}

	if !c.declareNoShadow(c.scope, sym, "type") {
		return nil
	}

	id := &InterfaceDecl{Name: decl.Name.Value, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{})}
	for _, m := range methods {
		im := InterfaceMethod{Name: m.Name}
		if m.FuncType != nil {
			im.Params = m.FuncType.Params
			im.Results = m.FuncType.Results
		}
		id.Methods = append(id.Methods, im)
	}

	return id
}

// checkImplementsDecl validates "implements" declaration for interface.
// An error is emitted if any
func (c *Checker) checkImplementsDecl(decl *ast.ImplementsDecl) Decl {
	sym := c.pkgScope.Lookup(decl.TypeName.Value)
	if sym == nil || sym.Kind != SymType {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("type %q is undefined at %d:%d-%d", decl.TypeName.Value, decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return nil
	}

	implementer, ok := sym.Type.(*NamedType)
	if !ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("%q is not a named type at %d:%d-%d", decl.TypeName.Value, decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return nil
	}

	if _, ok := UnwrapNamed(implementer).(*InterfaceType); ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("%q cannot implement another interface at %d:%d-%d", decl.TypeName.Value, decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return nil
	}

	ifaceType := c.resolveType(decl.Interface)
	if IsInvalid(ifaceType) {
		return nil
	}

	ifaceNamed, ok := ifaceType.(*NamedType)
	if !ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("implements target must be a named interface at %d:%d-%d", decl.Interface.Start().Line, decl.Interface.Start().Column, decl.Interface.End().Column)})
		return nil
	}

	iface, ok := UnwrapNamed(ifaceNamed).(*InterfaceType)
	if !ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("type %q is not an interface at %d:%d-%d", ifaceNamed.Name, decl.Interface.Start().Line, decl.Interface.Start().Column, decl.Interface.End().Column)})
		return nil
	}

	if !c.implementsInterface(implementer, iface) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("%q interface implementation is invalid at %d:%d-%d", decl.TypeName.Value, decl.Interface.Start().Line, decl.Interface.Start().Column, decl.Interface.End().Column)})
		return nil
	}

	c.implInfos = append(c.implInfos, ImplInfo{
		TypeName:      decl.TypeName.Value,
		Type:          implementer,
		InterfaceName: ifaceNamed.Name,
		Interface:     ifaceNamed,
		Decl:          decl,
	})

	return &ImplementsDecl{Implements: decl.TypeName.Value, Symbol: resolvedSymbol(sym, resolvedSymbolConfig{}), Interface: ifaceType, RawType: decl.RawType}
}

// implementsInterface loops over interface methods to verify if all methods
// have been implemented with the right signatures
func (c *Checker) implementsInterface(named *NamedType, iface *InterfaceType) bool {
	for _, im := range iface.Methods {
		fn, ok := c.lookupMethodType(named, im.Name)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("method %q not implemented", im.Name)})
			return false
		}

		if !IsIdentical(im.FuncType, fn.FuncType) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("wrong method %q signature", im.Name)})
			return false
		}
	}
	return true
}

// lookupMethodType loops over methods to match provided named type and func name.
// It returns its semantic type and true when found
func (c *Checker) lookupMethodType(named *NamedType, name string) (*FuncMethod, bool) {
	if c.methods == nil {
		return nil, false
	}

	if method, ok := c.methods[named]; ok {
		if m, ok := method[name]; ok {
			return m, true
		}
	}
	return nil, false
}

// checkExprStmt validates expression statement.
// It must only validate function/method calls NOT conversion expression like int(x).
// An error is emitted if any
func (c *Checker) checkExprStmt(stmt *ast.ExprStmt) Stmt {
	call, ok := stmt.Expr.(*ast.CallExpr)
	if !ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("call expression statement must be a function call, got %#v at %d:%d", call, stmt.Start().Line, stmt.End().Column)})
		return nil
	}

	cType, expr := c.checkExprInCurrentMode(stmt.Expr, exprConfig{})
	if IsInvalid(cType) {
		return nil
	}

	if _, ok := cType.(*NamedType); ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("named type without assignment is forbidden at %d:%d", stmt.Start().Line, stmt.End().Line)})
		return nil
	}

	if ce, ok := expr.(*CallExpr); ok {
		if fm, ok := ce.CalleeType.(*FuncMethod); ok && len(fm.FuncType.Results) > 0 {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("calling function or method with non empty returned values without assignment is forbidden, expected 0, got %d at %d:%d-%d", len(fm.FuncType.Results), stmt.Start().Line, stmt.Start().Column, stmt.End().Column)})
			return nil
		}
	}

	if _, ok := expr.(*ConversionExpr); ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("conversion expression without assignment is forbidden at %d:%d-%d", stmt.Start().Line, stmt.Start().Column, stmt.End().Column)})
		return nil
	}

	return &ExprStmt{Expr: expr}
}

// checkSelectorExpr validates selector expression and return its type.
// An error is emitted if any
func (c *Checker) checkSelectorExpr(expr *ast.SelectorExpr, config exprConfig) (Type, Expr) {
	baseType, baseExpr := c.checkExprInCurrentMode(expr.X, exprConfig{isStructFieldAssignment: config.isStructFieldAssignment})
	if IsInvalid(baseType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid type %q at %d:%d-%d", stringifyType(baseType), expr.Start().Line, expr.Start().Column, expr.End().Column)})
		return TInvalid, nil
	}

	selx := &SelectorExpr{X: baseExpr, Type: baseType, Selector: expr.Selector.Value}
	underlying := UnwrapNamed(baseType)
	switch t := underlying.(type) {
	case *StructType:
		if named, ok := baseType.(*NamedType); ok {
			if method, isMethod := c.lookupMethodType(named, expr.Selector.Value); isMethod {
				return method, selx
			}
		}

		typ, ok, _ := lookupStructField(t, expr.Selector.Value)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unknown field %q at %d:%d", expr.Selector.Value, expr.Selector.Line, expr.Selector.Column)})
			return TInvalid, nil
		}
		selx.IsStructFieldAssignment = config.isStructFieldAssignment
		selx.IsStructFieldRead = !config.isStructFieldAssignment
		selx.LastFieldType = typ
		return typ, selx

	case *InterfaceType:
		typ, ok := lookupInterfaceMethods(t, expr.Selector.Value)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unknown method %q at %d:%d", expr.Selector.Value, expr.Selector.Line, expr.Selector.Column)})
			return TInvalid, nil
		}
		selx.IsMethod = true
		return typ, selx

	default:
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid type %#v at %d:%d-%d", t, expr.Start().Line, expr.Start().Column, expr.End().Column)})
		return TInvalid, nil
	}
}

// UnwrapNamed returns underlying type if it's a named type otherwise the initial type
func UnwrapNamed(t Type) Type {
	for {
		named, ok := t.(*NamedType)
		if !ok {
			return t
		}
		t = named.UnderlyingType
	}
}

// lookupStructField loops into struct field to match provided name.
// It returns its type, true and field index when found
func lookupStructField(st *StructType, name string) (Type, bool, int) {
	for index, f := range st.Fields {
		if f.Name == name {
			return f.Type, true, index
		}
	}
	return nil, false, 0
}

// lookupInterfaceMethods loops into interface methods to match provided name.
// It returns its type and true when found
func lookupInterfaceMethods(it *InterfaceType, name string) (Type, bool) {
	for i := range it.Methods {
		if it.Methods[i].Name == name {
			return &it.Methods[i], true
		}
	}
	return nil, false
}

// checkIfStmt validates if statement block
func (c *Checker) checkIfStmt(stmt *ast.IfStmt, returnInputVarsInitialized []string) (st stmtInfo) {
	if stmt == nil {
		st.returnFlowResult = flowFallsThrough
		st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
		return
	}

	condType, condExpr := c.checkExprInCurrentMode(stmt.Condition, exprConfig{})
	if !IsBool(condType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("if condition must returned a boolean at %d:%d-%d", stmt.Condition.Start().Line, stmt.Condition.Start().Column, stmt.Condition.End().Column)})
		st.returnFlowResult = flowFallsThrough
		st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
		return
	}

	var (
		initializedIfThen, initializedIfElse bool
		rvi                                  []string
		thenStmt, elseStmt                   stmtInfo
		hir                                  IfStmt
	)

	hir.Condition = condExpr
	copyIf := slices.Clone(returnInputVarsInitialized)
	copyElse := slices.Clone(returnInputVarsInitialized)
	if stmt.Then != nil {
		initializedIfThen = true
		thenStmt = c.checkBlockStmt(stmt.Then, returnInputVarsInitialized)
		hir.Then = thenStmt.blockStmt

		// This is important to have when we are in an infinite for loop statement
		// with an else if statement. So we need to report back when
		// we found a continue statement
		if c.infiniteForStmt {
			st.continues = thenStmt.continues
		}
	}

	if stmt.Else != nil {
		initializedIfElse = true
		switch t := stmt.Else.(type) {
		case *ast.BlockStmt:
			elseStmt = c.checkBlockStmt(t, returnInputVarsInitialized)
		default:
			elseStmt = c.checkStmt(t, returnInputVarsInitialized)
		}
		hir.Else = elseStmt.blockStmt
	}
	st.blockStmt = append(st.blockStmt, &hir)

	if initializedIfThen && initializedIfElse {
		if c.infiniteForStmt && thenStmt.continues && elseStmt.continues {
			st.returnFlowResult = flowBothIfContinuesInfFor
			return
		}

		if thenStmt.returnFlowResult == flowFallsThrough && elseStmt.returnFlowResult == flowFallsThrough {
			var x, y []string
			for _, v := range thenStmt.returnedInputVarsInitialized {
				if !slices.Contains(copyIf, v) {
					x = append(x, v)
				}
			}

			for _, v := range elseStmt.returnedInputVarsInitialized {
				if !slices.Contains(copyElse, v) {
					y = append(y, v)
				}
			}

			for _, v := range x {
				if slices.Contains(y, v) {
					rvi = append(rvi, v)
				}
			}

			for _, v := range copyIf {
				if !slices.Contains(rvi, v) {
					rvi = append(rvi, v)
				}
			}

			if len(x) == 0 {
				rvi = slices.Clone(y)
			}

			if len(x) == 0 && len(y) == 0 {
				rvi = slices.Clone(copyIf)
			}

			if len(x) == 0 && len(y) > 0 {
				rvi = nil
			}

			st.returnFlowResult = flowFallsThrough
			st.returnedInputVarsInitialized = rvi
			return
		}

		if thenStmt.returnFlowResult == flowReturns && elseStmt.returnFlowResult == flowFallsThrough {
			st.returnFlowResult = flowFallsThrough
			st.returnedInputVarsInitialized = slices.Clone(elseStmt.returnedInputVarsInitialized)
			return
		}

		if thenStmt.returnFlowResult == flowFallsThrough && elseStmt.returnFlowResult == flowReturns {
			st.returnFlowResult = flowFallsThrough
			st.returnedInputVarsInitialized = slices.Clone(thenStmt.returnedInputVarsInitialized)
			return
		}

		if thenStmt.returnFlowResult == flowReturns && elseStmt.returnFlowResult == flowReturns {
			st.returnFlowResult = flowReturns
			st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
			return
		}
	}

	if initializedIfThen && !initializedIfElse {
		rvi = slices.Clone(copyIf)
	}

	st.returnFlowResult = flowFallsThrough
	st.returnedInputVarsInitialized = slices.Clone(rvi)
	return
}

// checkForStmt validates plain for statement block
func (c *Checker) checkForStmt(stmt *ast.ForStmt, returnInputVarsInitialized []string) (st stmtInfo) {
	if stmt == nil {
		st.returnFlowResult = flowFallsThrough
		st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
		return
	}

	oldLoopDepth := c.loopDepth
	c.loopDepth++
	oldscope := c.scope
	oldBreakFound := c.breakFound
	oldInfiniteForStmt := c.infiniteForStmt
	oldInSwitchCase := c.inSwitchCase
	oldBreakInputVarsInitialized := slices.Clone(c.breakInputVarsInitialized)
	defer func() {
		c.loopDepth = oldLoopDepth
		c.scope = oldscope
		c.breakFound = oldBreakFound
		c.infiniteForStmt = oldInfiniteForStmt
		c.inSwitchCase = oldInSwitchCase
		c.breakInputVarsInitialized = oldBreakInputVarsInitialized
	}()

	c.scope = NewScope(c.scope)
	c.breakFound = false
	c.inSwitchCase = false

	var initStmt, bodyStmt stmtInfo
	var forStmt ForStmt
	afterInit := slices.Clone(returnInputVarsInitialized)
	if stmt.Init != nil {
		initStmt = c.checkStmt(stmt.Init, returnInputVarsInitialized)
		afterInit = slices.Clone(initStmt.returnedInputVarsInitialized)
		if len(initStmt.blockStmt) > 0 {
			forStmt.Init = initStmt.blockStmt[0]
		}
	}

	if stmt.Condition != nil {
		condType, condExpr := c.checkExprInCurrentMode(stmt.Condition, exprConfig{})
		if !IsBool(condType) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("for condition must return a boolean at %d:%d-%d", stmt.Condition.Start().Line, stmt.Start().Column, stmt.End().Column)})
			st.returnFlowResult = flowFallsThrough
			st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
			return
		}
		forStmt.Condition = condExpr
	}

	if stmt.Post != nil {
		post := c.checkStmt(stmt.Post, nil)
		if len(post.blockStmt) > 0 {
			forStmt.Post = post.blockStmt[0]
		}
	}

	if stmt.Body != nil {
		if stmt.Condition == nil && len(stmt.Body.Stmts) == 0 {
			st.returnFlowResult = flowFallsThrough
			st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
			st.blockStmt = append(st.blockStmt, &forStmt)
			return
		}

		c.infiniteForStmt = stmt.Condition == nil
		bodyStmt = c.checkBlockStmt(stmt.Body, afterInit)
		if stmt.Condition == nil {
			forStmt.Body = BlockStmt{Stmts: bodyStmt.blockStmt}
			st.blockStmt = append(st.blockStmt, &forStmt)
			if c.breakFound {
				st.returnFlowResult = flowFallsThrough
				st.returnedInputVarsInitialized = slices.Clone(c.breakInputVarsInitialized)
				return
			}

			if bodyStmt.returnFlowResult == flowFallsThrough {
				st.returnFlowResult = flowInfForNoBreakFound
			} else {
				st.returnFlowResult = bodyStmt.returnFlowResult
			}
			st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
			return
		}
	}

	if stmt.Condition != nil || c.breakFound {
		forStmt.Body = BlockStmt{Stmts: bodyStmt.blockStmt}
		st.blockStmt = append(st.blockStmt, &forStmt)
		st.returnFlowResult = flowFallsThrough
		st.returnedInputVarsInitialized = slices.Clone(afterInit)
		return
	}

	forStmt.Body = BlockStmt{Stmts: bodyStmt.blockStmt}
	st.blockStmt = append(st.blockStmt, &forStmt)
	st.returnFlowResult = flowReturns
	st.returnedInputVarsInitialized = slices.Clone(afterInit)
	return
}

// checkForStmt validates for assigment statement
func (c *Checker) checkAssignmentStmt(stmt *ast.AssignStmt, returnInputVarsInitialized []string) ([]string, Stmt) {
	var s Stmt
	switch stmt.Operator.Kind {
	case token.Assign, token.PlusEq, token.MinusEq:
		returnInputVarsInitialized, s = c.checkSimpleAssignStmt(stmt, returnInputVarsInitialized)
	case token.Define:
		s = c.checkDefineAssignStmt(stmt)
	default:
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported assigment in for statement %#v at %d:%d-%d", stmt, stmt.Start().Line, stmt.Start().Column, stmt.End().Column)})
	}
	return returnInputVarsInitialized, s
}

// checkRangeStmt validates range statement block
func (c *Checker) checkRangeStmt(stmt *ast.RangeStmt, returnInputVarsInitialized []string) (st stmtInfo) {
	st.returnFlowResult = flowFallsThrough
	st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	if stmt == nil {
		return
	}

	oldLoopDepth := c.loopDepth
	c.loopDepth++
	oldscope := c.scope
	oldBreakFound := c.breakFound
	oldBreakInputVarsInitialized := slices.Clone(c.breakInputVarsInitialized)
	defer func() {
		c.loopDepth = oldLoopDepth
		c.scope = oldscope
		c.breakFound = oldBreakFound
		c.breakInputVarsInitialized = oldBreakInputVarsInitialized
	}()

	c.scope = NewScope(c.scope)
	c.breakFound = false

	iteratorType, iteratorExpr := c.checkExprInCurrentMode(stmt.X, exprConfig{})
	if IsInvalid(iteratorType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("range expression is invalid at %d:%d-%d", stmt.X.Start().Line, stmt.X.Start().Column, stmt.X.End().Column)})
		return
	}

	rstmt := &RangeStmt{Op: stmt.Op.Kind, Range: stmt.Range.Kind, X: iteratorExpr}
	rangekeyType, rangeValueType, ok := rangeVars(iteratorType)
	if !ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported range var type at %d:%d", stmt.X.Start().Line, stmt.X.End().Column)})
		return
	}

	// for range x {}
	if stmt.Op == (token.Token{}) && stmt.Body != nil {
		// Range block must always be a flowFallsThrough as it might not be executed
		bStmt := c.checkBlockStmt(stmt.Body, returnInputVarsInitialized)
		rstmt.Body = BlockStmt{Stmts: bStmt.blockStmt}
		st.blockStmt = append(st.blockStmt, rstmt)
		return
	}

	switch stmt.Op.Kind {
	case token.Assign:
		if stmt.Key != nil && stmt.Value != nil {
			if IsInteger(UnwrapNamed(iteratorType)) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use both key/value with integer iterator type, use only key at %d:%d-%d", stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Value.End().Column)})
				return
			}

			name, found := exprName(stmt.Key)
			if !found {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign values to %q at %d:%d-%d", name, stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}
			sym := c.scope.Lookup(name)
			if sym == nil {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigment %q is undefined at %d:%d-%d", name, stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}

			if sym.Kind == SymConst {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("reassign const %q value is forbidden at %d:%d-%d", name, stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}

			keyType, keyExpr := c.checkExpr(stmt.Key, exprConfig{})
			if stmt.Key.Name.Value != "_" && !IsAssignableTo(rangekeyType, keyType) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid range key type, expected %q, got %q at %d:%d-%d", stringifyType(rangekeyType), stringifyType(keyType), stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}

			rstmt.Key = keyExpr
			name, found = exprName(stmt.Value)
			if !found {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign values to %q at %d:%d-%d", name, stmt.Value.Start().Line, stmt.Value.Start().Column, stmt.Value.End().Column)})
				return
			}

			sym = c.scope.Lookup(name)
			if sym == nil {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigment %q is undefined at %d:%d-%d", name, stmt.Value.Start().Line, stmt.Value.Start().Column, stmt.Value.End().Column)})
				return
			}

			if sym.Kind == SymConst {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("reassign const %q value is forbidden at %d:%d-%d", name, stmt.Value.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}

			valueType, valueExpr := c.checkExpr(stmt.Value, exprConfig{})
			if stmt.Value.Name.Value != "_" && !IsAssignableTo(rangeValueType, valueType) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid range value type, expected %q, got %q at %d:%d-%d", stringifyType(rangeValueType), stringifyType(valueType), stmt.Value.Start().Line, stmt.Value.Start().Column, stmt.Value.End().Column)})
				return
			}

			rstmt.Value = valueExpr
			if c.currentFunc != nil {
				for _, v := range c.currentFunc.Results {
					if v.Name != "" && v.Name == stmt.Key.Name.Value {
						returnInputVarsInitialized = c.checkReturnVarsInitialized(returnInputVarsInitialized, stmt.Key.Name.Value)
					}
					if v.Name != "" && v.Name == stmt.Value.Name.Value {
						returnInputVarsInitialized = c.checkReturnVarsInitialized(returnInputVarsInitialized, stmt.Value.Name.Value)
					}
				}
			}
		} else if stmt.Key != nil {
			if IsBlank(stmt.Key.Name.Value) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("blank identifier for this range key is forbidden at %d:%d", stmt.Key.Start().Line, stmt.Key.Start().Column)})
				return
			}

			name, found := exprName(stmt.Key)
			if !found {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign values to %q at %d:%d-%d", name, stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}

			sym := c.scope.Lookup(name)
			if sym == nil {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("assigment %q is undefined at %d:%d-%d", name, stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}

			if sym.Kind == SymConst {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("reassign const %q value is forbidden at %d:%d-%d", name, stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}

			keyType, keyExpr := c.checkExpr(stmt.Key, exprConfig{})
			if !IsAssignableTo(rangekeyType, keyType) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid range key type, expected %q, got %q at %d:%d-%d", stringifyType(rangekeyType), stringifyType(keyType), stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}

			rstmt.Key = keyExpr
			if c.currentFunc != nil {
				for _, v := range c.currentFunc.Results {
					if v.Name != "" && v.Name == stmt.Key.Name.Value {
						returnInputVarsInitialized = c.checkReturnVarsInitialized(returnInputVarsInitialized, stmt.Key.Name.Value)
					}
				}
			}
		}

	case token.Define:
		if stmt.Key != nil && stmt.Value != nil {
			if IsInteger(UnwrapNamed(iteratorType)) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use both key/value with integer iterator type, use only key at %d:%d-%d", stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Value.End().Column)})
				return
			}

			if IsBlank(stmt.Key.Name.Value) && IsBlank(stmt.Value.Name.Value) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("range key and value cannot be both blank identifiers at %d:%d-%d", stmt.Key.Start().Line, stmt.Value.Start().Column, stmt.Value.End().Column)})
				return
			}

			keySym := &Symbol{
				Name: stmt.Key.Name.Value,
				Kind: SymVar,
				Type: rangekeyType,
			}
			if !c.declareNoShadow(c.scope, keySym, "variable") {
				return
			}

			valueSym := &Symbol{
				Name: stmt.Value.Name.Value,
				Kind: SymVar,
				Type: rangeValueType,
			}
			if !c.declareNoShadow(c.scope, valueSym, "variable") {
				return
			}

			keyExpr := &IdentExpr{Type: rangekeyType, Symbol: resolvedSymbol(keySym, resolvedSymbolConfig{}), Value: stmt.Key.Name.Value}
			valueExpr := &IdentExpr{Type: rangeValueType, Symbol: resolvedSymbol(valueSym, resolvedSymbolConfig{}), Value: stmt.Value.Name.Value}
			rstmt.Key = keyExpr
			rstmt.Value = valueExpr
		} else if stmt.Key != nil {
			if IsBlank(stmt.Key.Name.Value) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("blank identifier for this range key is forbidden at %d:%d-%d", stmt.Key.Start().Line, stmt.Key.Start().Column, stmt.Key.End().Column)})
				return
			}

			keySym := &Symbol{
				Name: stmt.Key.Name.Value,
				Kind: SymVar,
				Type: rangekeyType,
			}
			if !c.declareNoShadow(c.scope, keySym, "variable") {
				return
			}

			keyExpr := &IdentExpr{Type: rangekeyType, Symbol: resolvedSymbol(keySym, resolvedSymbolConfig{}), Value: stmt.Key.Name.Value}
			rstmt.Key = keyExpr
		}

	default:
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("forbidden range token %q at %d:%d-%d", stmt.Op.Value, stmt.Start().Line, stmt.Start().Column, stmt.End().Column)})
		return
	}

	if stmt.Body != nil {
		// Range block must always be a flowFallsThrough as it might not be executed
		bStmt := c.checkBlockStmt(stmt.Body, returnInputVarsInitialized)
		rstmt.Body = BlockStmt{Stmts: bStmt.blockStmt}
		st.blockStmt = append(st.blockStmt, rstmt)
	}
	return
}

// rangeVars returns underlying type var
func rangeVars(t Type) (Type, Type, bool) {
	un := UnwrapNamed(t)
	switch x := un.(type) {
	case *ArrayType:
		return TInt, x.Elem, true
	case *SliceType:
		return TInt, x.Elem, true
	case *MapType:
		return x.Key, x.Value, true
	case *HashMapType:
		return x.Key, x.Value, true
	case *BuiltinType:
		switch x {
		case TInt, TInt8, TInt16, TInt32, TInt64, TUInt, TUInt8, TUInt16, TUInt32, TUInt64:
			return t, t, true
		default:
			return nil, nil, false
		}
	default:
		return nil, nil, false
	}
}

// checkSwitchStmt validates switch statement block
func (c *Checker) checkSwitchStmt(stmt *ast.SwitchStmt, returnInputVarsInitialized []string) (st stmtInfo) {
	st.returnFlowResult = flowFallsThrough
	st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	if stmt == nil {
		return
	}

	oldScope := c.scope
	defer func() {
		c.scope = oldScope
	}()

	c.scope = NewScope(c.scope)
	var sw SwitchStmt

	if stmt.Init != nil {
		// switch examples:
		// switch z:=w();z {
		// switch z=w();z {
		// the init is the first z
		cStmt := c.checkStmt(stmt.Init, returnInputVarsInitialized)

		if val, ok := stmt.Init.(*ast.AssignStmt); ok && val.Operator.Kind == token.Assign {
			left := val.Left[0]
			name, found := exprName(left)
			if !found {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign values to %q at %d:%d-%d", name, left.Start().Line, left.Start().Column, left.End().Column)})
				return
			}

			sym := c.scope.Lookup(name)
			if sym != nil && sym.Kind == SymConst {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("reassign const %q value is forbidden at %d:%d-%d", name, stmt.Init.Start().Line, stmt.Init.Start().Column, stmt.Init.End().Column)})
				return
			}

			for _, v := range c.currentFunc.Results {
				if v.Name != "" && v.Name == name {
					returnInputVarsInitialized = c.checkReturnVarsInitialized(cStmt.returnedInputVarsInitialized, name)
				}
			}
		}

		if len(cStmt.blockStmt) > 0 {
			sw.Init = cStmt.blockStmt[0]
		}
	}

	var (
		dcount                  int
		hasFallThrough          bool
		caseIsEmpty             bool
		caseHasNoReturn         bool
		caseHasExitedNormally   bool
		defaultReturnFlowResult returnFlow
	)

	intersection := slices.Clone(returnInputVarsInitialized)
	intersectionFilter := func(sStmt stmtInfo) {
		if sStmt.returnFlowResult == flowFallsThrough && !sStmt.switchCaseHasFallThrough {
			if !caseHasExitedNormally {
				caseHasExitedNormally = true
				intersection = slices.Clone(sStmt.returnedInputVarsInitialized)
			} else {
				var tmp []string
				for _, vi := range intersection {
					for _, rvi := range sStmt.returnedInputVarsInitialized {
						if vi == rvi {
							tmp = append(tmp, rvi)
						}
					}
				}
				intersection = slices.Clone(tmp)
			}
		}
	}

	if stmt.Tag != nil {
		// switch examples:
		// switch a {
		// switch z:=w();z {
		// switch z=w();z {
		// the tag is "a" or the last z
		tagType, tagExpr := c.checkExprInCurrentMode(stmt.Tag, exprConfig{})
		if IsInvalid(tagType) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("tag expression is invalid at %d:%d-%d", stmt.Tag.Start().Line, stmt.Tag.Start().Column, stmt.Tag.End().Column)})
			return
		}

		underlying := UnwrapNamed(tagType)
		switch underlying.(type) {
		case *SumType:
			return c.checkSwitchStmtSumType(tagType, stmt, returnInputVarsInitialized)
		case *EnumType:
			return c.checkSwitchStmtEnumType(tagType, stmt, returnInputVarsInitialized)
		}

		if !IsComparable(tagType) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("tag type is not comparable got %q at %d:%d-%d", stringifyType(tagType), stmt.Tag.Start().Line, stmt.Tag.Start().Column, stmt.Tag.End().Column)})
			return
		}

		sw.Tag = tagExpr
		if len(stmt.Cases) == 0 {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("switch statement has 0 cases at %d:%d-%d", stmt.Start().Line, stmt.Start().Column, stmt.End().Column)})
			return
		}

		seen := make(map[constKey]bool, len(stmt.Cases))
		for i, cc := range stmt.Cases {
			if cc.Case.Kind == token.KWDefault {
				dcount++

				if dcount > 1 {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("multiple default clauses are forbidden, got %d at %d:%d", dcount, cc.Start().Line, cc.End().Line)})
					return
				}
			}

			swc := CaseClauseStmt{Case: cc.Case.Kind}
			for _, v := range cc.Values {
				vType, vExpr := c.checkExprInCurrentMode(v, exprConfig{})
				if !IsIdentical(tagType, vType) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("tag and case are not identical expected %q got %q at %d:%d-%d", stringifyType(tagType), stringifyType(vType), v.Start().Line, v.Start().Column, v.End().Column)})
					return
				}

				if ck, ok := c.constKey(v, vType); ok {
					if seen[ck] {
						c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("duplicate case expression %q at %d:%d-%d", ck.value, v.Start().Line, v.Start().Column, v.End().Column)})
						return
					}
					seen[ck] = true
				}

				swc.Values = append(swc.Values, vExpr)
			}

			if cc.Body != nil {
				sStmt := c.checkSwitchBody(cc.Body, i == len(stmt.Cases)-1, returnInputVarsInitialized)
				swc.Body = append(swc.Body, sStmt.blockStmt...)
				sw.Cases = append(sw.Cases, swc)

				if sStmt.switchCaseHasFallThrough {
					hasFallThrough = true
					continue
				}

				intersectionFilter(sStmt)

				if dcount == 1 {
					defaultReturnFlowResult = sStmt.returnFlowResult

					if hasFallThrough {
						hasFallThrough = false
						if !caseHasNoReturn && sStmt.returnFlowResult == flowReturns {
							continue
						}
					}

					if sStmt.returnFlowResult == flowReturns {
						continue
					}

					caseHasNoReturn = true
					if len(sStmt.returnedInputVarsInitialized) == 0 {
						caseIsEmpty = true
					}
					continue
				}

				if hasFallThrough {
					hasFallThrough = false
					if !caseHasNoReturn && sStmt.returnFlowResult == flowReturns {
						continue
					}
				}

				if !caseHasNoReturn && sStmt.returnFlowResult == flowReturns {
					continue
				}

				caseHasNoReturn = true
				if len(sStmt.returnedInputVarsInitialized) == 0 {
					caseIsEmpty = true
				}
			} else {
				caseIsEmpty = true
				caseHasExitedNormally = true
				intersection = slices.Clone(returnInputVarsInitialized)
				sw.Cases = append(sw.Cases, swc)
			}
		}
	} else {
		// example switch
		/*
			switch {
			case a == 1:
				x := int(1)
			}
		*/
		if len(stmt.Cases) == 0 {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("switch statement has 0 cases at %d:%d", stmt.Start().Line, stmt.End().Line)})
			return
		}

		for i, cc := range stmt.Cases {
			if cc.Case.Kind == token.KWDefault {
				dcount++

				if dcount > 1 {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("multiple default clauses are forbidden, got %d at %d:%d", dcount, cc.Start().Line, cc.End().Line)})
					return
				}
			}

			swc := CaseClauseStmt{Case: cc.Case.Kind}
			for _, v := range cc.Values {
				vType, vExpr := c.checkExprInCurrentMode(v, exprConfig{})
				// TODO: Tagless switch duplicates is a job for the linter
				// as it's difficult for the checker to properly handle every cases
				// without any burden

				if !IsBool(vType) {
					c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("switch case expected boolean got %q at %d:%d-%d", stringifyType(vType), v.Start().Line, v.Start().Column, v.End().Column)})
					return
				}

				swc.Values = append(swc.Values, vExpr)
			}

			if cc.Body != nil {
				sStmt := c.checkSwitchBody(cc.Body, i == len(stmt.Cases)-1, returnInputVarsInitialized)
				swc.Body = append(swc.Body, sStmt.blockStmt...)
				sw.Cases = append(sw.Cases, swc)

				if sStmt.switchCaseHasFallThrough {
					hasFallThrough = true
					continue
				}

				intersectionFilter(sStmt)

				if dcount == 1 {
					defaultReturnFlowResult = sStmt.returnFlowResult

					if hasFallThrough {
						hasFallThrough = false
						if !caseHasNoReturn && sStmt.returnFlowResult == flowReturns {
							continue
						}
					}

					if sStmt.returnFlowResult == flowReturns {
						continue
					}

					caseHasNoReturn = true
					if len(sStmt.returnedInputVarsInitialized) == 0 {
						caseIsEmpty = true
					}
					continue
				}

				if hasFallThrough {
					hasFallThrough = false
					if !caseHasNoReturn && sStmt.returnFlowResult == flowReturns {
						continue
					}
				}

				if !caseHasNoReturn && sStmt.returnFlowResult == flowReturns {
					continue
				}

				caseHasNoReturn = true
				if len(sStmt.returnedInputVarsInitialized) == 0 {
					caseIsEmpty = true
				}
			} else {
				caseIsEmpty = true
				caseHasExitedNormally = true
				intersection = slices.Clone(returnInputVarsInitialized)
				sw.Cases = append(sw.Cases, swc)
			}
		}
	}

	st.blockStmt = append(st.blockStmt, &sw)
	st.returnedInputVarsInitialized = slices.Clone(intersection)
	if dcount == 0 {
		st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	}

	if caseHasNoReturn || caseIsEmpty {
		st.returnFlowResult = flowFallsThrough
		return
	}

	if defaultReturnFlowResult == flowReturns {
		st.returnFlowResult = flowReturns
		return
	}

	st.returnFlowResult = flowFallsThrough
	return
}

// constKey returns true if expression is a literal one.
// It will be used by basic switch case to find duplicates
func (c *Checker) constKey(expr ast.Expr, typ Type) (constKey, bool) {
	switch e := expr.(type) {
	case *ast.IntLitExpr:
		return constKey{
			typeID: typ.String(),
			kind:   constInt,
			value:  e.Name.Value,
		}, true

	case *ast.FloatLitExpr:
		return constKey{
			typeID: typ.String(),
			kind:   constFloat,
			value:  e.Name.Value,
		}, true

	case *ast.BoolLitExpr:
		return constKey{
			typeID: typ.String(),
			kind:   constBool,
			value:  e.Name.Value,
		}, true

	case *ast.StringLitExpr:
		return constKey{
			typeID: typ.String(),
			kind:   constString,
			value:  e.Name.Value,
		}, true
	}
	return constKey{}, false
}

// checkSwitchBody loops over switch base body for validation
func (c *Checker) checkSwitchBody(body []ast.Stmt, isLastCaseClause bool, returnInputVarsInitialized []string) (st stmtInfo) {
	oldScope := c.scope
	oldInSwitchCase := c.inSwitchCase
	defer func() {
		c.scope = oldScope
		c.inSwitchCase = oldInSwitchCase
	}()
	c.inSwitchCase = true

	bodyScope := NewScope(c.scope)
	c.scope = bodyScope

	var (
		cStmt            stmtInfo
		stmts            []Stmt
		returnFlowResult returnFlow
	)

	cStmt.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	for i, b := range body {
		if returnFlowResult == flowReturns {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unreachable code at %d:%d", b.Start().Line, b.End().Line)})
			return
		}

		if ft, ok := b.(*ast.FallThroughStmt); ok {
			if i != len(body)-1 {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("fallthrough must be the last statement of the switch case body at %d:%d", b.Start().Line, b.End().Line)})
				return
			}

			if isLastCaseClause {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("fallthrough is forbidden inside last switch case at %d:%d", b.Start().Line, b.End().Line)})
				return
			}
			cStmt.switchCaseHasFallThrough = true
			f := FallThroughStmt(ft.FallThrough.Kind)
			stmts = append(stmts, &f)
			continue
		}

		cStmt = c.checkStmt(b, cStmt.returnedInputVarsInitialized)
		returnFlowResult = cStmt.returnFlowResult
		stmts = append(stmts, cStmt.blockStmt...)
	}

	cStmt.blockStmt = stmts
	return cStmt
}

// checkFallThroughStmt produces an error when not into switch case
func (c *Checker) checkFallThroughStmt(stmt *ast.FallThroughStmt) {
	if !c.inSwitchCase {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("fallthrough is forbidden outside of switch case at %d:%d", stmt.Start().Line, stmt.End().Line)})
	}
}

// checkBreakStmt produces an error when not into for loop statement
func (c *Checker) checkBreakStmt(stmt *ast.BreakStmt, returnInputVarsInitialized []string) []string {
	// In C or Go, break in switch case breaks the switch only (even in a for loop)
	// As the switch case already breaks, there is NO NEED for a break statement
	if c.inSwitchCase {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("break is forbidden inside switch statement at %d:%d", stmt.Start().Line, stmt.End().Line)})
		return nil
	}

	if c.loopDepth == 0 {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("break is forbidden outside of a loop at %d:%d", stmt.Start().Line, stmt.End().Line)})
		return nil
	}

	if !c.breakFound {
		c.breakFound = true
		c.breakInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
		return returnInputVarsInitialized
	}

	var intersection []string
	for _, v := range returnInputVarsInitialized {
		if slices.Contains(c.breakInputVarsInitialized, v) {
			intersection = append(intersection, v)
		}
	}

	c.breakInputVarsInitialized = slices.Clone(intersection)
	return returnInputVarsInitialized
}

// checkContinueStmt produces an error when not into for loop statement
func (c *Checker) checkContinueStmt(stmt *ast.ContinueStmt) bool {
	if c.loopDepth == 0 {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("continue is forbidden outside of a loop at %d:%d", stmt.Start().Line, stmt.End().Line)})
	}
	return true
}

// checkSwitchStmtSumType validates switch statement block
func (c *Checker) checkSwitchStmtSumType(tagType Type, stmt *ast.SwitchStmt, returnInputVarsInitialized []string) (st stmtInfo) {
	underlying := UnwrapNamed(tagType)
	sm := underlying.(*SumType)

	var (
		cStmt                 stmtInfo
		caseHasExitedNormally bool
		caseHasNoReturn       bool
		caseIsEmpty           bool
	)

	seen := make(map[string]bool, len(stmt.Cases))

	intersection := slices.Clone(returnInputVarsInitialized)
	intersectionFilter := func(sStmt stmtInfo) {
		if sStmt.returnFlowResult == flowFallsThrough {
			if !caseHasExitedNormally {
				caseHasExitedNormally = true
				intersection = slices.Clone(sStmt.returnedInputVarsInitialized)
			} else {
				var tmp []string
				for _, vi := range intersection {
					for _, rvi := range sStmt.returnedInputVarsInitialized {
						if vi == rvi {
							tmp = append(tmp, rvi)
						}
					}
				}
				intersection = slices.Clone(tmp)
			}
		}
	}

	for _, cc := range stmt.Cases {
		if cc.Case.Kind == token.KWDefault {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("default is forbidden inside sum type switch at %d:%d", cc.Start().Line, cc.End().Line)})
			return
		}

		if len(cc.Values) != 1 {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("sum case must have exactly one variant at %d:%d", cc.Start().Line, stmt.End().Line)})
			return
		}

		call, ok := cc.Values[0].(*ast.CallExpr)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("sum case must be a variant, got %#v at %d:%d", call, cc.Start().Line, cc.End().Line)})
			return
		}

		callee, ok := call.Callee.(*ast.IdentExpr)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("sum variant case must use a variant identifier, got %#v at %d:%d", callee, cc.Start().Line, cc.End().Line)})
			return
		}

		variantName, ok := fetchSumVariant(callee.Name.Value, sm)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unknown variant name %q at %d:%d-%d", callee.Name.Value, cc.Start().Line, cc.Start().Column, cc.End().Column)})
			return
		}

		if seen[variantName.Name] {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("duplicate variant name %q at %d:%d-%d", variantName.Name, cc.Start().Line, cc.Start().Column, cc.End().Column)})
			return
		}
		seen[variantName.Name] = true

		if len(variantName.Field) != len(call.Args) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variant arguments length invalid, expected %d got %d at %d:%d", len(variantName.Field), len(call.Args), cc.Start().Line, cc.End().Line)})
			return
		}

		var bindings []*Symbol
		seenBindings := make(map[string]bool)
		for k, v := range call.Args {
			ident, ok := v.(*ast.IdentExpr)
			if !ok {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variant expected identifier got %#v at %d:%d", v, v.Start().Line, v.End().Line)})
				return
			}

			// TODO: if we need _ we will have to update the parser
			// if ident.Name.Value == "_" {
			// 	continue
			// }

			if seenBindings[ident.Name.Value] {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variable %q already declared at %d:%d-%d", ident.Name.Value, v.Start().Line, v.Start().Column, v.End().Column)})
				return
			}
			seenBindings[ident.Name.Value] = true

			if c.scope.Lookup(ident.Name.Value) != nil {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variable %q already declared at %d:%d-%d", ident.Name.Value, v.Start().Line, v.Start().Column, v.End().Column)})
				return
			}

			bindings = append(bindings, &Symbol{
				Name: ident.Name.Value,
				Kind: SymVar,
				Type: variantName.Field[k].Type,
			})
		}

		if cc.Body != nil {
			cStmt = c.checkSwitchSumBody(cc.Body, bindings, returnInputVarsInitialized)

			intersectionFilter(cStmt)
			if cStmt.returnFlowResult == flowReturns {
				continue
			}

			caseHasNoReturn = true
			if len(cStmt.returnedInputVarsInitialized) == 0 {
				caseIsEmpty = true
			}
		} else {
			caseIsEmpty = true
			caseHasExitedNormally = true
			intersection = slices.Clone(returnInputVarsInitialized)
		}
	}

	for _, v := range sm.Variants {
		if !seen[v.Name] {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("missing variant case %q", v.Name)})
			return
		}
	}

	st.returnedInputVarsInitialized = slices.Clone(intersection)
	if caseHasNoReturn || caseIsEmpty {
		st.returnFlowResult = flowFallsThrough
		return
	}

	st.returnFlowResult = flowReturns
	st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	return
}

// fetchSumVariant fetches variant from sum type when found
func fetchSumVariant(name string, sm *SumType) (SumVariant, bool) {
	for _, v := range sm.Variants {
		if v.Name == name {
			return v, true
		}
	}

	return SumVariant{}, false
}

// checkSwitchSumBody loops over sum type switch base body for validation
// and creates related statements
func (c *Checker) checkSwitchSumBody(body []ast.Stmt, bindings []*Symbol, returnInputVarsInitialized []string) (st stmtInfo) {
	oldScope := c.scope
	oldInSwitchCase := c.inSwitchCase
	defer func() {
		c.scope = oldScope
		c.inSwitchCase = oldInSwitchCase
	}()
	c.inSwitchCase = true

	c.scope = NewScope(c.scope)

	for _, b := range bindings {
		if !c.declareNoShadow(c.scope, b, "variable") {
			return
		}
	}

	var (
		cStmt            stmtInfo
		returnFlowResult returnFlow
	)

	cStmt.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	for _, b := range body {
		if returnFlowResult == flowReturns {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unreachable code at %d:%d", b.Start().Line, b.End().Line)})
			return
		}

		if _, ok := b.(*ast.FallThroughStmt); ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("fallthrough is forbidden in sum switch type at %d:%d", b.Start().Line, b.End().Line)})
			return
		}

		cStmt = c.checkStmt(b, cStmt.returnedInputVarsInitialized)
		returnFlowResult = cStmt.returnFlowResult
	}

	return cStmt
}

// checkSwitchStmtEnumType validates switch statement block
func (c *Checker) checkSwitchStmtEnumType(tagType Type, stmt *ast.SwitchStmt, returnInputVarsInitialized []string) (st stmtInfo) {
	underlying := UnwrapNamed(tagType)
	en := underlying.(*EnumType)

	var (
		cStmt                 stmtInfo
		caseHasExitedNormally bool
		caseHasNoReturn       bool
		caseIsEmpty           bool
	)
	seen := make(map[string]bool, len(stmt.Cases))

	intersection := slices.Clone(returnInputVarsInitialized)
	intersectionFilter := func(sStmt stmtInfo) {
		if sStmt.returnFlowResult == flowFallsThrough {
			if !caseHasExitedNormally {
				caseHasExitedNormally = true
				intersection = slices.Clone(sStmt.returnedInputVarsInitialized)
			} else {
				var tmp []string
				for _, vi := range intersection {
					for _, rvi := range sStmt.returnedInputVarsInitialized {
						if vi == rvi {
							tmp = append(tmp, rvi)
						}
					}
				}
				intersection = slices.Clone(tmp)
			}
		}
	}

	for _, cc := range stmt.Cases {
		if cc.Case.Kind == token.KWDefault {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("default is forbidden inside enum type switch at %d:%d", cc.Start().Line, cc.End().Line)})
			return
		}

		if len(cc.Values) != 1 {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("enum case must have exactly one variant at %d:%d", cc.Start().Line, cc.End().Line)})
			return
		}

		ident, ok := cc.Values[0].(*ast.IdentExpr)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("enum case must be a variant, got %#v at %d:%d", ident, cc.Start().Line, cc.End().Line)})
			return
		}

		variantName, ok := fetchEnumVariant(ident.Name.Value, en)
		if !ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unknown variant name %q at %d:%d-%d", ident.Name.Value, cc.Start().Line, cc.Start().Column, cc.End().Column)})
			return
		}

		if seen[variantName] {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("duplicate variant name %q at %d:%d-%d", variantName, cc.Start().Line, cc.Start().Column, cc.End().Column)})
			return
		}
		seen[variantName] = true

		if cc.Body != nil {
			cStmt = c.checkSwitchEnumBody(cc.Body, returnInputVarsInitialized)

			intersectionFilter(cStmt)
			if cStmt.returnFlowResult == flowReturns {
				continue
			}

			caseHasNoReturn = true
			if len(cStmt.returnedInputVarsInitialized) == 0 {
				caseIsEmpty = true
			}
		} else {
			caseIsEmpty = true
			caseHasExitedNormally = true
			intersection = slices.Clone(returnInputVarsInitialized)
		}
	}

	for _, v := range en.Variants {
		if !seen[v] {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("missing variant case %q", v)})
			return
		}
	}

	st.returnedInputVarsInitialized = slices.Clone(intersection)
	if caseHasNoReturn || caseIsEmpty {
		st.returnFlowResult = flowFallsThrough
		return
	}

	st.returnFlowResult = flowReturns
	st.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	return
}

// fetchEnumVariant fetches variant from enum type when found
func fetchEnumVariant(name string, en *EnumType) (string, bool) {
	for _, v := range en.Variants {
		if v == name {
			return v, true
		}
	}

	return "", false
}

// checkSwitchEnumBody loops over enum type switch base body for validation
// and creates related statements
func (c *Checker) checkSwitchEnumBody(body []ast.Stmt, returnInputVarsInitialized []string) (st stmtInfo) {
	oldScope := c.scope
	oldInSwitchCase := c.inSwitchCase
	defer func() {
		c.scope = oldScope
		c.inSwitchCase = oldInSwitchCase
	}()
	c.inSwitchCase = true

	c.scope = NewScope(c.scope)

	var (
		cStmt            stmtInfo
		returnFlowResult returnFlow
	)

	cStmt.returnedInputVarsInitialized = slices.Clone(returnInputVarsInitialized)
	for _, b := range body {
		if returnFlowResult == flowReturns {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unreachable code at %d:%d", b.Start().Line, b.End().Line)})
			return
		}

		if _, ok := b.(*ast.FallThroughStmt); ok {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("fallthrough is forbidden in enum switch type at %d:%d", b.Start().Line, b.End().Line)})
			return
		}
		cStmt = c.checkStmt(b, cStmt.returnedInputVarsInitialized)
		returnFlowResult = cStmt.returnFlowResult
	}

	return cStmt
}

// declareComptimeDecls declares all "comptime" declarations
func (c *Checker) declareComptimeDecls() {
	for _, decl := range c.comptimeDecls {
		switch t := decl.(type) {
		case *ast.ConstDecl:
			// *ast.ConstDecl IS EMPTY ON PURPOSE because WE MUST to validate target and value type
			// before declaring symbol
		case *ast.FuncDecl:
			c.declareComptimeFuncSymbol(t)
		default:
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime at %d:%d", decl.Start().Line, decl.End().Line)})
		}
	}
}

// declareComptimeFuncSymbol declares "comptime" func declarations.
// An error is emitted if any
func (c *Checker) declareComptimeFuncSymbol(decl *ast.FuncDecl) {
	if decl.Receiver != nil {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("comptime methods are forbidden at %d:%d", decl.Start().Line, decl.End().Line)})
		return
	}

	if !c.declareNoShadow(c.pkgScope, &Symbol{
		Name:       decl.Name.Value,
		Kind:       SymFunc,
		Decl:       decl,
		IsComptime: true,
	}, "symbol") {
		return
	}
	c.funcDecls = append(c.funcDecls, decl)
}

// checkComptimeValues validates all "comptime" declarations.
// An error is emitted if any
func (c *Checker) checkComptimeValues() {
	for _, decl := range c.comptimeDecls {
		switch t := decl.(type) {
		case *ast.ConstDecl:
			c.checkComptimeConstDecl(t)
		case *ast.FuncDecl:
			c.checkComptimeFuncDecl(t)
		}
	}
}

// checkComptimeConstDecl validates "comptime" const declarations.
// An error is emitted if any
func (c *Checker) checkComptimeConstDecl(decl *ast.ConstDecl) {
	targetType := c.resolveType(decl.Type)
	if !c.isValidComptimeType(targetType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type at %d:%d", decl.Type.Start().Line, decl.Type.End().Line)})
		return
	}

	valueType := c.checkComptimeExpr(decl.Init, exprConfig{})
	if !IsAssignableTo(targetType, valueType) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot assign value of type %q to const of type %q at %d:%d-%d", stringifyType(valueType), stringifyType(targetType), decl.Init.Start().Line, decl.Init.Start().Column, decl.Init.End().Column)})
		return
	}

	name := typeDeclName(decl)
	if !c.declareNoShadow(c.pkgScope, &Symbol{
		Name:       name,
		Kind:       SymConst,
		Type:       targetType,
		Decl:       decl,
		IsComptime: true,
	}, "symbol") {
		return
	}

	c.comptimeInfos = append(c.comptimeInfos, ComptimeInfo{
		Name: name,
		Kind: SymConst,
		Decl: decl,
	})
	c.constDecls = append(c.constDecls, decl)
}

// isValidComptimeType validates comptime type
func (c *Checker) isValidComptimeType(t Type) bool {
	if t == nil || IsInvalid(t) {
		return false
	}

	u := UnwrapNamed(t)
	switch u.(type) {
	case *MapType, *HashMapType, *SliceType, *StructType, *SumType, *EnumType, *InterfaceType:
		return false
	}
	return true
}

// checkComptimeExpr validates allowed comptime expression
func (c *Checker) checkComptimeExpr(expr ast.Expr, config exprConfig) Type {
	switch t := expr.(type) {
	case *ast.IntLitExpr, *ast.FloatLitExpr, *ast.BoolLitExpr, *ast.StringLitExpr:
		ce, _ := c.checkExpr(t, exprConfig{})
		return ce

	case *ast.ParenExpr:
		return c.checkComptimeExpr(t.Inner, config)

	case *ast.UnaryExpr:
		if IsInvalid(c.checkComptimeExpr(t.Right, exprConfig{})) {
			return TInvalid
		}
		ce, _ := c.checkExpr(expr, exprConfig{})
		return ce

	case *ast.BinaryExpr:
		left := c.checkComptimeExpr(t.Left, exprConfig{})
		right := c.checkComptimeExpr(t.Right, exprConfig{})
		if IsInvalid(left) || IsInvalid(right) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime binary expression at %d:%d", t.Start().Line, t.End().Line)})
			return TInvalid
		}
		ce, _ := c.checkExpr(expr, exprConfig{})
		return ce

	case *ast.CallExpr:
		return c.checkComptimeCallExpr(t, exprConfig{})

	case *ast.IdentExpr:
		var sym *Symbol
		if c.useScope && c.scope != nil {
			sym = c.scope.Lookup(t.Name.Value)
		} else {
			sym = c.pkgScope.Lookup(t.Name.Value)
		}
		if sym == nil || sym.Type == nil {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime symbol at %d:%d", t.Start().Line, t.End().Line)})
			return TInvalid
		}

		if sym.Kind == SymType && !config.allowTypeIdentifier {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot use %q type as value, expected expression at %d:%d", t.Name.Value, t.Start().Line, t.Start().Column)})
			return TInvalid
		}

		// this must stay as is. vars are only allowed in functions
		if sym.Kind == SymVar && !c.inComptimeFunc {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("variables are forbidden with comptime outside of function at %d:%d", t.Start().Line, t.End().Line)})
			return TInvalid
		}

		return sym.Type

	case *ast.IndexExpr, *ast.SliceExpr, *ast.SliceLitExpr:
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("forbidden comptime expression at %d:%d", t.Start().Line, t.End().Line)})
		return TInvalid

	default:
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unsupported comptime expression at %d:%d", t.Start().Line, t.End().Line)})
		return TInvalid
	}
}

// checkComptimeCallExpr validates allowed comptime call expression
func (c *Checker) checkComptimeCallExpr(expr *ast.CallExpr, config exprConfig) Type {
	calleeTypeCheck := c.checkComptimeExpr(expr.Callee, exprConfig{allowTypeIdentifier: true})
	if IsInvalid(calleeTypeCheck) {
		return TInvalid
	}

	calleeType := c.checkComptimeExpr(expr.Callee, exprConfig{allowTypeIdentifier: true})
	if named, ok := calleeType.(*NamedType); ok {
		if len(expr.Args) != 1 {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("too many arguments in %#v, expected 1 got %d", named.Name, len(expr.Args))})
			return TInvalid
		}

		arg := c.checkComptimeExpr(expr.Args[0], exprConfig{})
		if IsInvalid(arg) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type at %d:%d", expr.Args[0].Start().Line, expr.Args[0].End().Line)})
			return TInvalid
		}

		if IsConvertibleTo(arg, named) {
			return named
		}
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot convert %q to %q at %d:%d-%d", stringifyType(arg), named.Name, expr.Callee.Start().Line, expr.Callee.Start().Column, expr.Callee.End().Column)})
		return TInvalid
	}

	if builtin, ok := calleeType.(*BuiltinType); ok {
		if len(expr.Args) != 1 {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("too many arguments in %#v, expected 1 got %d at %d:%d-%d", expr, len(expr.Args), expr.Callee.Start().Line, expr.Callee.Start().Column, expr.Callee.End().Column)})
			return TInvalid
		}

		arg := c.checkComptimeExpr(expr.Args[0], exprConfig{})
		if IsInvalid(arg) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type at %d:%d-%d", expr.Args[0].Start().Line, expr.Args[0].Start().Column, expr.Args[0].End().Column)})
			return TInvalid
		}

		if IsConvertibleTo(arg, builtin) {
			return calleeType
		}
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("cannot convert %q to %q at %d:%d-%d", stringifyType(arg), stringifyType(builtin), expr.Args[0].Start().Line, expr.Args[0].Start().Column, expr.Args[0].End().Column)})
		return TInvalid
	}

	if fn, ok := calleeType.(*FuncMethod); ok {
		sym := c.pkgScope.Lookup(fn.Name)
		if sym == nil || sym.Kind != SymFunc || !sym.IsComptime {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime function at %d:%d-%d", expr.Callee.Start().Line, expr.Callee.Start().Column, expr.Callee.End().Column)})
			return TInvalid
		}

		if len(expr.Args) != len(fn.FuncType.Params) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime func length argument, expected %d got %d at %d:%d-%d", len(expr.Args), len(fn.FuncType.Params), expr.LParen.Line, expr.LParen.Column, expr.RParen.Column)})
			return TInvalid
		}

		for i, p := range fn.FuncType.Params {
			argType := c.checkComptimeExpr(expr.Args[i], exprConfig{})
			if !c.isValidComptimeType(p.Type) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type at %d:%d-%d", expr.Args[i].Start().Line, expr.Args[i].Start().Column, expr.Args[i].End().Column)})
				return TInvalid
			}

			if !IsAssignableTo(p.Type, argType) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type at %d:%d-%d", expr.Args[i].Start().Line, expr.Args[i].Start().Column, expr.Args[i].End().Column)})
				return TInvalid
			}
		}

		if len(fn.FuncType.Results) != 1 {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("comptime func %q must return exactly one value", fn.Name)})
			return TInvalid
		}

		for _, p := range fn.FuncType.Results {
			if !c.isValidComptimeType(p.Type) {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type at %d:%d", expr.Start().Line, expr.End().Line)})
				return TInvalid
			}
		}

		return fn.FuncType.Results[0].Type
	}

	c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime expression at %d:%d-%d", expr.Start().Line, expr.Start().Column, expr.End().Column)})
	return TInvalid
}

// checkComptimeFuncDecl validates "comptime" func declarations.
// An error is emitted if any
func (c *Checker) checkComptimeFuncDecl(decl *ast.FuncDecl) {
	// we enforce the validation of the declaration here because we can falsly
	// append comptimeInfos with wrong declarations when it's not called.
	// So we extra valides all funcs

	sym := c.pkgScope.Lookup(decl.Name.Value)
	if sym == nil || sym.Type == nil {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime %q func at %d:%d-%d", decl.Name.Value, decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return
	}

	if sym.Kind != SymFunc || !sym.IsComptime {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime declaration at %d:%d-%d", decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return
	}

	fn, ok := sym.Type.(*FuncMethod)
	if !ok {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime %q symbol at %d:%d-%d", decl.Name.Value, decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return
	}

	for _, p := range fn.FuncType.Params {
		if !c.isValidComptimeType(p.Type) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type %q at %d:%d-%d", stringifyType(p.Type), decl.Start().Line, decl.Start().Column, decl.End().Column)})
			return
		}
	}

	if len(fn.FuncType.Results) != 1 {
		c.errors = append(c.errors, Diagnostic{
			Err: fmt.Errorf("comptime func %q must return exactly one value at %d:%d-%d", decl.Name.Value, decl.Start().Line, decl.Start().Column, decl.End().Column)})
		return
	}

	for _, p := range fn.FuncType.Results {
		if !c.isValidComptimeType(p.Type) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type %q at %d:%d-%d", stringifyType(p.Type), decl.Start().Line, decl.Start().Column, decl.End().Column)})
			return
		}
	}

	c.comptimeInfos = append(c.comptimeInfos, ComptimeInfo{
		Name: decl.Name.Value,
		Kind: SymFunc,
		Decl: decl,
	})
}

// checkExprInCurrentMode checks if we are in comptime func or not and returns expression Type.
// When in comptime func we validate authorized expressions.
// config.isWriteIndexingAssigment parameter must be only set to true for statements map/hashmaps like m["a"]="b".
// Therefore, config.isWriteIndexingAssigment is only for index expression.
func (c *Checker) checkExprInCurrentMode(expr ast.Expr, config exprConfig) (Type, Expr) {
	if c.inComptimeFunc {
		t := c.checkComptimeExpr(expr, config)
		if !c.isValidComptimeType(t) {
			c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type %q at %d:%d-%d", stringifyType(t), expr.Start().Line, expr.Start().Column, expr.End().Column)})
			return TInvalid, nil
		}
		return t, nil
	}

	cType, cExpr := c.checkExpr(expr, config)
	fm, isMethod := cType.(*FuncMethod)

	if _, ok := expr.(*ast.SelectorExpr); ok && isMethod {
		// bound method is forbidden for now and will be a subject for another time.
		/*
			type Reader interface {
			    read() string
			}
			func f(r Reader) {
			    fn := r.read
			}
		*/
		// it's forbidden for now because it's an assigment
		// instead of a call expression like fn := r.read().
		// The same principal for struct and interface.
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("bound method values is forbidden at %d:%d-%d", expr.Start().Line, expr.Start().Column, expr.End().Column)})
		return TInvalid, nil
	}

	// required for multiple returned values
	if _, ok := expr.(*ast.CallExpr); ok && isMethod && len(fm.FuncType.Results) > 1 {
		for _, r := range fm.FuncType.Results {
			if c.checkTypeInCurrentMode(r.Type) == TInvalid {
				return TInvalid, nil
			}
		}
	}
	return cType, cExpr
}

// checkTypeInCurrentMode checks if we are in comptime func or not and returns expression Type.
// When in comptime func we validate authorized expressions
func (c *Checker) checkTypeInCurrentMode(t Type) Type {
	if c.inComptimeFunc && !c.isValidComptimeType(t) {
		c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("invalid comptime type %q", stringifyType(t))})
		return TInvalid
	}
	return t
}

// checkReturnVarsInitialized verifies if new vars are already present in current list of vars.
// When not, it will append it to the current list
func (c *Checker) checkReturnVarsInitialized(a []string, s string) []string {
	if s != "" && !slices.Contains(a, s) {
		a = append(a, s)
	}
	return a
}

// resolvedSymbol resolves type checked Symbol for
// the High-Level Intermediate Representation
func resolvedSymbol(s *Symbol, config resolvedSymbolConfig) ResolvedSymbol {
	if s == nil {
		return ResolvedSymbol{}
	}

	return ResolvedSymbol{
		Name:                    s.Name,
		Kind:                    s.Kind,
		BuiltinFunc:             s.BuiltinFunc,
		Type:                    s.Type,
		IsBlank:                 isBlankOrEmpty(s.Name),
		IsFunc:                  config.isFunc,
		IsMethod:                config.isMethod,
		IsMultiValue:            config.isMultiValue,
		IsStructFieldAssignment: config.isStructFieldAssignment,
	}
}

// isBlankOrEmpty return true when provided parameter is "" or "_"
func isBlankOrEmpty(s string) bool {
	if s == "" || s == "_" {
		return true
	}
	return false
}

// IsBlank return true when provided parameter is "_"
func IsBlank(s string) bool {
	return s == "_"
}

// stringifyType makes sure we return a valid string
// to prevent panic
func stringifyType(t Type) string {
	if t == nil {
		return `<nil>`
	}
	return t.String()
}

// isValidStructDefault validates default struct type
func isValidStructDefaultType(t Type) bool {
	if t == nil || IsInvalid(t) {
		return false
	}

	u := UnwrapNamed(t)
	switch u.(type) {
	case *FuncMethod, *MapType, *HashMapType:
		return false
	}
	return true
}

// isValidStructDefaultExpr validates default struct default expression
func (c *Checker) isValidStructDefaultExpr(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.StringLitExpr, *ast.IntLitExpr, *ast.BoolLitExpr, *ast.FloatLitExpr:
		return true

	case *ast.ParenExpr:
		return c.isValidStructDefaultExpr(t.Inner)

	case *ast.BinaryExpr:
		return c.isValidStructDefaultExpr(t.Left) && c.isValidStructDefaultExpr(t.Right)

	case *ast.UnaryExpr:
		return c.isValidStructDefaultExpr(t.Right)

	case *ast.CallExpr:
		if !c.isValidStructDefaultExpr(t.Callee) {
			return false
		}
		for _, arg := range t.Args {
			if !c.isValidStructDefaultExpr(arg) {
				return false
			}
		}
		return true

	case *ast.IdentExpr:
		var sym *Symbol
		if c.useScope {
			sym = c.scope.Lookup(t.Name.Value)
		} else {
			sym = c.pkgScope.Lookup(t.Name.Value)
		}

		if sym != nil && sym.Type != nil {
			if sym.Kind == SymConst || sym.Kind == SymType {
				return true
			}
		}
		return false

	case *ast.SelectorExpr:
		return false
	}

	return false
}

// isStructHasDefaults checks if struct has fields with default values.
// It also checks if struct expression overwrite those fields.
func (c *Checker) isStructHasDefaults(decl ast.Decl, expr *ast.StructExpr, typ *StructType) (shd structHasDefaults) {
	if st, ok := decl.(*ast.StructDecl); ok {
		var (
			noDefaults    []*ast.FieldDecl
			hasError      bool
			hasDuplicates bool
		)

		for _, v := range st.Fields {
			if v.Default != nil {
				shd.defaults = append(shd.defaults, v)
			} else {
				noDefaults = append(noDefaults, v)
			}
		}

		exprSeen := make(map[string]bool, len(expr.Fields))
		for _, v := range expr.Fields {
			if exprSeen[v.Key.Value] {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("duplicate field %q in struct expression %q at %d:%d", v.Key.Value, expr.Name.Value, v.Key.Line, v.Key.Column)})
				hasDuplicates = true
			}

			exprSeen[v.Key.Value] = true
			if _, sok, _ := lookupStructField(typ, v.Key.Value); !sok {
				c.errors = append(c.errors, Diagnostic{Err: fmt.Errorf("unknown field %q in struct %q at %d:%d", v.Key.Value, expr.Name.Value, v.Key.Line, v.Key.Column)})
				hasError = true
			}
		}

		if hasError {
			shd.hasErrors = true
			return
		}

		if hasDuplicates {
			shd.hasErrors = true
			return
		}

		if len(noDefaults) > 0 {
			if len(expr.Fields) == 0 {
				for _, v := range noDefaults {
					shd.notSupplied = append(shd.notSupplied, ast.StructFieldExpr{Key: v.Name})
				}
			} else {
				for _, nd := range noDefaults {
					if !exprSeen[nd.Name.Value] {
						shd.notSupplied = append(shd.notSupplied, ast.StructFieldExpr{Key: nd.Name})
					}
				}
			}
		}
	}

	return
}
