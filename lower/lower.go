// lower package simplifies semantic symbols into n Lower Intermediate representation (LIR).
// In other terms, it defines how an AST becomes an IR.
package lower

import (
	"fmt"
	"slices"
	"strings"

	"github.com/orilang/gori/ir"
	"github.com/orilang/gori/semantic"
	"github.com/orilang/gori/token"
)

// NewLower initialize Lower-level Intermediate Representation requirements
func NewLower(output bool) *Lower {
	return &Lower{
		output: output,
	}
}

func (l *Lower) Lower(p semantic.Program) (ir.Program, Diagnostics) {
	for _, v := range p.Files {
		l.decls(v.Decls)
	}

	if len(l.errors) == 0 {
		pgm := ir.Program{}
		pgm.Types = append(pgm.Types, l.types...)
		pgm.Funcs = append(pgm.Funcs, l.funcs...)

		if l.output {
			fmt.Printf("%s\n", dump(pgm))
		}

		return pgm, l.errors
	}
	return ir.Program{}, l.errors
}

// HasErrors returns true when errors found
func (d Diagnostics) HasErrors() bool {
	return len(d) > 0
}

func (l *Lower) decls(decl []semantic.Decl) {
	for _, v := range decl {
		l.decl(v, true)
	}
}

func (l *Lower) decl(decl semantic.Decl, isGlobalType bool) {
	switch t := decl.(type) {
	case *semantic.FuncDecl:
		l.funcs = append(l.funcs, l.fn(t))

	case *semantic.VarDecl:
		init := l.lower(t.Init, inputConfig{})
		l.instructions = append(l.instructions, &ir.Var{
			Result: t.Symbol.Name,
			Type:   t.Symbol.Type.String(),
			Value:  singleValue(init.values),
		})

	case *semantic.ConstDecl:
		init := l.lower(t.Init, inputConfig{})
		l.instructions = append(l.instructions, &ir.Const{
			Result:      t.Symbol.Name,
			Type:        t.Symbol.Type.String(),
			Value:       singleValue(init.values),
			IsNamedDecl: true,
		})

	case *semantic.DefinedTypeDecl:
		l.types = append(l.types, &ir.DefinedTypeDecl{
			Name: t.Name,
			Type: t.RawType,
		})

	case *semantic.StructDecl:
		sd := &ir.StructDecl{Name: t.Name}
		for _, f := range t.Fields {
			sd.Fields = append(sd.Fields, ir.FieldDecl{
				Name:    f.Name,
				Type:    f.RawType,
				Default: f.DefaultRawType,
			})
		}

		if isGlobalType {
			l.types = append(l.types, sd)
		} else {
			l.instructions = append(l.instructions, sd)
		}

	case *semantic.InterfaceDecl:
		it := &ir.InterfaceDecl{Name: t.Name}
		for _, m := range t.Methods {
			var pr, rs []ir.Param
			for _, p := range m.Params {
				pr = append(pr, ir.Param{Name: p.Name, Type: p.RawType})
			}
			for _, p := range m.Results {
				rs = append(rs, ir.Param{Name: p.Name, Type: p.RawType})
			}
			it.Methods = append(it.Methods, ir.InterfaceMethod{
				Name:    m.Name,
				Params:  pr,
				Results: rs,
			})
		}
		l.types = append(l.types, it)

	case *semantic.ImplementsDecl:
		l.types = append(l.types, &ir.ImplementsDecl{
			Implements: t.Implements,
			Interface:  t.RawType,
		})

	default:
		l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("unsupported declaration %T", t)})
	}
}

func (l *Lower) fn(decl *semantic.FuncDecl) *ir.Func {
	oldBlockName := l.blockName
	oldblocks := l.blocks
	oldInstructions := slices.Clone(l.instructions)
	oldTIndex := l.tIndex
	oldLabelIndex := l.labelIndex
	defer func() {
		l.blockName = oldBlockName
		l.blocks = oldblocks
		l.instructions = oldInstructions
		l.tIndex = oldTIndex
		l.labelIndex = oldLabelIndex
	}()
	l.blockName = "entry"

	f := &ir.Func{Name: decl.Name}
	if decl.Receiver != nil {
		f.Receiver = &ir.Receiver{Name: decl.Receiver.Name, Type: decl.Receiver.RawType}
	}
	var param, result []ir.Param

	for _, p := range decl.Params {
		param = append(param, ir.Param{Name: p.Name, Type: p.Type.String()})
	}
	f.Params = param

	for _, p := range decl.Results {
		result = append(result, ir.Param{Name: p.Name, Type: p.Type.String()})
	}
	f.Results = result

	if decl.Body == nil {
		f.Label = "entry"
		l.instructions = append(l.instructions, &ir.Return{})
		l.blocks = append(l.blocks, &ir.Block{
			Instructions: slices.Clone(l.instructions),
		})
		l.instructions = nil
		f.Blocks = l.blocks
		return f
	}

	f.Label = "entry"
	data := l.lower(decl.Body.Stmts, inputConfig{})
	if len(decl.Results) == 0 && !data.flowTerminates {
		// Add implicit return for later use in codegen.
		// This allows to have consistent return statement at
		// end of function without return values.
		if len(l.blocks) > 0 {
			last := len(l.blocks) - 1
			l.blocks[last].Instructions = append(l.blocks[last].Instructions, &ir.Return{})
		}
	}
	f.Blocks = l.blocks
	return f
}

// lower lowers any input stmt/expr to later create an instruction
func (l *Lower) lower(input any, config inputConfig) (data infos) {
	switch in := input.(type) {
	case []semantic.Stmt:
		for _, st := range in {
			result := l.lower(st, config)
			data.flowTerminates = result.flowTerminates
			l.blocks = append(l.blocks, &ir.Block{
				Instructions: slices.Clone(l.instructions),
			})
			l.instructions = nil
		}

	case semantic.Stmt:
		return l.lowerStmt(in, config)

	case semantic.Expr:
		return l.lowerExpr(in)

	default:
		l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("unsupported input %T", in)})
	}

	return
}

// lowerStmt lowers expr to later create an instruction
func (l *Lower) lowerStmt(t semantic.Stmt, config inputConfig) (data infos) {
	switch stmt := t.(type) {
	case *semantic.FallThroughStmt:
	case *semantic.ReturnStmt:
		data.flowTerminates = true
		if len(stmt.Values) == 0 {
			l.instructions = append(l.instructions, &ir.Return{})
			data.values = append(data.values, ir.Value(""))
			return
		}

		var rt []ir.Value
		irr := &ir.Return{}
		for _, v := range stmt.Values {
			st := l.lower(v, config)
			rt = append(rt, st.values...)
			for _, rv := range st.values {
				irr.Values = append(irr.Values, string(rv))
			}
		}

		l.instructions = append(l.instructions, irr)
		data.values = rt
		return

	case *semantic.AssignmentStmt:
		operator := token.AssignOpString(stmt.Operator)

		// One RHS can be a multi-value function call.
		if len(stmt.Right) == 1 {
			right := l.lower(stmt.Right[0], inputConfig{})

			for k, ss := range stmt.Symbol {
				if ss.IsBlank {
					continue
				}

				switch {
				case (ss.IsFunc || ss.IsMethod) && ss.IsMultiValue:
					if ss.IsStructFieldAssignment {
						left := l.lower(stmt.Left[k], inputConfig{})

						t := fmt.Sprintf("t%d", l.tIndex)
						l.tIndex++

						l.instructions = append(l.instructions, &ir.Extract{
							Result: t,
							Value:  singleValue(right.values),
							Index:  k,
						})

						l.instructions = append(l.instructions, &ir.FieldSet{
							Fields:   left.structFieldAssignment,
							Operator: operator,
							Value:    t,
						})
					} else {
						l.instructions = append(l.instructions, &ir.Extract{
							Result: ss.Name,
							Value:  singleValue(right.values),
							Index:  k,
						})
					}

				case ss.IsStructFieldAssignment:
					left := l.lower(stmt.Left[k], inputConfig{})
					l.instructions = append(l.instructions, &ir.FieldSet{
						Fields:   left.structFieldAssignment,
						Operator: operator,
						Value:    singleValue(right.values),
					})

				default:
					if stmt.Operator == token.Define {
						l.instructions = append(l.instructions, &ir.Var{
							Result: ss.Name,
							Type:   ss.Type.String(),
							Value:  singleValue(right.values),
						})
					} else {
						l.instructions = append(l.instructions, &ir.Assignment{
							Result:   ss.Name,
							Type:     ss.Type.String(),
							Operator: operator,
							Value:    singleValue(right.values),
						})
					}
				}

				data.values = append(data.values, ir.Value(ss.Name))
			}
			return
		}

		// Multiple RHS values:
		//
		// 1. Evaluate each RHS from left to right.
		// 2. Snapshot each resulting value immediately.
		// 3. Only after all RHS values are captured, modify the LHS.
		snapshots := make([]string, len(stmt.Right))
		snapshotsType := make([]string, len(stmt.Right))

		for k, right := range stmt.Right {
			result := l.lower(right, inputConfig{})

			t := fmt.Sprintf("t%d", l.tIndex)
			l.tIndex++

			if stmt.Operator == token.Define {
				l.instructions = append(l.instructions, &ir.Var{
					Result: t,
					Type:   stmt.Symbol[k].Type.String(),
					Value:  singleValue(result.values),
				})
			} else {
				l.instructions = append(l.instructions, &ir.Assignment{
					Result:   t,
					Type:     stmt.Symbol[k].Type.String(),
					Operator: operator,
					Value:    singleValue(result.values),
				})
			}

			snapshots[k] = t
			snapshotsType[k] = stmt.Symbol[k].Type.String()
		}

		for k, ss := range stmt.Symbol {
			if ss.IsBlank {
				continue
			}

			if ss.IsStructFieldAssignment {
				left := l.lower(stmt.Left[k], inputConfig{})
				l.instructions = append(l.instructions, &ir.FieldSet{
					Fields:   left.structFieldAssignment,
					Operator: operator,
					Value:    snapshots[k],
				})
			} else {
				if stmt.Operator == token.Define {
					l.instructions = append(l.instructions, &ir.Var{
						Result: ss.Name,
						Type:   snapshotsType[k],
						Value:  snapshots[k],
					})
				} else {
					l.instructions = append(l.instructions, &ir.Assignment{
						Result:   ss.Name,
						Type:     snapshotsType[k],
						Operator: operator,
						Value:    snapshots[k],
					})
				}
			}

			data.values = append(data.values, ir.Value(ss.Name))
		}
		return

	case *semantic.IfStmt:
		labelIndex := l.labelIndex
		l.labelIndex++

		cond := l.lower(stmt.Condition, config)
		br := &ir.Branch{Condition: singleValue(cond.values)}
		br.List = append(br.List, ir.BranchSub{Name: "if_then", Index: labelIndex})

		if len(stmt.Else) > 0 {
			br.List = append(br.List, ir.BranchSub{Name: "if_else", Index: labelIndex})
		} else {
			br.List = append(br.List, ir.BranchSub{Name: "if_end", Index: labelIndex})
		}
		l.instructions = append(l.instructions, br)

		l.instructions = append(l.instructions, &ir.Label{Name: "if_then", Index: labelIndex})
		jump := &ir.Jump{Name: "if_end", Index: labelIndex}
		end := &ir.Label{Name: "if_end", Index: labelIndex}

		var (
			breaks bool
			thenr  infos
		)
		for _, v := range stmt.Then {
			thenr = l.lower(v, config)
			if thenr.breaks {
				breaks = true
			}
		}

		if !thenr.flowTerminates {
			l.instructions = append(l.instructions, jump)
		}

		var elser infos
		if len(stmt.Else) > 0 {
			l.instructions = append(l.instructions, &ir.Label{Name: "if_else", Index: labelIndex})
			for _, v := range stmt.Else {
				elser = l.lower(v, config)
				if elser.breaks {
					breaks = true
				}
			}

			if !elser.flowTerminates {
				l.instructions = append(l.instructions, jump)
			}
		}

		data.breaks = breaks
		data.flowTerminates = thenr.flowTerminates && elser.flowTerminates
		if !data.flowTerminates {
			l.instructions = append(l.instructions, end)
		}

	case *semantic.SwitchStmt:
		labelIndex := l.labelIndex
		l.labelIndex++

		type branch struct {
			name  string
			index int
			dft   bool
		}

		type swLabel struct {
			label    string
			branches []branch
			dft      bool
			index    int
			isMulti  bool
			value    semantic.Expr
		}

		type next struct {
			jump  string
			index int
			dft   bool
		}

		type swCase struct {
			dft   bool
			casee string
			index int
			body  []semantic.Stmt
			next  next
		}

		var (
			swLabels         []swLabel
			swCases          []swCase
			isFallingThrough bool
			hasDefault       bool
		)

		idx := 1
		fillPrevBranch := -1
		for k, sc := range stmt.Cases {
			swc := swLabel{}

			switch len(sc.Values) {
			case 0:
				hasDefault = true
				swc.dft = true
				swc.label = fmt.Sprintf("switch_%d_default", labelIndex)
				br := branch{name: swc.label, dft: true}
				swc.branches = append(swc.branches, br)

				lgl := len(swLabels)
				if lgl > 0 && len(stmt.Cases)-1 == k {
					// if last, fill previous label
					swLabels[lgl-1].branches = append(swLabels[lgl-1].branches, br)
				}
				if lgl > 0 {
					// default ONLY participates at case level when the previous one
					// falltrough in here.
					// It DOES NOT participates at label level and
					// its placements remain irrelevant regarding the control flow graph (CFG)
					fillPrevBranch = lgl - 1
				}
				swLabels = append(swLabels, swc)

				lgh := len(swCases)
				if isFallingThrough && lgh > 0 {
					swCases[lgh-1].next.jump = swc.label
					swCases[lgh-1].next.index = idx
					swCases[lgh-1].next.dft = true
				}

				if isFallingThroughStmt(sc.Body) {
					isFallingThrough = true
				} else {
					isFallingThrough = false
				}

				swCases = append(swCases, swCase{
					dft:   true,
					casee: swc.label,
					body:  sc.Body,
				})

				idx++

			case 1:
				swc.label = fmt.Sprintf("switch_%d_check", labelIndex)
				swc.index = idx
				swc.value = sc.Values[0]
				casee := fmt.Sprintf("switch_%d_case", labelIndex)

				if fillPrevBranch != -1 {
					br := branch{name: swc.label, index: idx}
					swLabels[fillPrevBranch].branches = append(swLabels[fillPrevBranch].branches, br)
					fillPrevBranch = -1
				}
				br := branch{name: casee, index: idx}
				swc.branches = append(swc.branches, br)
				lgl := len(swLabels)
				if lgl > 0 {
					br.name = swc.label
					swLabels[lgl-1].branches = append(swLabels[lgl-1].branches, br)
				}
				swLabels = append(swLabels, swc)

				lgh := len(swCases)
				if isFallingThrough && lgh > 0 {
					swCases[lgh-1].next.jump = casee
					swCases[lgh-1].next.index = idx
				}

				if isFallingThroughStmt(sc.Body) {
					isFallingThrough = true
				} else {
					isFallingThrough = false
				}

				swCases = append(swCases, swCase{
					casee: casee,
					index: idx,
					body:  sc.Body,
				})

				idx++

			default:
				swc.isMulti = true

				casee := fmt.Sprintf("switch_%d_case", labelIndex)
				lgh := len(swCases)
				if isFallingThrough && lgh > 0 {
					swCases[lgh-1].next.jump = casee
					swCases[lgh-1].next.index = idx
				}

				if isFallingThroughStmt(sc.Body) {
					isFallingThrough = true
				} else {
					isFallingThrough = false
				}

				swCases = append(swCases, swCase{
					casee: casee,
					index: idx,
					body:  sc.Body,
				})

				br := branch{name: casee, index: idx}
				swc.branches = append(swc.branches, br)
				for _, sv := range sc.Values {
					swc.label = fmt.Sprintf("switch_%d_check", labelIndex)
					swc.index = idx
					swc.value = sv

					if fillPrevBranch != -1 {
						br := branch{name: swc.label, index: idx}
						swLabels[fillPrevBranch].branches = append(swLabels[fillPrevBranch].branches, br)
						fillPrevBranch = -1
					}

					lgl := len(swLabels)
					if lgl > 0 {
						br := branch{name: swc.label, index: idx}
						swLabels[lgl-1].branches = append(swLabels[lgl-1].branches, br)
					}
					swLabels = append(swLabels, swc)
					idx++
				}
			}
		}

		var tagValue, result string
		if stmt.Init != nil {
			tagValue = singleValue(l.lower(stmt.Init, inputConfig{}).values)
		}

		if stmt.Tag != nil {
			tagValue = singleValue(l.lower(stmt.Tag, inputConfig{}).values)
			result = fmt.Sprintf("t%d", l.tIndex)
			l.tIndex++
		}

		lgl := len(swLabels)
		if lgl > 0 {
			if config.isForSwitch {
				config.isForSwitch = false
				nonDefaultCase := 0
				for k, swl := range swLabels {
					if !swl.dft {
						nonDefaultCase = k
						break
					}
				}
				swl := swLabels[nonDefaultCase]
				jump := &ir.Jump{Name: swl.label, Index: swl.index, NoSuffix: swl.dft}
				l.instructions = append(l.instructions, jump)
			}

			if hasDefault {
				swLabels[lgl-1].branches = append(swLabels[lgl-1].branches, branch{
					name: fmt.Sprintf("switch_%d_default", labelIndex),
					dft:  true,
				})
			} else {
				swLabels[lgl-1].branches = append(swLabels[lgl-1].branches, branch{
					name: fmt.Sprintf("switch_%d_end", labelIndex),
					dft:  true,
				})
			}
		}

		for _, sc := range swLabels {
			if !sc.dft {
				lb := &ir.Label{
					Name:     sc.label,
					Index:    sc.index,
					NoSuffix: sc.dft,
				}
				l.instructions = append(l.instructions, lb)

				br := &ir.Branch{}
				if stmt.Tag == nil {
					br.Condition = singleValue(l.lower(sc.value, inputConfig{}).values)
				} else {
					l.instructions = append(l.instructions, &ir.Binary{
						Result: result,
						Op:     token.BinaryOpString(token.Eq) + "_" + semantic.TBool.String(),
						Left:   tagValue,
						Right:  singleValue(l.lower(sc.value, inputConfig{}).values),
					})
					br.Condition = string(result)
				}

				if sc.isMulti {
					for _, v := range sc.branches {
						br.List = append(br.List, ir.BranchSub{
							Name:     v.name,
							Index:    v.index,
							NoSuffix: v.dft,
						})
					}
				} else {
					for _, v := range sc.branches {
						br.List = append(br.List, ir.BranchSub{
							Name:     v.name,
							Index:    v.index,
							NoSuffix: v.dft,
						})
					}
				}
				l.instructions = append(l.instructions, br)
			}
		}

		post := func(body []semantic.Stmt, next next) (flowTerminates, fallsThrough bool) {
			for _, st := range body {
				if isFallingThroughStmt([]semantic.Stmt{st}) {
					fallsThrough = true
				} else {
					result := l.lowerStmt(st, config)
					flowTerminates = result.flowTerminates
				}
			}

			if next.jump != "" {
				l.instructions = append(l.instructions, &ir.Jump{
					Name:     next.jump,
					Index:    next.index,
					NoSuffix: next.dft,
				})
			} else {
				if !flowTerminates {
					l.instructions = append(l.instructions, &ir.Jump{
						Name:     fmt.Sprintf("switch_%d_end", labelIndex),
						NoSuffix: true,
					})
				}
			}
			return
		}

		// var breaks bool
		flowTerminates := true
		for _, sc := range swCases {
			lb := &ir.Label{
				Name:  sc.casee,
				Index: sc.index,
			}
			if sc.dft {
				lb.NoSuffix = true
			}
			l.instructions = append(l.instructions, lb)

			result, fallsThrough := post(sc.body, sc.next)

			if !fallsThrough {
				flowTerminates = flowTerminates && result
			}
		}

		data.flowTerminates = hasDefault && flowTerminates
		if !data.flowTerminates {
			l.instructions = append(l.instructions, &ir.Label{
				Name:     fmt.Sprintf("switch_%d_end", labelIndex),
				NoSuffix: true,
			})
		}

	case *semantic.DeclStmt:
		l.decl(stmt.Decl, false)

	case *semantic.ForStmt:
		labelIndex := l.labelIndex
		l.labelIndex++

		var config inputConfig
		lcond := &ir.Label{Name: "for_cond", Index: labelIndex}
		lbody := &ir.Label{Name: "for_body", Index: labelIndex}
		lpost := &ir.Label{Name: "for_post", Index: labelIndex}
		lend := &ir.Label{Name: "for_end", Index: labelIndex}

		jumpCond := &ir.Jump{Name: "for_cond", Index: labelIndex}
		jumpBody := &ir.Jump{Name: "for_body", Index: labelIndex}
		jumpPost := &ir.Jump{Name: "for_post", Index: labelIndex}
		jumpBreaks := &ir.Jump{Name: "for_end", Index: labelIndex}

		config.isForSwitch = false
		config.continues = jumpPost
		config.breaks = jumpBreaks

		// infinite
		if stmt.Init == nil && stmt.Condition == nil {
			config.forStmt = forStmtInfinite
			config.continues = jumpBody
			l.instructions = append(l.instructions, jumpBody, lbody)

			var (
				result infos
				breaks bool
			)
			for _, body := range stmt.Body.Stmts {
				switch body.(type) {
				case *semantic.SwitchStmt:
					config.isForSwitch = true
				}

				result = l.lowerStmt(body, config)
				if result.breaks {
					breaks = true
				}
			}

			if !result.flowTerminates {
				l.instructions = append(l.instructions, jumpBody)
			}

			// This MUST be kept ONLY for infinite loop
			// because when it terminates, no unreachable code must go after it.
			// condition loop and 3 clauses loop MUST NOT do this because the condition can be false
			// One exception is when break statement is found, we need
			// to reach for_end label
			data.flowTerminates = !breaks

			if breaks {
				l.instructions = append(l.instructions, lend)
			}
			return
		}

		// conditionned
		if stmt.Init == nil && stmt.Condition != nil {
			config.forStmt = forStmtConditional
			config.continues = jumpCond

			l.instructions = append(l.instructions, jumpCond, lcond)

			cond := l.lowerExpr(stmt.Condition)
			br := &ir.Branch{Condition: singleValue(cond.values)}
			br.List = append(br.List, ir.BranchSub{Name: "for_body", Index: labelIndex})
			br.List = append(br.List, ir.BranchSub{Name: "for_end", Index: labelIndex})
			l.instructions = append(l.instructions, br)
			l.instructions = append(l.instructions, lbody)

			var result infos
			for _, body := range stmt.Body.Stmts {
				switch body.(type) {
				case *semantic.SwitchStmt:
					config.isForSwitch = true
				}

				result = l.lowerStmt(body, config)
			}

			if !result.flowTerminates {
				l.instructions = append(l.instructions, jumpCond)
			}
			l.instructions = append(l.instructions, lend)
			return
		}

		// 3 clauses
		if stmt.Init != nil && stmt.Condition != nil {
			config.forStmt = forStmt3Clauses

			_ = l.lowerStmt(stmt.Init, inputConfig{})

			l.instructions = append(l.instructions, jumpCond, lcond)
			cond := l.lowerExpr(stmt.Condition)
			br := &ir.Branch{Condition: singleValue(cond.values)}
			br.List = append(br.List, ir.BranchSub{Name: "for_body", Index: labelIndex})
			br.List = append(br.List, ir.BranchSub{Name: "for_end", Index: labelIndex})
			l.instructions = append(l.instructions, br)

			l.instructions = append(l.instructions, lpost)
			_ = l.lowerStmt(stmt.Post, inputConfig{})
			l.instructions = append(l.instructions, jumpCond)
			l.instructions = append(l.instructions, lbody)

			var result infos
			for _, body := range stmt.Body.Stmts {
				switch body.(type) {
				case *semantic.SwitchStmt:
					config.isForSwitch = true
				}

				result = l.lowerStmt(body, config)
			}

			if !result.flowTerminates {
				l.instructions = append(l.instructions, jumpPost)
			}
			l.instructions = append(l.instructions, lend)
			return
		}

	case *semantic.BreakStmt:
		l.instructions = append(l.instructions, config.breaks)
		data.flowTerminates = true
		data.breaks = true
		return

	case *semantic.ContinueStmt:
		l.instructions = append(l.instructions, config.continues)
		data.flowTerminates = true
		return

	case *semantic.ExprStmt:
		_ = l.lowerExpr(stmt.Expr)

	case *semantic.IncDecStmt:
		x := l.lowerExpr(stmt.X)
		if x.isStructFieldAssignment {
			var operator string
			if stmt.Operator == token.PPlus {
				operator = "+="
			} else {
				operator = "-="
			}
			l.instructions = append(l.instructions, &ir.FieldSet{
				Fields:   x.structFieldAssignment,
				Operator: operator,
				Value:    "1",
			})
			return
		}

		l.instructions = append(l.instructions, &ir.IncDec{
			Value:    singleValue(x.values),
			Operator: token.AssignOpString(stmt.Operator),
		})

	case *semantic.RangeStmt:
		labelIndex := l.labelIndex
		l.labelIndex++

		var config inputConfig
		lcond := &ir.Label{Name: "range_cond", Index: labelIndex}
		lbody := &ir.Label{Name: "range_body", Index: labelIndex}
		lpost := &ir.Label{Name: "range_post", Index: labelIndex}
		lend := &ir.Label{Name: "range_end", Index: labelIndex}

		jumpCond := &ir.Jump{Name: "range_cond", Index: labelIndex}
		jumpPost := &ir.Jump{Name: "range_post", Index: labelIndex}
		jumpBreaks := &ir.Jump{Name: "range_end", Index: labelIndex}

		config.isForSwitch = false
		config.continues = jumpCond
		config.breaks = jumpBreaks

		cond := l.lowerExpr(stmt.X)
		condx := fmt.Sprintf("t%d", l.tIndex)
		l.tIndex++
		l.instructions = append(l.instructions, &ir.Assignment{
			Result:   condx,
			Type:     cond.exprType.String(),
			Operator: "=",
			Value:    singleValue(cond.values),
		})

		isMapExprKind := cond.exprKind == exprKindMap || cond.exprKind == exprKindHashMap || cond.exprUnderlyingKind == exprKindMap || cond.exprUnderlyingKind == exprKindHashMap
		if isMapExprKind {
			iter := fmt.Sprintf("t%d", l.tIndex)
			l.tIndex++
			l.instructions = append(l.instructions, &ir.MapIter{
				Result: iter,
				Value:  condx,
			})

			l.instructions = append(l.instructions, jumpCond, lcond)
			next := fmt.Sprintf("t%d", l.tIndex)
			l.tIndex++
			l.instructions = append(l.instructions, &ir.IterNext{
				Result: next,
				Value:  iter,
			})

			br := &ir.Branch{Condition: next}
			br.List = append(br.List, ir.BranchSub{Name: "range_body", Index: labelIndex})
			br.List = append(br.List, ir.BranchSub{Name: "range_end", Index: labelIndex})
			l.instructions = append(l.instructions, br, lbody)

			if stmt.Key != nil {
				key := l.lowerExpr(stmt.Key)
				if !key.isBlank {
					l.instructions = append(l.instructions, &ir.IterKey{
						Result: singleValue(key.values),
						Value:  iter,
					})
				}
			}

			if stmt.Value != nil {
				value := l.lowerExpr(stmt.Value)
				if !value.isBlank {
					l.instructions = append(l.instructions, &ir.IterValue{
						Result: singleValue(value.values),
						Value:  iter,
					})
				}
			}
		} else {
			config.continues = jumpPost
			typ := "int"
			if cond.exprKind == exprKindInterger || (cond.exprKind == exprKindNamedType && cond.exprUnderlyingKind == exprKindInterger) {
				typ = cond.exprType.String()
			}
			loopIndex := fmt.Sprintf("t%d", l.tIndex)
			l.tIndex++
			l.instructions = append(l.instructions, &ir.Var{
				Result: loopIndex,
				Type:   typ,
				Value:  "0",
			})

			var right string
			switch cond.exprKind {
			case exprKindInterger:
				right = condx

			case exprKindSlice, exprKindArray:
				t := fmt.Sprintf("t%d", l.tIndex)
				l.tIndex++
				l.instructions = append(l.instructions, &ir.Len{
					Result: t,
					Value:  condx,
				})
				right = t

			case exprKindNamedType:
				switch cond.exprUnderlyingKind {
				case exprKindInterger:
					right = condx

				case exprKindSlice, exprKindArray:
					t := fmt.Sprintf("t%d", l.tIndex)
					l.tIndex++
					l.instructions = append(l.instructions, &ir.Len{
						Result: t,
						Value:  condx,
					})
					right = t

				default:
					l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("unsupported or invalid range statement %T kind %d", stmt, cond.exprKind)})
					return
				}

			default:
				l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("unsupported or invalid range statement %T kind %d", stmt, cond.exprKind)})
				return
			}

			l.instructions = append(l.instructions, jumpCond, lcond)
			tbinary := fmt.Sprintf("t%d", l.tIndex)
			l.tIndex++
			l.instructions = append(l.instructions, &ir.Binary{
				Result: tbinary,
				Op:     token.BinaryOpString(token.Lt) + "_" + typ,
				Left:   loopIndex,
				Right:  right,
			})

			br := &ir.Branch{Condition: tbinary}
			br.List = append(br.List, ir.BranchSub{Name: "range_body", Index: labelIndex})
			br.List = append(br.List, ir.BranchSub{Name: "range_end", Index: labelIndex})
			l.instructions = append(l.instructions, br)

			l.instructions = append(l.instructions, lpost)
			l.instructions = append(l.instructions, &ir.IncDec{
				Value:    loopIndex,
				Operator: token.AssignOpString(token.PPlus),
			})
			l.instructions = append(l.instructions, jumpCond, lbody)

			if stmt.Key != nil {
				key := l.lowerExpr(stmt.Key)
				if !key.isBlank {
					l.instructions = append(l.instructions, &ir.Assignment{
						Result:   singleValue(key.values),
						Type:     key.symbol.Type.String(),
						Operator: "=",
						Value:    loopIndex,
					})
				}
			}

			if stmt.Value != nil {
				switch cond.exprKind {
				case exprKindInterger:

				case exprKindSlice, exprKindArray:
					value := l.lowerExpr(stmt.Value)
					if !value.isBlank {
						l.instructions = append(l.instructions, &ir.Index{
							Result: singleValue(value.values),
							Name:   condx,
							Value:  loopIndex,
						})
					}

				case exprKindNamedType:
					switch cond.exprUnderlyingKind {
					case exprKindInterger:

					case exprKindSlice, exprKindArray:
						value := l.lowerExpr(stmt.Value)
						if !value.isBlank {
							l.instructions = append(l.instructions, &ir.Index{
								Result: singleValue(value.values),
								Name:   condx,
								Value:  loopIndex,
							})
						}

					default:
						// kept here as a safe guard
						l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("unsupported or invalid range statement %T kind %d", stmt, cond.exprKind)})
						return
					}

				default:
					// kept here as a safe guard
					l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("unsupported or invalid range statement %T kind %d", stmt, cond.exprKind)})
					return
				}
			}
		}

		var result infos
		for _, body := range stmt.Body.Stmts {
			switch body.(type) {
			case *semantic.SwitchStmt:
				config.isForSwitch = true
			}

			result = l.lowerStmt(body, config)
		}

		if !result.flowTerminates {
			if isMapExprKind {
				l.instructions = append(l.instructions, jumpCond)
			} else {
				l.instructions = append(l.instructions, jumpPost)
			}
		}

		l.instructions = append(l.instructions, lend)

	default:
		l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("unsupported statement %T", stmt)})
	}

	return
}

// lowerExpr lowers expr to later create an instruction
func (l *Lower) lowerExpr(t semantic.Expr) (data infos) {
	switch expr := t.(type) {
	case *semantic.IntLitExpr:
		data.values = append(data.values, ir.Value(expr.Value))
		kind, typ, ukind := l.exprTypeKind(expr.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.FloatLitExpr:
		data.values = append(data.values, ir.Value(expr.Value))
		kind, typ, ukind := l.exprTypeKind(expr.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.BoolLitExpr:
		data.values = append(data.values, ir.Value(expr.Value))
		kind, typ, ukind := l.exprTypeKind(expr.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.StringLitExpr:
		t := fmt.Sprintf("t%d", l.tIndex)
		l.tIndex++
		l.instructions = append(l.instructions, &ir.Const{
			Result: t,
			Type:   expr.Type.String(),
			Value:  expr.Value,
		})
		data.values = append(data.values, ir.Value(t))
		kind, typ, ukind := l.exprTypeKind(expr.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.IdentExpr:
		data.isBlank = semantic.IsBlank(expr.Value)
		data.values = append(data.values, ir.Value(expr.Value))
		data.symbol = expr.Symbol
		kind, typ, ukind := l.exprTypeKind(expr.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.BinaryExpr:
		left := l.lower(expr.Left, inputConfig{})
		right := l.lower(expr.Right, inputConfig{})
		lv := singleValue(left.values)
		rv := singleValue(right.values)

		t := fmt.Sprintf("t%d", l.tIndex)
		l.tIndex++
		l.instructions = append(l.instructions, &ir.Binary{
			Result: t,
			Op:     token.BinaryOpString(expr.Operator) + "_" + expr.Type.String(),
			Left:   lv,
			Right:  rv,
		})
		data.values = append(data.values, ir.Value(t))
		kind, typ, ukind := l.exprTypeKind(expr.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.ConversionExpr:
		value := l.lower(expr.Value, inputConfig{})
		t := fmt.Sprintf("t%d", l.tIndex)
		l.tIndex++
		l.instructions = append(l.instructions, &ir.Convert{
			Result: t,
			Type:   expr.To.String(),
			Value:  singleValue(value.values),
		})

		data.values = append(data.values, ir.Value(t))
		kind, typ, ukind := l.exprTypeKind(expr.To)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.CallExpr:
		var args []string
		if expr.IsFunc {
			for _, v := range expr.Args {
				args = append(args, singleValue(l.lower(v, inputConfig{}).values))
			}
		}
		callee := l.lower(expr.Callee, inputConfig{})

		if callee.isSelectorExprMethod {
			irc := &ir.CallMethod{
				Name: singleValue(callee.values),
				Args: callee.methodArgs,
			}
			if callee.returnsValues {
				t := fmt.Sprintf("t%d", l.tIndex)
				l.tIndex++
				irc.Result = t
				data.values = append(data.values, ir.Value(t))
			}
			l.instructions = append(l.instructions, irc)
		} else {
			irc := &ir.Call{
				Name:   singleValue(callee.values),
				Args:   args,
				IsFunc: expr.IsFunc,
				Symbol: callee.symbol,
			}
			if expr.ReturnedValueCount > 0 {
				t := fmt.Sprintf("t%d", l.tIndex)
				l.tIndex++
				irc.Result = t
				data.values = append(data.values, ir.Value(t))
			}
			l.instructions = append(l.instructions, irc)
		}

		kind, typ, ukind := l.exprTypeKind(expr.CalleeType)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.UnaryExpr:
		ex := l.lower(expr.Right, inputConfig{})
		value := singleValue(ex.values)

		t := fmt.Sprintf("t%d", l.tIndex)
		l.tIndex++
		l.instructions = append(l.instructions, &ir.Unary{
			Result:   t,
			Operator: token.UnaryOpString(expr.Operator),
			Value:    value,
		})
		data.values = append(data.values, ir.Value(t))
		kind, typ, ukind := l.exprTypeKind(expr.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.SliceLitExpr:
		var s []string
		for _, el := range expr.Elements {
			d := l.lowerExpr(el)
			s = append(s, singleValue(d.values))
		}
		r := "[" + strings.Join(s, ",") + "]"
		data.values = append(data.values, ir.Value(r))
		kind, typ, ukind := l.exprTypeKind(expr.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind
		return

	case *semantic.SelectorExpr:
		ex := l.lower(expr.X, inputConfig{})
		data.isStructFieldAssignment = expr.IsStructFieldAssignment
		data.isSelectorExprMethod = expr.IsMethod
		data.returnsValues = expr.ReturnedValueCount > 0

		if expr.IsStructFieldAssignment {
			var selectors []string
			if ex.isStructFieldAssignment {
				selectors = append(selectors, ex.structFieldAssignment...)
			}

			if len(ex.values) > 0 {
				selectors = append(selectors, singleValue(ex.values))
			}

			selectors = append(selectors, expr.Selector)

			kind, typ, ukind := l.exprTypeKind(expr.LastFieldType)
			data.exprKind = kind
			data.exprType = typ
			data.exprUnderlyingKind = ukind
			data.structFieldAssignment = slices.Clone(selectors)
			return
		}

		t := fmt.Sprintf("t%d", l.tIndex)
		l.tIndex++
		if expr.IsMethod {
			l.instructions = append(l.instructions, &ir.MethodGet{
				Result:   t,
				X:        singleValue(ex.values),
				Selector: expr.Selector,
			})

			data.values = append(data.values, ir.Value(t))
			for _, v := range expr.Args {
				data.methodArgs = append(data.methodArgs, singleValue(l.lower(v, inputConfig{}).values))
			}
		} else {
			l.instructions = append(l.instructions, &ir.FieldGet{
				Result:   t,
				X:        singleValue(ex.values),
				Selector: expr.Selector,
			})
			data.values = append(data.values, ir.Value(t))
		}

		kind, typ, ukind := l.exprTypeKind(expr.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind

		if expr.IsStructFieldRead {
			kind, typ, ukind := l.exprTypeKind(expr.LastFieldType)
			data.exprKind = kind
			data.exprType = typ
			data.exprUnderlyingKind = ukind
		}

		return

	case *semantic.StructExpr:
		t := fmt.Sprintf("t%d", l.tIndex)
		l.tIndex++

		l.instructions = append(l.instructions, &ir.StructInit{
			Result: t,
			Value:  expr.Name,
		})

		for _, f := range expr.Fields {
			value := l.lower(f.Value, inputConfig{})
			l.instructions = append(l.instructions, &ir.FieldSet{
				Fields:   []string{t, f.Key},
				Operator: "=",
				Value:    singleValue(value.values),
			})
		}

		data.values = append(data.values, ir.Value(t))
		kind, typ, ukind := l.exprTypeKind(expr.Symbol.Type)
		data.exprKind = kind
		data.exprType = typ
		data.exprUnderlyingKind = ukind

	default:
		l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("unsupported expression %T", expr)})
	}

	return
}

// exprTypeKind returns expression kind based on its type
func (l *Lower) exprTypeKind(expr semantic.Type) (exprKind, semantic.Type, exprKind) {
	switch t := expr.(type) {
	case *semantic.BuiltinType:
		if semantic.IsInteger(t) {
			return exprKindInterger, t, exprKindInvalid
		}

	case *semantic.SliceType:
		return exprKindSlice, t, exprKindInvalid

	case *semantic.ArrayType:
		return exprKindArray, t, exprKindInvalid

	case *semantic.MapType:
		return exprKindMap, t, exprKindInvalid

	case *semantic.HashMapType:
		return exprKindHashMap, t, exprKindInvalid

	case *semantic.FuncMethod:
		if len(t.FuncType.Results) == 1 {
			return l.exprTypeKind(t.FuncType.Results[0].Type)
		}
		return exprKindFuncMethod, t, exprKindInvalid

	case *semantic.NamedType:
		ukind, _, _ := l.exprTypeKind(semantic.UnwrapNamed(t.UnderlyingType))
		return exprKindNamedType, t, ukind
	}

	return exprKindInvalid, nil, exprKindInvalid
}

// isFallingThroughStmt returns true if statement is fallthrough
func isFallingThroughStmt(stmt []semantic.Stmt) bool {
	switch len(stmt) {
	case 0:
		return false
	case 1:
		if _, ok := stmt[0].(*semantic.FallThroughStmt); ok {
			return true
		}
		return false
	default:
		if _, ok := stmt[len(stmt)-1].(*semantic.FallThroughStmt); ok {
			return true
		}
		return false
	}
}

// singleValue returns "" if the slice is empty
// otherwise the related string
func singleValue(s []ir.Value) string {
	if len(s) == 0 {
		return ""
	}
	return string(s[0])
}
