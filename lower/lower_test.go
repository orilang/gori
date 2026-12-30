package lower

import (
	"fmt"
	"testing"

	"github.com/orilang/gori/ir"
	"github.com/orilang/gori/lexer"
	"github.com/orilang/gori/parser"
	"github.com/orilang/gori/semantic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLower_Lower(t *testing.T) {
	t.Run("x1", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main
func multiply(a int, b int) int {
    return a * b + b * a
}

func main() {
    x := multiply(int(1), int(2))
}`,
				expected: `func multiply(a:int, b:int) -> int
entry:
    t0 = mul_int a, b
    t1 = mul_int b, a
    t2 = add_int t0, t1
    return t2

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call multiply(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func add(a int, b int) int {
    return a + b
}

func main() {
    x := add(int(1), int(2))
}`,
				expected: `func add(a:int, b:int) -> int
entry:
    t0 = add_int a, b
    return t0

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call add(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func add(a int, b int) (c int) {
    return a + b
}

func main() {
    x := add(int(1), int(2))
}`,
				expected: `func add(a:int, b:int) -> (c:int)
entry:
    t0 = add_int a, b
    return t0

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call add(t0, t1)
    x = var_int t2
    return

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())

			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("x2", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main
func f(a int, b int) (c int) {
    if a > 0 {
      return a
		}
    return b
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = gt_bool a, 0
    branch t0, if_then_0, if_end_0

if_then_0:
    return a

if_end_0:
    return b

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func f(a int, b int) (c int) {
    if a > 0 {
      return a
    } else {
      return b
    }
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = gt_bool a, 0
    branch t0, if_then_0, if_else_0

if_then_0:
    return a

if_else_0:
    return b

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func add(a int, b int) int {
    return a + b
}

func main() {
    a := float64(1)
    x := add(int(a), int(2))
}`,
				expected: `func add(a:int, b:int) -> int
entry:
    t0 = add_int a, b
    return t0

func main()
entry:
    t0 = convert_float64 1
    a = var_float64 t0
    t1 = convert_int a
    t2 = convert_int 2
    t3 = call add(t1, t2)
    x = var_int t3
    return

`,
			},
			{
				data: `package main
func f(a int, b int) (c int) {
    if a > int(0) {
      return a
    } else {
      x := int(1)
      return b
    }
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = convert_int 0
    t1 = gt_bool a, t0
    branch t1, if_then_0, if_else_0

if_then_0:
    return a

if_else_0:
    t2 = convert_int 1
    x = var_int t2
    return b

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func f(a int, b int) (c int) {
    if a > 0 {
      return a
    }
    return b
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = gt_bool a, 0
    branch t0, if_then_0, if_end_0

if_then_0:
    return a

if_end_0:
    return b

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func f(a int, b int) (c int) {
    if a > int(0) {
      if a < int(2) {
        return int(1)
      }
      return int(0)
    } else {
      x := int(1)
      return b
    }
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = convert_int 0
    t1 = gt_bool a, t0
    branch t1, if_then_0, if_else_0

if_then_0:
    t2 = convert_int 2
    t3 = lt_bool a, t2
    branch t3, if_then_1, if_end_1

if_then_1:
    t4 = convert_int 1
    return t4

if_end_1:
    t5 = convert_int 0
    return t5

if_else_0:
    t6 = convert_int 1
    x = var_int t6
    return b

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func f(a int, b int) (c int) {
    c = int(1)
    if a > int(0) {
      c = a
    } else {
      return b
    }
    return c
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = convert_int 1
    c = t0
    t1 = convert_int 0
    t2 = gt_bool a, t1
    branch t2, if_then_0, if_else_0

if_then_0:
    c = a
    jump if_end_0

if_else_0:
    return b

if_end_0:
    return c

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func f(a int, b int) (c int) {
    if a > 0 {
      c = a
    } else {
      c = b
    }
    return c
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = gt_bool a, 0
    branch t0, if_then_0, if_else_0

if_then_0:
    c = a
    jump if_end_0

if_else_0:
    c = b
    jump if_end_0

if_end_0:
    return c

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func f(a int, b int) (c int) {
    if a > 0 {
      c = a
    } else {
      c = b
    }
    return
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = gt_bool a, 0
    branch t0, if_then_0, if_else_0

if_then_0:
    c = a
    jump if_end_0

if_else_0:
    c = b
    jump if_end_0

if_end_0:
    return

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func f(a int, b int) (c int) {
    if a > 0 {
      c = a
    } else if a < 0 {
      c = - int(1)
    } else {
      c = b
    }
    return
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = gt_bool a, 0
    branch t0, if_then_0, if_else_0

if_then_0:
    c = a
    jump if_end_0

if_else_0:
    t1 = lt_bool a, 0
    branch t1, if_then_1, if_else_1

if_then_1:
    t2 = convert_int 1
    t3 = -t2
    c = t3
    jump if_end_1

if_else_1:
    c = b
    jump if_end_1

if_end_1:
    jump if_end_0

if_end_0:
    return

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main
func f(a int, b int) (c int) {
    if a > 0 {
      c = a
    } else if a < 0 {
      c = int(-1)
    } else {
      c = b
    }
    return
}

func main() {
    x := f(int(1), int(2))
}`,
				expected: `func f(a:int, b:int) -> (c:int)
entry:
    t0 = gt_bool a, 0
    branch t0, if_then_0, if_else_0

if_then_0:
    c = a
    jump if_end_0

if_else_0:
    t1 = lt_bool a, 0
    branch t1, if_then_1, if_else_1

if_then_1:
    t2 = -1
    t3 = convert_int t2
    c = t3
    jump if_end_1

if_else_1:
    c = b
    jump if_end_1

if_end_1:
    jump if_end_0

if_end_0:
    return

func main()
entry:
    t0 = convert_int 1
    t1 = convert_int 2
    t2 = call f(t0, t1)
    x = var_int t2
    return

`,
			},
			{
				data: `package main

func main() {
  a := true
  b := true
  if a {
    if b {
        return
    } else {
        return
    }
  } else {
    return
  }
}`,
				expected: `func main()
entry:
    a = var_bool true
    b = var_bool true
    branch a, if_then_0, if_else_0

if_then_0:
    branch b, if_then_1, if_else_1

if_then_1:
    return

if_else_1:
    return

if_else_0:
    return

`,
			},
			{
				data: `package main

func main() {
  a := true
  b := true
  d := int(0)

  if a {
      if b {
          return
      }
      d = int(1)
  } else {
      return
  }
  return
}`,
				expected: `func main()
entry:
    a = var_bool true
    b = var_bool true
    t0 = convert_int 0
    d = var_int t0
    branch a, if_then_0, if_else_0

if_then_0:
    branch b, if_then_1, if_end_1

if_then_1:
    return

if_end_1:
    t1 = convert_int 1
    d = t1
    jump if_end_0

if_else_0:
    return

if_end_0:
    return

`,
			},
			{
				data: `package main

func main() {
  a := true
  b := true

  if a {
      if b {
          return
      }
      return
  } else {
      return
  }
}`,
				expected: `func main()
entry:
    a = var_bool true
    b = var_bool true
    branch a, if_then_0, if_else_0

if_then_0:
    branch b, if_then_1, if_end_1

if_then_1:
    return

if_end_1:
    return

if_else_0:
    return

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())

			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("dummy_lower_tests", func(t *testing.T) {
		tests := []struct {
			data     any
			expected ir.Value
			err      bool
		}{
			{
				data:     &semantic.IntLitExpr{Type: semantic.TInt, Value: "1"},
				expected: ir.Value("1"),
			},
			{
				data:     &semantic.BoolLitExpr{Type: semantic.TBool, Value: "true"},
				expected: ir.Value("true"),
			},
			{
				data:     &semantic.StringLitExpr{Type: semantic.TInt, Value: "yes"},
				expected: ir.Value("t0"),
			},
			{
				data:     &semantic.StringLitExpr{Type: semantic.TString, Value: "yes"},
				expected: ir.Value("t0"),
			},
			{
				data:     &semantic.FloatLitExpr{Type: semantic.TFloat, Value: "1.0"},
				expected: ir.Value("1.0"),
			},
			{
				data: semantic.StringLitExpr{Type: semantic.TInt, Value: "yes"},
				err:  true,
			},
		}

		for i, tc := range tests {
			l := NewLower(true)
			result := l.lower(tc.data, inputConfig{})
			if tc.err {
				require.Equal(t, tc.err, len(l.errors) > 0, i)
			} else {
				var ex []ir.Value
				ex = append(ex, tc.expected)
				require.Equal(t, ex, result.values, i)
			}
		}
	})

	t.Run("dummy_Lower_error", func(t *testing.T) {
		l := NewLower(true)
		l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("dummy")})
		_, diag := l.Lower(semantic.Program{})
		require.Equal(t, true, diag.HasErrors())
	})

	t.Run("dummy_decl_error", func(t *testing.T) {
		l := NewLower(true)
		l.errors = append(l.errors, Diagnostic{Err: fmt.Errorf("dummy")})
		l.decl(&semantic.InterfaceDecl{}, false)
		require.Equal(t, true, len(l.errors) > 0)
	})

	t.Run("dummy_expr_error", func(t *testing.T) {
		l := NewLower(true)
		l.lowerExpr(nil)
		require.Equal(t, true, len(l.errors) > 0)
	})

	t.Run("dummy_stmt_error", func(t *testing.T) {
		l := NewLower(true)
		l.lowerStmt(nil, inputConfig{})
		require.Equal(t, true, len(l.errors) > 0)
	})

	t.Run("x3", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main

func main() {
  a := int(0)

  switch a {
  case int(1), int(2):
    a = int(1)
  case int(3):
    a = int(1)
  }

  a = int(2)
}`,
				expected: `func main()
entry:
    t0 = convert_int 0
    a = var_int t0

switch_0_check_1:
    t2 = convert_int 1
    t1 = eq_bool a, t2
    branch t1, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t3 = convert_int 2
    t1 = eq_bool a, t3
    branch t1, switch_0_case_1, switch_0_check_3

switch_0_check_3:
    t4 = convert_int 3
    t1 = eq_bool a, t4
    branch t1, switch_0_case_3, switch_0_end

switch_0_case_1:
    t5 = convert_int 1
    a = t5
    jump switch_0_end

switch_0_case_3:
    t6 = convert_int 1
    a = t6
    jump switch_0_end

switch_0_end:
    t7 = convert_int 2
    a = t7
    return

`,
			},
			{
				data: `package main
func foo() int {
  return int(0)
}

func bar() int {
  return int(1)
}

func baz() int {
  return int(2)
}

func main() {
  a := int(0)
  b := int(0)

  switch a {
    case int(1):
      b = foo()

    case int(2), int(3):
      b = bar()

    default:
      b = baz()
  }
}`,
				expected: `func foo() -> int
entry:
    t0 = convert_int 0
    return t0

func bar() -> int
entry:
    t0 = convert_int 1
    return t0

func baz() -> int
entry:
    t0 = convert_int 2
    return t0

func main()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = convert_int 0
    b = var_int t1

switch_0_check_1:
    t3 = convert_int 1
    t2 = eq_bool a, t3
    branch t2, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t4 = convert_int 2
    t2 = eq_bool a, t4
    branch t2, switch_0_case_2, switch_0_check_3

switch_0_check_3:
    t5 = convert_int 3
    t2 = eq_bool a, t5
    branch t2, switch_0_case_2, switch_0_default

switch_0_case_1:
    t6 = call foo()
    b = t6
    jump switch_0_end

switch_0_case_2:
    t7 = call bar()
    b = t7
    jump switch_0_end

switch_0_default:
    t8 = call baz()
    b = t8
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func f(a int) int {
  return a * 2
}

func main() {
  a := int(0)

  switch z := f(a);z {
  case 1:
    fallthrough
  default:
    a = int(1)
  }
}`,
				expected: `func f(a:int) -> int
entry:
    t0 = mul_int a, 2
    return t0

func main()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = call f(a)
    z = var_int t1

switch_0_check_1:
    t2 = eq_bool z, 1
    branch t2, switch_0_case_1, switch_0_default

switch_0_case_1:
    jump switch_0_default

switch_0_default:
    t3 = convert_int 1
    a = t3
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func main() {
  a := int(0)

  switch a {
  case 1:
    a = int(1)
  default:
    a = int(1)
  }

  a = int(2)
}`,
				expected: `func main()
entry:
    t0 = convert_int 0
    a = var_int t0

switch_0_check_1:
    t1 = eq_bool a, 1
    branch t1, switch_0_case_1, switch_0_default

switch_0_case_1:
    t2 = convert_int 1
    a = t2
    jump switch_0_end

switch_0_default:
    t3 = convert_int 1
    a = t3
    jump switch_0_end

switch_0_end:
    t4 = convert_int 2
    a = t4
    return

`,
			},
			{
				data: `package main

func f(a int) int {
  return a * 2
}

func main() {
  a := int(0)

  switch z := f(a);z {
  case 1:
    a = f(a)*2
  case 2, 3:
    fallthrough
  case 4, 5:
    a = f(a)*3
  default:
    a = int(1)
  }
}`,
				expected: `func f(a:int) -> int
entry:
    t0 = mul_int a, 2
    return t0

func main()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = call f(a)
    z = var_int t1

switch_0_check_1:
    t2 = eq_bool z, 1
    branch t2, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = eq_bool z, 2
    branch t2, switch_0_case_2, switch_0_check_3

switch_0_check_3:
    t2 = eq_bool z, 3
    branch t2, switch_0_case_2, switch_0_check_4

switch_0_check_4:
    t2 = eq_bool z, 4
    branch t2, switch_0_case_4, switch_0_check_5

switch_0_check_5:
    t2 = eq_bool z, 5
    branch t2, switch_0_case_4, switch_0_default

switch_0_case_1:
    t3 = call f(a)
    t4 = mul_int t3, 2
    a = t4
    jump switch_0_end

switch_0_case_2:
    jump switch_0_case_4

switch_0_case_4:
    t5 = call f(a)
    t6 = mul_int t5, 3
    a = t6
    jump switch_0_end

switch_0_default:
    t7 = convert_int 1
    a = t7
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func f(a int) int {
  return a * 2
}

func main() {
  a := int(0)

  switch z := f(a);z {
  case 2, 3:
    fallthrough
  case 1:
    a = f(a)*2
  default:
    a = int(1)
  }
}`,
				expected: `func f(a:int) -> int
entry:
    t0 = mul_int a, 2
    return t0

func main()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = call f(a)
    z = var_int t1

switch_0_check_1:
    t2 = eq_bool z, 2
    branch t2, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = eq_bool z, 3
    branch t2, switch_0_case_1, switch_0_check_3

switch_0_check_3:
    t2 = eq_bool z, 1
    branch t2, switch_0_case_3, switch_0_default

switch_0_case_1:
    jump switch_0_case_3

switch_0_case_3:
    t3 = call f(a)
    t4 = mul_int t3, 2
    a = t4
    jump switch_0_end

switch_0_default:
    t5 = convert_int 1
    a = t5
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func f(a int) int {
  return a * 2
}

func main() {
  a := int(0)

  switch z := f(a);z {
  case 1:
  case 2, 3:
    a = 2
    fallthrough
  case 4, 5:
    a = f(2)
    a = a+1
    fallthrough
  case 6, 7:
    a = f(3)
    a = a+1
  default:
    a = int(1)
  }
}`,
				expected: `func f(a:int) -> int
entry:
    t0 = mul_int a, 2
    return t0

func main()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = call f(a)
    z = var_int t1

switch_0_check_1:
    t2 = eq_bool z, 1
    branch t2, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = eq_bool z, 2
    branch t2, switch_0_case_2, switch_0_check_3

switch_0_check_3:
    t2 = eq_bool z, 3
    branch t2, switch_0_case_2, switch_0_check_4

switch_0_check_4:
    t2 = eq_bool z, 4
    branch t2, switch_0_case_4, switch_0_check_5

switch_0_check_5:
    t2 = eq_bool z, 5
    branch t2, switch_0_case_4, switch_0_check_6

switch_0_check_6:
    t2 = eq_bool z, 6
    branch t2, switch_0_case_6, switch_0_check_7

switch_0_check_7:
    t2 = eq_bool z, 7
    branch t2, switch_0_case_6, switch_0_default

switch_0_case_1:
    jump switch_0_end

switch_0_case_2:
    a = 2
    jump switch_0_case_4

switch_0_case_4:
    t3 = call f(2)
    a = t3
    t4 = add_int a, 1
    a = t4
    jump switch_0_case_6

switch_0_case_6:
    t5 = call f(3)
    a = t5
    t6 = add_int a, 1
    a = t6
    jump switch_0_end

switch_0_default:
    t7 = convert_int 1
    a = t7
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func f(a int) int {
  return a * 2
}

func main() {
  a := int(0)

  switch {
  case a == 1:
  case a == 2:
    a = 2
    fallthrough
  case a == 3:
    a = f(2)
    a = a+1
    fallthrough
  case a == 4:
    a = f(3)
    a = a+1
  default:
    a = int(1)
  }
}`,
				expected: `func f(a:int) -> int
entry:
    t0 = mul_int a, 2
    return t0

func main()
entry:
    t0 = convert_int 0
    a = var_int t0

switch_0_check_1:
    t1 = eq_bool a, 1
    branch t1, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = eq_bool a, 2
    branch t2, switch_0_case_2, switch_0_check_3

switch_0_check_3:
    t3 = eq_bool a, 3
    branch t3, switch_0_case_3, switch_0_check_4

switch_0_check_4:
    t4 = eq_bool a, 4
    branch t4, switch_0_case_4, switch_0_default

switch_0_case_1:
    jump switch_0_end

switch_0_case_2:
    a = 2
    jump switch_0_case_3

switch_0_case_3:
    t5 = call f(2)
    a = t5
    t6 = add_int a, 1
    a = t6
    jump switch_0_case_4

switch_0_case_4:
    t7 = call f(3)
    a = t7
    t8 = add_int a, 1
    a = t8
    jump switch_0_end

switch_0_default:
    t9 = convert_int 1
    a = t9
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func f(a int) int {
  return a * 2
}

func main() {
  a := int(0)

  switch {
  case a == 1:
  case a == 2:
    a = 2
    fallthrough
  case a == 3:
    a = f(2)
    a = a+1
    fallthrough
  default:
    a = int(1)
  case a == 4:
    a = f(3)
    a = a+1
  }
}`,
				expected: `func f(a:int) -> int
entry:
    t0 = mul_int a, 2
    return t0

func main()
entry:
    t0 = convert_int 0
    a = var_int t0

switch_0_check_1:
    t1 = eq_bool a, 1
    branch t1, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = eq_bool a, 2
    branch t2, switch_0_case_2, switch_0_check_3

switch_0_check_3:
    t3 = eq_bool a, 3
    branch t3, switch_0_case_3, switch_0_check_5

switch_0_check_5:
    t4 = eq_bool a, 4
    branch t4, switch_0_case_5, switch_0_default

switch_0_case_1:
    jump switch_0_end

switch_0_case_2:
    a = 2
    jump switch_0_case_3

switch_0_case_3:
    t5 = call f(2)
    a = t5
    t6 = add_int a, 1
    a = t6
    jump switch_0_default

switch_0_default:
    t7 = convert_int 1
    a = t7
    jump switch_0_end

switch_0_case_5:
    t8 = call f(3)
    a = t8
    t9 = add_int a, 1
    a = t9
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func f(a int) int {
  return a * 2
}

func main() {
  a := int(0)

  switch {
  case a == 1:
  case a == 2:
    a = 2
    fallthrough
  case a == 3:
    a = f(2)
    a = a+1
  default:
    a = int(1)
  case a == 4:
    a = f(3)
    a = a+1
  }
}`,
				expected: `func f(a:int) -> int
entry:
    t0 = mul_int a, 2
    return t0

func main()
entry:
    t0 = convert_int 0
    a = var_int t0

switch_0_check_1:
    t1 = eq_bool a, 1
    branch t1, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = eq_bool a, 2
    branch t2, switch_0_case_2, switch_0_check_3

switch_0_check_3:
    t3 = eq_bool a, 3
    branch t3, switch_0_case_3, switch_0_check_5

switch_0_check_5:
    t4 = eq_bool a, 4
    branch t4, switch_0_case_5, switch_0_default

switch_0_case_1:
    jump switch_0_end

switch_0_case_2:
    a = 2
    jump switch_0_case_3

switch_0_case_3:
    t5 = call f(2)
    a = t5
    t6 = add_int a, 1
    a = t6
    jump switch_0_end

switch_0_default:
    t7 = convert_int 1
    a = t7
    jump switch_0_end

switch_0_case_5:
    t8 = call f(3)
    a = t8
    t9 = add_int a, 1
    a = t9
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func f(a int) int {
  return a * 2
}

func main() {
  a := int(0)

  switch z := f(a);z {
  case 1:
  default:
    a = int(1)
  case 2, 3:
    a = 2
    fallthrough
  case 4, 5:
    a = f(2)
    a = a+1
    fallthrough
  case 6, 7:
    a = f(3)
    a = a+1
  }
}`,
				expected: `func f(a:int) -> int
entry:
    t0 = mul_int a, 2
    return t0

func main()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = call f(a)
    z = var_int t1

switch_0_check_1:
    t2 = eq_bool z, 1
    branch t2, switch_0_case_1, switch_0_check_3

switch_0_check_3:
    t2 = eq_bool z, 2
    branch t2, switch_0_case_3, switch_0_check_4

switch_0_check_4:
    t2 = eq_bool z, 3
    branch t2, switch_0_case_3, switch_0_check_5

switch_0_check_5:
    t2 = eq_bool z, 4
    branch t2, switch_0_case_5, switch_0_check_6

switch_0_check_6:
    t2 = eq_bool z, 5
    branch t2, switch_0_case_5, switch_0_check_7

switch_0_check_7:
    t2 = eq_bool z, 6
    branch t2, switch_0_case_7, switch_0_check_8

switch_0_check_8:
    t2 = eq_bool z, 7
    branch t2, switch_0_case_7, switch_0_default

switch_0_case_1:
    jump switch_0_end

switch_0_default:
    t3 = convert_int 1
    a = t3
    jump switch_0_end

switch_0_case_3:
    a = 2
    jump switch_0_case_5

switch_0_case_5:
    t4 = call f(2)
    a = t4
    t5 = add_int a, 1
    a = t5
    jump switch_0_case_7

switch_0_case_7:
    t6 = call f(3)
    a = t6
    t7 = add_int a, 1
    a = t7
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func main() {
  a := int(0)

  switch a {
  default:
    a = int(1)
    fallthrough
  case 1:
    a = int(1)
  }

  a = int(2)
}`,
				expected: `func main()
entry:
    t0 = convert_int 0
    a = var_int t0

switch_0_check_2:
    t1 = eq_bool a, 1
    branch t1, switch_0_case_2, switch_0_default

switch_0_default:
    t2 = convert_int 1
    a = t2
    jump switch_0_case_2

switch_0_case_2:
    t3 = convert_int 1
    a = t3
    jump switch_0_end

switch_0_end:
    t4 = convert_int 2
    a = t4
    return

`,
			},
			{
				data: `package main

func main() {
  x := int(0)
  a := true
  switch x {
  case 1:
    if a {
      return
    } else {
      return
    }
  default:
    return
  }
}`,
				expected: `func main()
entry:
    t0 = convert_int 0
    x = var_int t0
    a = var_bool true

switch_0_check_1:
    t1 = eq_bool x, 1
    branch t1, switch_0_case_1, switch_0_default

switch_0_case_1:
    branch a, if_then_1, if_else_1

if_then_1:
    return

if_else_1:
    return

switch_0_default:
    return

`,
			},
			{
				data: `package main

func main() {
  x := int(0)
  a := int(1)
  switch x {
  default:
    return
  case 1:
    a = int(1)
  }
}`,
				expected: `func main()
entry:
    t0 = convert_int 0
    x = var_int t0
    t1 = convert_int 1
    a = var_int t1

switch_0_check_2:
    t2 = eq_bool x, 1
    branch t2, switch_0_case_2, switch_0_default

switch_0_default:
    return

switch_0_case_2:
    t3 = convert_int 1
    a = t3
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func main() {
  x := int(0)
  switch x {
  case 1:
    return
  case 2:
    return
  default:
    return
  }
}`,
				expected: `func main()
entry:
    t0 = convert_int 0
    x = var_int t0

switch_0_check_1:
    t1 = eq_bool x, 1
    branch t1, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t1 = eq_bool x, 2
    branch t1, switch_0_case_2, switch_0_default

switch_0_case_1:
    return

switch_0_case_2:
    return

switch_0_default:
    return

`,
			},
			{
				data: `package main

func main() {
  a := true
  x := int(0)
  if a {
    switch x {
    case 1:
      return
    default:
      return
    }
  } else {
    return
  }
}`,
				expected: `func main()
entry:
    a = var_bool true
    t0 = convert_int 0
    x = var_int t0
    branch a, if_then_0, if_else_0

if_then_0:

switch_1_check_1:
    t1 = eq_bool x, 1
    branch t1, switch_1_case_1, switch_1_default

switch_1_case_1:
    return

switch_1_default:
    return

if_else_0:
    return

`,
			},
			{
				data: `package main

func main() {
  a := true
  x := int(0)
  if a {
    switch x {
    case 1:
      return
    }
  } else {
    return
  }
  return
}`,
				expected: `func main()
entry:
    a = var_bool true
    t0 = convert_int 0
    x = var_int t0
    branch a, if_then_0, if_else_0

if_then_0:

switch_1_check_1:
    t1 = eq_bool x, 1
    branch t1, switch_1_case_1, switch_1_end

switch_1_case_1:
    return

switch_1_end:
    jump if_end_0

if_else_0:
    return

if_end_0:
    return

`,
			},
			{
				data: `package main

func main() {
  a := int(0)
  x := int(0)
  switch x {
  case 1:
    a = int(0)
    return
  default:
    a = int(2)
    return
  }
}`,
				expected: `func main()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = convert_int 0
    x = var_int t1

switch_0_check_1:
    t2 = eq_bool x, 1
    branch t2, switch_0_case_1, switch_0_default

switch_0_case_1:
    t3 = convert_int 0
    a = t3
    return

switch_0_default:
    t4 = convert_int 2
    a = t4
    return

`,
			},
			{
				data: `package main

func main() {
  a := int(0)
  x := int(0)
  switch x {
  case 1:
    return
  default:
    a = int(2)
  }
}`,
				expected: `func main()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = convert_int 0
    x = var_int t1

switch_0_check_1:
    t2 = eq_bool x, 1
    branch t2, switch_0_case_1, switch_0_default

switch_0_case_1:
    return

switch_0_default:
    t3 = convert_int 2
    a = t3
    jump switch_0_end

switch_0_end:
    return

`,
			},
			{
				data: `package main

func f(x int) int {
  switch x {
  case int(1):
    fallthrough

  case int(2):
    return int(2)

  default:
    return int(0)
  }
}`,
				expected: `func f(x:int) -> int
entry:

switch_0_check_1:
    t1 = convert_int 1
    t0 = eq_bool x, t1
    branch t0, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = convert_int 2
    t0 = eq_bool x, t2
    branch t0, switch_0_case_2, switch_0_default

switch_0_case_1:
    jump switch_0_case_2

switch_0_case_2:
    t3 = convert_int 2
    return t3

switch_0_default:
    t4 = convert_int 0
    return t4

`,
			},
			{
				data: `package main

func f(x int) int {
  switch x {
  case int(2):
    return int(2)

  case int(1):
    fallthrough

  default:
    return int(0)
  }
}`,
				expected: `func f(x:int) -> int
entry:

switch_0_check_1:
    t1 = convert_int 2
    t0 = eq_bool x, t1
    branch t0, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = convert_int 1
    t0 = eq_bool x, t2
    branch t0, switch_0_case_2, switch_0_default

switch_0_case_1:
    t3 = convert_int 2
    return t3

switch_0_case_2:
    jump switch_0_default

switch_0_default:
    t4 = convert_int 0
    return t4

`,
			},
			{
				data: `package main

func f(x int) {
  switch x {
    case int(0):
      a := int(1)

    case int(1):
      fallthrough

    case int(2):
      return

    default:
      return
  }
}`,
				expected: `func f(x:int)
entry:

switch_0_check_1:
    t1 = convert_int 0
    t0 = eq_bool x, t1
    branch t0, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = convert_int 1
    t0 = eq_bool x, t2
    branch t0, switch_0_case_2, switch_0_check_3

switch_0_check_3:
    t3 = convert_int 2
    t0 = eq_bool x, t3
    branch t0, switch_0_case_3, switch_0_default

switch_0_case_1:
    t4 = convert_int 1
    a = var_int t4
    jump switch_0_end

switch_0_case_2:
    jump switch_0_case_3

switch_0_case_3:
    return

switch_0_default:
    return

switch_0_end:
    return

`,
			},
			{
				data: `package main

func f(x int) {
  switch x {
    default:
      return

    case int(0):
      a := int(1)

    case int(1):
      fallthrough

    case int(2):
      return
  }
}`,
				expected: `func f(x:int)
entry:

switch_0_check_2:
    t1 = convert_int 0
    t0 = eq_bool x, t1
    branch t0, switch_0_case_2, switch_0_check_3

switch_0_check_3:
    t2 = convert_int 1
    t0 = eq_bool x, t2
    branch t0, switch_0_case_3, switch_0_check_4

switch_0_check_4:
    t3 = convert_int 2
    t0 = eq_bool x, t3
    branch t0, switch_0_case_4, switch_0_default

switch_0_default:
    return

switch_0_case_2:
    t4 = convert_int 1
    a = var_int t4
    jump switch_0_end

switch_0_case_3:
    jump switch_0_case_4

switch_0_case_4:
    return

switch_0_end:
    return

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())

			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("x4", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main
func test1() string {
  return "yes"
}

func test2() int {
  return int(0)
}

func f() {
  a, b := "no",int(1)
  a,_ = test1(),test2()
}`,
				expected: `func test1() -> string
entry:
    t0 = const_string "yes"
    return t0

func test2() -> int
entry:
    t0 = convert_int 0
    return t0

func f()
entry:
    t0 = const_string "no"
    t1 = var_string t0
    t2 = convert_int 1
    t3 = var_int t2
    a = var_string t1
    b = var_int t3
    t4 = call test1()
    t5 = t4
    t6 = call test2()
    t7 = t6
    a = t5
    return

`,
			},
			{
				data: `package main
func test1() string {
  return "yes"
}

func test2() int {
  return int(0)
}

func f() {
  a,b := test1(),test2()
}`,
				expected: `func test1() -> string
entry:
    t0 = const_string "yes"
    return t0

func test2() -> int
entry:
    t0 = convert_int 0
    return t0

func f()
entry:
    t0 = call test1()
    t1 = var_string t0
    t2 = call test2()
    t3 = var_int t2
    a = var_string t1
    b = var_int t3
    return

`,
			},
			{
				data: `package main
func test() (string, int) {
  return "yes", int(1)
}

func f() {
  a, b := test()
}`,
				expected: `func test() -> (string, int)
entry:
    t0 = const_string "yes"
    t1 = convert_int 1
    return t0, t1

func f()
entry:
    t0 = call test()
    a = extract t0, 0
    b = extract t0, 1
    return

`,
			},
			{
				data: `package main
func test() (string, int) {
  return "yes", int(1)
}

func f() {
  a, _ := test()
}`,
				expected: `func test() -> (string, int)
entry:
    t0 = const_string "yes"
    t1 = convert_int 1
    return t0, t1

func f()
entry:
    t0 = call test()
    a = extract t0, 0
    return

`,
			},
			{
				data: `package main
func test() int {
  return int(0)
}

func f() {
	_ := test()
}`,
				expected: `func test() -> int
entry:
    t0 = convert_int 0
    return t0

func f()
entry:
    t0 = call test()
    return

`,
			},
			{
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
	_,_ := test()
}`,
				expected: `func test() -> (int, int)
entry:
    t0 = convert_int 0
    t1 = convert_int 1
    return t0, t1

func f()
entry:
    t0 = call test()
    return

`,
			},
			{
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
	a,_ := test()
}`,
				expected: `func test() -> (int, int)
entry:
    t0 = convert_int 0
    t1 = convert_int 1
    return t0, t1

func f()
entry:
    t0 = call test()
    a = extract t0, 0
    return

`,
			},
			{
				data: `package main
func f() {
  a,b := int(0), int(1)
}`,
				expected: `func f()
entry:
    t0 = convert_int 0
    t1 = var_int t0
    t2 = convert_int 1
    t3 = var_int t2
    a = var_int t1
    b = var_int t3
    return

`,
			},
			{
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
  _,_ = test()
}`,
				expected: `func test() -> (int, int)
entry:
    t0 = convert_int 0
    t1 = convert_int 1
    return t0, t1

func f()
entry:
    t0 = call test()
    return

`,
			},
			{
				data: `package main
func test() (int, int) {
  return int(0), int(1)
}

func f() {
  a := int(0)
  a,_ = test()
}`,
				expected: `func test() -> (int, int)
entry:
    t0 = convert_int 0
    t1 = convert_int 1
    return t0, t1

func f()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = call test()
    a = extract t1, 0
    return

`,
			},
			{
				data: `package main
func f() {
  a,b,c := int(0),int(1),int(2)
  a,b = int(0), int(1)
}`,
				expected: `func f()
entry:
    t0 = convert_int 0
    t1 = var_int t0
    t2 = convert_int 1
    t3 = var_int t2
    t4 = convert_int 2
    t5 = var_int t4
    a = var_int t1
    b = var_int t3
    c = var_int t5
    t6 = convert_int 0
    t7 = t6
    t8 = convert_int 1
    t9 = t8
    a = t7
    b = t9
    return

`,
			},
			{
				data: `package main
func test1() string {
  return "yes"
}

func test2() int {
  return int(0)
}

func f() {
  a, b := "no",int(1)
  a,b = test1(),test2()
}`,
				expected: `func test1() -> string
entry:
    t0 = const_string "yes"
    return t0

func test2() -> int
entry:
    t0 = convert_int 0
    return t0

func f()
entry:
    t0 = const_string "no"
    t1 = var_string t0
    t2 = convert_int 1
    t3 = var_int t2
    a = var_string t1
    b = var_int t3
    t4 = call test1()
    t5 = t4
    t6 = call test2()
    t7 = t6
    a = t5
    b = t7
    return

`,
			},
			{
				data: `package main
func test1() (a string, b int) {
  return "yes", int(0)
}

func f() {
  a,b := test1()
}`,
				expected: `func test1() -> (a:string, b:int)
entry:
    t0 = const_string "yes"
    t1 = convert_int 0
    return t0, t1

func f()
entry:
    t0 = call test1()
    a = extract t0, 0
    b = extract t0, 1
    return

`,
			},
			{
				data: `package main
func test(a int) (b int, c int) {
  return int(0), int(1)
}

func f() {
  var a int = int(0)
  var b int = int(0)
  a,b = test(int(0))
}`,
				expected: `func test(a:int) -> (b:int, c:int)
entry:
    t0 = convert_int 0
    t1 = convert_int 1
    return t0, t1

func f()
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = convert_int 0
    b = var_int t1
    t2 = convert_int 0
    t3 = call test(t2)
    a = extract t3, 0
    b = extract t3, 1
    return

`,
			},
			{
				data: `package main
func main() {
  a, b := int(1), int(2)
  a, b = b, a
}`,
				expected: `func main()
entry:
    t0 = convert_int 1
    t1 = var_int t0
    t2 = convert_int 2
    t3 = var_int t2
    a = var_int t1
    b = var_int t3
    t4 = b
    t5 = a
    a = t4
    b = t5
    return

`,
			},
			{
				data: `package main
func test(a int) (b int, c int) {
  return int(0), int(1)
}

func f() {
  a,b := test(int(0))
  a, b = b, int(3)
}`,
				expected: `func test(a:int) -> (b:int, c:int)
entry:
    t0 = convert_int 0
    t1 = convert_int 1
    return t0, t1

func f()
entry:
    t0 = convert_int 0
    t1 = call test(t0)
    a = extract t1, 0
    b = extract t1, 1
    t2 = b
    t3 = convert_int 3
    t4 = t3
    a = t2
    b = t4
    return

`,
			},
			{
				data: `package main
func test(a int) (b int, c int) {
  return int(0), int(1)
}
func foo() int {
  return int(0)
}
func bar(a int) int {
  return a
}
func foo1(a int) int {
  return int(0)
}

func f() {
  a,b := test(int(0))
  a, b = foo(), bar(a)
  a, _ = b, foo1(a)
}`,
				expected: `func test(a:int) -> (b:int, c:int)
entry:
    t0 = convert_int 0
    t1 = convert_int 1
    return t0, t1

func foo() -> int
entry:
    t0 = convert_int 0
    return t0

func bar(a:int) -> int
entry:
    return a

func foo1(a:int) -> int
entry:
    t0 = convert_int 0
    return t0

func f()
entry:
    t0 = convert_int 0
    t1 = call test(t0)
    a = extract t1, 0
    b = extract t1, 1
    t2 = call foo()
    t3 = t2
    t4 = call bar(a)
    t5 = t4
    a = t3
    b = t5
    t6 = b
    t7 = call foo1(a)
    t8 = t7
    a = t6
    return

`,
			},
			{
				data: `package main
func test(a int) (b int, c int) {
  return int(0), int(1)
}

func f() {
  a,b := test(int(0))
  a, b = b, a
}`,
				expected: `func test(a:int) -> (b:int, c:int)
entry:
    t0 = convert_int 0
    t1 = convert_int 1
    return t0, t1

func f()
entry:
    t0 = convert_int 0
    t1 = call test(t0)
    a = extract t1, 0
    b = extract t1, 1
    t2 = b
    t3 = a
    a = t2
    b = t3
    return

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())

			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("x5", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main
func f() bool {
  for {
    break
  }
  return false
}`,
				expected: `func f() -> bool
entry:
    jump for_body_0

for_body_0:
    jump for_end_0

for_end_0:
    return false

`,
			},
			{
				data: `package main

func foo() {}

func x() {
  for {
    foo()
  }
}`,
				expected: `func foo()
entry:
    return

func x()
entry:
    jump for_body_0

for_body_0:
    call foo()
    jump for_body_0

`,
			},
			{
				data: `package main

func f(a int, b int) bool {
  for {
    if a == int(5) {
      continue
    } else if a > int(6) {
      break
    }
    return false
  }
  return false
}`,
				expected: `func f(a:int, b:int) -> bool
entry:
    jump for_body_0

for_body_0:
    t0 = convert_int 5
    t1 = eq_bool a, t0
    branch t1, if_then_1, if_else_1

if_then_1:
    jump for_body_0

if_else_1:
    t2 = convert_int 6
    t3 = gt_bool a, t2
    branch t3, if_then_2, if_end_2

if_then_2:
    jump for_end_0

if_end_2:
    jump if_end_1

if_end_1:
    return false

for_end_0:
    return false

`,
			},
			{
				data: `package main
func f(a int, b int) bool {
  for {
    if a == int(5) {
      continue
    } else if a > int(6) {
      continue
    }
  }
}`,
				expected: `func f(a:int, b:int) -> bool
entry:
    jump for_body_0

for_body_0:
    t0 = convert_int 5
    t1 = eq_bool a, t0
    branch t1, if_then_1, if_else_1

if_then_1:
    jump for_body_0

if_else_1:
    t2 = convert_int 6
    t3 = gt_bool a, t2
    branch t3, if_then_2, if_end_2

if_then_2:
    jump for_body_0

if_end_2:
    jump if_end_1

if_end_1:
    jump for_body_0

`,
			},
			{
				data: `package main

func f(a int, b int) bool {
  for {
    if a == int(5) {
      continue
    } else if a > int(6) {
      break
    }
    if a == int(3) {
      continue
    } else if a > int(4) {
      break
    }
  }
  return false
}`,
				expected: `func f(a:int, b:int) -> bool
entry:
    jump for_body_0

for_body_0:
    t0 = convert_int 5
    t1 = eq_bool a, t0
    branch t1, if_then_1, if_else_1

if_then_1:
    jump for_body_0

if_else_1:
    t2 = convert_int 6
    t3 = gt_bool a, t2
    branch t3, if_then_2, if_end_2

if_then_2:
    jump for_end_0

if_end_2:
    jump if_end_1

if_end_1:
    t4 = convert_int 3
    t5 = eq_bool a, t4
    branch t5, if_then_3, if_else_3

if_then_3:
    jump for_body_0

if_else_3:
    t6 = convert_int 4
    t7 = gt_bool a, t6
    branch t7, if_then_4, if_end_4

if_then_4:
    jump for_end_0

if_end_4:
    jump if_end_3

if_end_3:
    jump for_body_0

for_end_0:
    return false

`,
			},
			{
				data: `package main
func x(a int) (b int) {
  for {
    switch a {
      case int(1):
        b = a
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
      case 8:
    }
    break
  }
  return int(1)
}`,
				expected: `func x(a:int) -> (b:int)
entry:
    jump for_body_0

for_body_0:
    jump switch_1_check_1

switch_1_check_1:
    t1 = convert_int 1
    t0 = eq_bool a, t1
    branch t0, switch_1_case_1, switch_1_check_2

switch_1_check_2:
    t2 = convert_int 2
    t0 = eq_bool a, t2
    branch t0, switch_1_case_2, switch_1_check_3

switch_1_check_3:
    t3 = convert_int 3
    t0 = eq_bool a, t3
    branch t0, switch_1_case_3, switch_1_check_4

switch_1_check_4:
    t4 = convert_int 5
    t0 = eq_bool a, t4
    branch t0, switch_1_case_4, switch_1_check_5

switch_1_check_5:
    t0 = eq_bool a, 8
    branch t0, switch_1_case_5, switch_1_end

switch_1_case_1:
    b = a
    jump switch_1_end

switch_1_case_2:
    jump switch_1_case_3

switch_1_case_3:
    jump for_body_0

switch_1_case_4:
    return a

switch_1_case_5:
    jump switch_1_end

switch_1_end:
    jump for_end_0

for_end_0:
    t5 = convert_int 1
    return t5

`,
			},
			{
				data: `package main

func f(x int) int {
  switch x {
  case int(0):
    fallthrough

  case int(1):
    fallthrough

  case int(2):
    return int(2)

  default:
    return int(0)
  }
}`,
				expected: `func f(x:int) -> int
entry:

switch_0_check_1:
    t1 = convert_int 0
    t0 = eq_bool x, t1
    branch t0, switch_0_case_1, switch_0_check_2

switch_0_check_2:
    t2 = convert_int 1
    t0 = eq_bool x, t2
    branch t0, switch_0_case_2, switch_0_check_3

switch_0_check_3:
    t3 = convert_int 2
    t0 = eq_bool x, t3
    branch t0, switch_0_case_3, switch_0_default

switch_0_case_1:
    jump switch_0_case_2

switch_0_case_2:
    jump switch_0_case_3

switch_0_case_3:
    t4 = convert_int 2
    return t4

switch_0_default:
    t5 = convert_int 0
    return t5

`,
			},
			{
				data: `package main
func f() {
  for {
    return
  }
}`,
				expected: `func f()
entry:
    jump for_body_0

for_body_0:
    return

`,
			},
			{
				data: `package main
func f(a int, b int) bool {
  for a < b {
    return false
  }
  return false
}`,
				expected: `func f(a:int, b:int) -> bool
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    return false

for_end_0:
    return false

`,
			},
			{
				data: `package main

func f(a int, b int, x bool) {
  for a < b {
    if x {
      break
    }
  }
}`,
				expected: `func f(a:int, b:int, x:bool)
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    branch x, if_then_1, if_end_1

if_then_1:
    jump for_end_0

if_end_1:
    jump for_cond_0

for_end_0:
    return

`,
			},
			{
				data: `package main

func f(a int, b int) {
  for a < b {
    a +=1
  }
}`,
				expected: `func f(a:int, b:int)
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    a += 1
    jump for_cond_0

for_end_0:
    return

`,
			},
			{
				data: `package main
func f(a int, b int) bool {
  for a < b {
    if a == int(5) {
      continue
    }
    return false
  }
  return false
}`,
				expected: `func f(a:int, b:int) -> bool
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    t1 = convert_int 5
    t2 = eq_bool a, t1
    branch t2, if_then_1, if_end_1

if_then_1:
    jump for_cond_0

if_end_1:
    return false

for_end_0:
    return false

`,
			},
			{
				data: `package main
func f(a int, b int) bool {
  for a < b {
    if a == int(5) {
      continue
    } else if a > int(6) {
      break
    }
    return false
  }
  return false
}`,
				expected: `func f(a:int, b:int) -> bool
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    t1 = convert_int 5
    t2 = eq_bool a, t1
    branch t2, if_then_1, if_else_1

if_then_1:
    jump for_cond_0

if_else_1:
    t3 = convert_int 6
    t4 = gt_bool a, t3
    branch t4, if_then_2, if_end_2

if_then_2:
    jump for_end_0

if_end_2:
    jump if_end_1

if_end_1:
    return false

for_end_0:
    return false

`,
			},
			{
				data: `package main
func f(a int, b int) bool {
  for a < b {
    if a == int(5) {
      continue
    } else if a > int(6) {
      continue
    }
  }
  return false
}`,
				expected: `func f(a:int, b:int) -> bool
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    t1 = convert_int 5
    t2 = eq_bool a, t1
    branch t2, if_then_1, if_else_1

if_then_1:
    jump for_cond_0

if_else_1:
    t3 = convert_int 6
    t4 = gt_bool a, t3
    branch t4, if_then_2, if_end_2

if_then_2:
    jump for_cond_0

if_end_2:
    jump if_end_1

if_end_1:
    jump for_cond_0

for_end_0:
    return false

`,
			},
			{
				data: `package main
func f(a int, b int) {
  for a < b {
    a += int(1)
    break
  }
}`,
				expected: `func f(a:int, b:int)
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    t1 = convert_int 1
    a += t1
    jump for_end_0

for_end_0:
    return

`,
			},
			{
				data: `package main
func f(a int, b int, x bool) {
  for a < b {
    if x {
      a += int(1)
    }
    continue
  }
}`,
				expected: `func f(a:int, b:int, x:bool)
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    branch x, if_then_1, if_end_1

if_then_1:
    t1 = convert_int 1
    a += t1
    jump if_end_1

if_end_1:
    jump for_cond_0

for_end_0:
    return

`,
			},
			{
				data: `package main
func f(a int, b int, x bool) {
  for a < b {
    a += int(1)
    if x {
        return
    } else {
        return
    }
  }
}`,
				expected: `func f(a:int, b:int, x:bool)
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    t1 = convert_int 1
    a += t1
    branch x, if_then_1, if_else_1

if_then_1:
    return

if_else_1:
    return

for_end_0:
    return

`,
			},
			{
				data: `package main
func f(a int, b int, x bool) {
  for a < b {
     if x {
         break
     } else {
         break
     }
  }
}`,
				expected: `func f(a:int, b:int, x:bool)
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    branch x, if_then_1, if_else_1

if_then_1:
    jump for_end_0

if_else_1:
    jump for_end_0

for_end_0:
    return

`,
			},
			{
				data: `package main
func f(a int, b int) {
  for a < b {
    if a == int(5) {
      continue
    } else {
      continue
    }
  }
}`,
				expected: `func f(a:int, b:int)
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    t1 = convert_int 5
    t2 = eq_bool a, t1
    branch t2, if_then_1, if_else_1

if_then_1:
    jump for_cond_0

if_else_1:
    jump for_cond_0

for_end_0:
    return

`,
			},
			{
				data: `package main
func f(a int, b int, x bool) {
  for a < b {
     if x {
         break
     } else {
        return
     }
  }
}`,
				expected: `func f(a:int, b:int, x:bool)
entry:
    jump for_cond_0

for_cond_0:
    t0 = lt_bool a, b
    branch t0, for_body_0, for_end_0

for_body_0:
    branch x, if_then_1, if_else_1

if_then_1:
    jump for_end_0

if_else_1:
    return

for_end_0:
    return

`,
			},
			{
				data: `package main

type User struct {
  age int
}

func f(u User, active bool) int {
  for active {
    switch u.age {
    default:
      return int(0)
    case 1:
      return int(1)
    }
  }
  return int(2)
}`,
				expected: `type User struct {
  age int
}

func f(u:User, active:bool) -> int
entry:
    jump for_cond_0

for_cond_0:
    branch active, for_body_0, for_end_0

for_body_0:
    t0 = field_get u, age
    jump switch_1_check_2

switch_1_check_2:
    t1 = eq_bool t0, 1
    branch t1, switch_1_case_2, switch_1_default

switch_1_default:
    t2 = convert_int 0
    return t2

switch_1_case_2:
    t3 = convert_int 1
    return t3

for_end_0:
    t4 = convert_int 2
    return t4

`,
			},
			{
				data: `package main

func f(x int, active bool) int {
  for active {
    switch x {
    case 1:
      return x
    default:
      return int(2)
    }
  }

  return int(3)
}`,
				expected: `func f(x:int, active:bool) -> int
entry:
    jump for_cond_0

for_cond_0:
    branch active, for_body_0, for_end_0

for_body_0:
    jump switch_1_check_1

switch_1_check_1:
    t0 = eq_bool x, 1
    branch t0, switch_1_case_1, switch_1_default

switch_1_case_1:
    return x

switch_1_default:
    t1 = convert_int 2
    return t1

for_end_0:
    t2 = convert_int 3
    return t2

`,
			},
			{
				data: `package main
func x() int {
  for a := int(0);a<5;a+=1 {
    if a == int(2) {
      return a
    }
  }
  return int(1)
}`,
				expected: `func x() -> int
entry:
    t0 = convert_int 0
    a = var_int t0
    jump for_cond_0

for_cond_0:
    t1 = lt_bool a, 5
    branch t1, for_body_0, for_end_0

for_post_0:
    a += 1
    jump for_cond_0

for_body_0:
    t2 = convert_int 2
    t3 = eq_bool a, t2
    branch t3, if_then_1, if_end_1

if_then_1:
    return a

if_end_1:
    jump for_post_0

for_end_0:
    t4 = convert_int 1
    return t4

`,
			},
			{
				data: `package main
func x() (b int) {
  for a := int(0);a<10;a+=1 {
    switch a {
      case int(1):
        b = a
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
      case 8:
    }
  }
  return int(1)
}`,
				expected: `func x() -> (b:int)
entry:
    t0 = convert_int 0
    a = var_int t0
    jump for_cond_0

for_cond_0:
    t1 = lt_bool a, 10
    branch t1, for_body_0, for_end_0

for_post_0:
    a += 1
    jump for_cond_0

for_body_0:
    jump switch_1_check_1

switch_1_check_1:
    t3 = convert_int 1
    t2 = eq_bool a, t3
    branch t2, switch_1_case_1, switch_1_check_2

switch_1_check_2:
    t4 = convert_int 2
    t2 = eq_bool a, t4
    branch t2, switch_1_case_2, switch_1_check_3

switch_1_check_3:
    t5 = convert_int 3
    t2 = eq_bool a, t5
    branch t2, switch_1_case_3, switch_1_check_4

switch_1_check_4:
    t6 = convert_int 5
    t2 = eq_bool a, t6
    branch t2, switch_1_case_4, switch_1_check_5

switch_1_check_5:
    t2 = eq_bool a, 8
    branch t2, switch_1_case_5, switch_1_end

switch_1_case_1:
    b = a
    jump switch_1_end

switch_1_case_2:
    jump switch_1_case_3

switch_1_case_3:
    jump for_post_0

switch_1_case_4:
    return a

switch_1_case_5:
    jump switch_1_end

switch_1_end:
    jump for_post_0

for_end_0:
    t7 = convert_int 1
    return t7

`,
			},
			{
				data: `package main
func x() (b int) {
  for a := int(0);a<10;a+=1 {
    switch a {
      case int(1):
        b = a
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
      case 8:
    }

    switch a {
      case int(1):
        b = a
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
      case 8:
    }
  }
  return int(1)
}`,
				expected: `func x() -> (b:int)
entry:
    t0 = convert_int 0
    a = var_int t0
    jump for_cond_0

for_cond_0:
    t1 = lt_bool a, 10
    branch t1, for_body_0, for_end_0

for_post_0:
    a += 1
    jump for_cond_0

for_body_0:
    jump switch_1_check_1

switch_1_check_1:
    t3 = convert_int 1
    t2 = eq_bool a, t3
    branch t2, switch_1_case_1, switch_1_check_2

switch_1_check_2:
    t4 = convert_int 2
    t2 = eq_bool a, t4
    branch t2, switch_1_case_2, switch_1_check_3

switch_1_check_3:
    t5 = convert_int 3
    t2 = eq_bool a, t5
    branch t2, switch_1_case_3, switch_1_check_4

switch_1_check_4:
    t6 = convert_int 5
    t2 = eq_bool a, t6
    branch t2, switch_1_case_4, switch_1_check_5

switch_1_check_5:
    t2 = eq_bool a, 8
    branch t2, switch_1_case_5, switch_1_end

switch_1_case_1:
    b = a
    jump switch_1_end

switch_1_case_2:
    jump switch_1_case_3

switch_1_case_3:
    jump for_post_0

switch_1_case_4:
    return a

switch_1_case_5:
    jump switch_1_end

switch_1_end:
    jump switch_2_check_1

switch_2_check_1:
    t8 = convert_int 1
    t7 = eq_bool a, t8
    branch t7, switch_2_case_1, switch_2_check_2

switch_2_check_2:
    t9 = convert_int 2
    t7 = eq_bool a, t9
    branch t7, switch_2_case_2, switch_2_check_3

switch_2_check_3:
    t10 = convert_int 3
    t7 = eq_bool a, t10
    branch t7, switch_2_case_3, switch_2_check_4

switch_2_check_4:
    t11 = convert_int 5
    t7 = eq_bool a, t11
    branch t7, switch_2_case_4, switch_2_check_5

switch_2_check_5:
    t7 = eq_bool a, 8
    branch t7, switch_2_case_5, switch_2_end

switch_2_case_1:
    b = a
    jump switch_2_end

switch_2_case_2:
    jump switch_2_case_3

switch_2_case_3:
    jump for_post_0

switch_2_case_4:
    return a

switch_2_case_5:
    jump switch_2_end

switch_2_end:
    jump for_post_0

for_end_0:
    t12 = convert_int 1
    return t12

`,
			},
			{
				data: `package main

func x() {
  for a := int(0); a < int(10); a += int(1) {
    continue
  }
}`,
				expected: `func x()
entry:
    t0 = convert_int 0
    a = var_int t0
    jump for_cond_0

for_cond_0:
    t1 = convert_int 10
    t2 = lt_bool a, t1
    branch t2, for_body_0, for_end_0

for_post_0:
    t3 = convert_int 1
    a += t3
    jump for_cond_0

for_body_0:
    jump for_post_0

for_end_0:
    return

`,
			},
			{
				data: `package main

func x() {
  b := int(0)
  for a := int(0); a < int(10); a += int(1) {
    b += int(1)
    break
  }
}`,
				expected: `func x()
entry:
    t0 = convert_int 0
    b = var_int t0
    t1 = convert_int 0
    a = var_int t1
    jump for_cond_0

for_cond_0:
    t2 = convert_int 10
    t3 = lt_bool a, t2
    branch t3, for_body_0, for_end_0

for_post_0:
    t4 = convert_int 1
    a += t4
    jump for_cond_0

for_body_0:
    t5 = convert_int 1
    b += t5
    jump for_end_0

for_end_0:
    return

`,
			},
			{
				data: `package main

func x(y bool) {
  b := int(0)
  for a := int(0); a < int(10); a += int(1) {
    if y {
       b += int(1)
    }
    continue
  }
}`,
				expected: `func x(y:bool)
entry:
    t0 = convert_int 0
    b = var_int t0
    t1 = convert_int 0
    a = var_int t1
    jump for_cond_0

for_cond_0:
    t2 = convert_int 10
    t3 = lt_bool a, t2
    branch t3, for_body_0, for_end_0

for_post_0:
    t4 = convert_int 1
    a += t4
    jump for_cond_0

for_body_0:
    branch y, if_then_1, if_end_1

if_then_1:
    t5 = convert_int 1
    b += t5
    jump if_end_1

if_end_1:
    jump for_post_0

for_end_0:
    return

`,
			},
			{
				data: `package main
func x() (b int) {
  for a := int(0);a<10;a+=1 {
    switch a {
      case int(1):
        for {
          break
        }
      case int(2):
        fallthrough
      case int(3):
        continue
      case int(5):
        return a
      case 8:
    }
  }
  return int(1)
}`,
				expected: `func x() -> (b:int)
entry:
    t0 = convert_int 0
    a = var_int t0
    jump for_cond_0

for_cond_0:
    t1 = lt_bool a, 10
    branch t1, for_body_0, for_end_0

for_post_0:
    a += 1
    jump for_cond_0

for_body_0:
    jump switch_1_check_1

switch_1_check_1:
    t3 = convert_int 1
    t2 = eq_bool a, t3
    branch t2, switch_1_case_1, switch_1_check_2

switch_1_check_2:
    t4 = convert_int 2
    t2 = eq_bool a, t4
    branch t2, switch_1_case_2, switch_1_check_3

switch_1_check_3:
    t5 = convert_int 3
    t2 = eq_bool a, t5
    branch t2, switch_1_case_3, switch_1_check_4

switch_1_check_4:
    t6 = convert_int 5
    t2 = eq_bool a, t6
    branch t2, switch_1_case_4, switch_1_check_5

switch_1_check_5:
    t2 = eq_bool a, 8
    branch t2, switch_1_case_5, switch_1_end

switch_1_case_1:
    jump for_body_2

for_body_2:
    jump for_end_2

for_end_2:
    jump switch_1_end

switch_1_case_2:
    jump switch_1_case_3

switch_1_case_3:
    jump for_post_0

switch_1_case_4:
    return a

switch_1_case_5:
    jump switch_1_end

switch_1_end:
    jump for_post_0

for_end_0:
    t7 = convert_int 1
    return t7

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())
			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("dummy_single_value", func(t *testing.T) {
		require.Equal(t, "", singleValue([]ir.Value{}))
	})

	t.Run("x6", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main
func x(z int){
  a := int(10)
  for range int(5) {
    a++
  }
}`,
				expected: `func x(z:int)
entry:
    t0 = convert_int 10
    a = var_int t0
    t1 = convert_int 5
    t2 = t1
    t3 = var_int 0
    jump range_cond_0

range_cond_0:
    t4 = lt_int t3, t2
    branch t4, range_body_0, range_end_0

range_post_0:
    t3++
    jump range_cond_0

range_body_0:
    a++
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func x(z int){
  a := int(10)
  for range int(5) {
    a++
    break
  }
  a++
}`,
				expected: `func x(z:int)
entry:
    t0 = convert_int 10
    a = var_int t0
    t1 = convert_int 5
    t2 = t1
    t3 = var_int 0
    jump range_cond_0

range_cond_0:
    t4 = lt_int t3, t2
    branch t4, range_body_0, range_end_0

range_post_0:
    t3++
    jump range_cond_0

range_body_0:
    a++
    jump range_end_0

range_end_0:
    a++
    return

`,
			},
			{
				data: `package main

func x(z int){
  a := int(10)
  for range int(5) {
    a++
    return
  }
}`,
				expected: `func x(z:int)
entry:
    t0 = convert_int 10
    a = var_int t0
    t1 = convert_int 5
    t2 = t1
    t3 = var_int 0
    jump range_cond_0

range_cond_0:
    t4 = lt_int t3, t2
    branch t4, range_body_0, range_end_0

range_post_0:
    t3++
    jump range_cond_0

range_body_0:
    a++
    return

range_end_0:
    return

`,
			},
			{
				data: `package main

func x(){
  a := int(10)
  z := int(10)
  for range z {
    a++
    return
  }
}`,
				expected: `func x()
entry:
    t0 = convert_int 10
    a = var_int t0
    t1 = convert_int 10
    z = var_int t1
    t2 = z
    t3 = var_int 0
    jump range_cond_0

range_cond_0:
    t4 = lt_int t3, t2
    branch t4, range_body_0, range_end_0

range_post_0:
    t3++
    jump range_cond_0

range_body_0:
    a++
    return

range_end_0:
    return

`,
			},
			{
				data: `package main
func pprintln(s string){}

func x(arr []string){
  for k,v := range arr {
    pprintln(v)
  }
}`,
				expected: `func pprintln(s:string)
entry:
    return

func x(arr:[]string)
entry:
    t0 = arr
    t1 = var_int 0
    t2 = len t0
    jump range_cond_0

range_cond_0:
    t3 = lt_int t1, t2
    branch t3, range_body_0, range_end_0

range_post_0:
    t1++
    jump range_cond_0

range_body_0:
    k = t1
    v = index t0, t1
    call pprintln(v)
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main
func x(arr [5]int){
  a := int(10)
  for _,v := range arr {
    a = v
    break
  }
  a++
}`,
				expected: `func x(arr:[5]int)
entry:
    t0 = convert_int 10
    a = var_int t0
    t1 = arr
    t2 = var_int 0
    t3 = len t1
    jump range_cond_0

range_cond_0:
    t4 = lt_int t2, t3
    branch t4, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    v = index t1, t2
    a = v
    jump range_end_0

range_end_0:
    a++
    return

`,
			},
			{
				data: `package main
func x(arr []int){
  a := int(1)
  for k,_ := range arr {
    if k == int(0) {
      a = int(5)
    } else {
      a += int(5)
    }
  }
}`,
				expected: `func x(arr:[]int)
entry:
    t0 = convert_int 1
    a = var_int t0
    t1 = arr
    t2 = var_int 0
    t3 = len t1
    jump range_cond_0

range_cond_0:
    t4 = lt_int t2, t3
    branch t4, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    k = t2
    t5 = convert_int 0
    t6 = eq_bool k, t5
    branch t6, if_then_1, if_else_1

if_then_1:
    t7 = convert_int 5
    a = t7
    jump if_end_1

if_else_1:
    t8 = convert_int 5
    a += t8
    jump if_end_1

if_end_1:
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main
func pprintln(s string){}

func x(arr []string){
  a := int(0)
  for k,v := range arr {
    pprintln(v)
    if k == int(0) {
      a = int(5)
    } else {
      continue
    }
  }
}`,
				expected: `func pprintln(s:string)
entry:
    return

func x(arr:[]string)
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = arr
    t2 = var_int 0
    t3 = len t1
    jump range_cond_0

range_cond_0:
    t4 = lt_int t2, t3
    branch t4, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    k = t2
    v = index t1, t2
    call pprintln(v)
    t5 = convert_int 0
    t6 = eq_bool k, t5
    branch t6, if_then_1, if_else_1

if_then_1:
    t7 = convert_int 5
    a = t7
    jump if_end_1

if_else_1:
    jump range_post_0

if_end_1:
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

type Name string
func pprintln(s Name){}

func x(arr []Name){
  a := int(0)
  for k,v := range arr {
    pprintln(v)
    if k == int(0) {
      a = int(5)
    } else {
      continue
    }
  }
}`,
				expected: `type Name string
func pprintln(s:Name)
entry:
    return

func x(arr:[]Name)
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = arr
    t2 = var_int 0
    t3 = len t1
    jump range_cond_0

range_cond_0:
    t4 = lt_int t2, t3
    branch t4, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    k = t2
    v = index t1, t2
    call pprintln(v)
    t5 = convert_int 0
    t6 = eq_bool k, t5
    branch t6, if_then_1, if_else_1

if_then_1:
    t7 = convert_int 5
    a = t7
    jump if_end_1

if_else_1:
    jump range_post_0

if_end_1:
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func pprintln(s string){}

func x(arr [2]string){
  a := int(0)
  for k,v := range arr {
    pprintln(v)
    if k == int(0) {
      a = int(5)
    } else {
      continue
    }
  }
}`,
				expected: `func pprintln(s:string)
entry:
    return

func x(arr:[2]string)
entry:
    t0 = convert_int 0
    a = var_int t0
    t1 = arr
    t2 = var_int 0
    t3 = len t1
    jump range_cond_0

range_cond_0:
    t4 = lt_int t2, t3
    branch t4, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    k = t2
    v = index t1, t2
    call pprintln(v)
    t5 = convert_int 0
    t6 = eq_bool k, t5
    branch t6, if_then_1, if_else_1

if_then_1:
    t7 = convert_int 5
    a = t7
    jump if_end_1

if_else_1:
    jump range_post_0

if_end_1:
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func numbers() []int {
  return []int{1, 2, 3}
}

func f() {
  for _, v := range numbers() {
  }
}`,
				expected: `func numbers() -> []int
entry:
    return [1,2,3]

func f()
entry:
    t0 = call numbers()
    t1 = t0
    t2 = var_int 0
    t3 = len t1
    jump range_cond_0

range_cond_0:
    t4 = lt_int t2, t3
    branch t4, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    v = index t1, t2
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main
func x(z int){
  for i := range int(5) {
    z = i
  }
}`,
				expected: `func x(z:int)
entry:
    t0 = convert_int 5
    t1 = t0
    t2 = var_int 0
    jump range_cond_0

range_cond_0:
    t3 = lt_int t2, t1
    branch t3, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    i = t2
    z = i
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func pprintln(i int){}

func x(z int){
  for z = range int(5) {
    switch z {
      case 1:
        pprintln(z)
    }
  }
}`,
				expected: `func pprintln(i:int)
entry:
    return

func x(z:int)
entry:
    t0 = convert_int 5
    t1 = t0
    t2 = var_int 0
    jump range_cond_0

range_cond_0:
    t3 = lt_int t2, t1
    branch t3, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    z = t2
    jump switch_1_check_1

switch_1_check_1:
    t4 = eq_bool z, 1
    branch t4, switch_1_case_1, switch_1_end

switch_1_case_1:
    call pprintln(z)
    jump switch_1_end

switch_1_end:
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func xx() int {
  return int(5)
}

func pprintln(i int){}

func x(z int){
  for z = range xx() {
    switch z {
      case 1:
        pprintln(z)
    }
  }
}`,
				expected: `func xx() -> int
entry:
    t0 = convert_int 5
    return t0

func pprintln(i:int)
entry:
    return

func x(z:int)
entry:
    t0 = call xx()
    t1 = t0
    t2 = var_int 0
    jump range_cond_0

range_cond_0:
    t3 = lt_int t2, t1
    branch t3, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    z = t2
    jump switch_1_check_1

switch_1_check_1:
    t4 = eq_bool z, 1
    branch t4, switch_1_case_1, switch_1_end

switch_1_case_1:
    call pprintln(z)
    jump switch_1_end

switch_1_end:
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func f(n int) {
  for k := range n {
    n = int(0)
  }
}`,
				expected: `func f(n:int)
entry:
    t0 = n
    t1 = var_int 0
    jump range_cond_0

range_cond_0:
    t2 = lt_int t1, t0
    branch t2, range_body_0, range_end_0

range_post_0:
    t1++
    jump range_cond_0

range_body_0:
    k = t1
    t3 = convert_int 0
    n = t3
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func f(n int) {
  for k := range n + int(2) {
    n = int(0)
  }
}`,
				expected: `func f(n:int)
entry:
    t0 = convert_int 2
    t1 = add_int n, t0
    t2 = t1
    t3 = var_int 0
    jump range_cond_0

range_cond_0:
    t4 = lt_int t3, t2
    branch t4, range_body_0, range_end_0

range_post_0:
    t3++
    jump range_cond_0

range_body_0:
    k = t3
    t5 = convert_int 0
    n = t5
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func f(n int) {
  for k := range n {
    for l := range n + int(5) {
      n = int(0)
    }
    n = int(1)
  }
}`,
				expected: `func f(n:int)
entry:
    t0 = n
    t1 = var_int 0
    jump range_cond_0

range_cond_0:
    t2 = lt_int t1, t0
    branch t2, range_body_0, range_end_0

range_post_0:
    t1++
    jump range_cond_0

range_body_0:
    k = t1
    t3 = convert_int 5
    t4 = add_int n, t3
    t5 = t4
    t6 = var_int 0
    jump range_cond_1

range_cond_1:
    t7 = lt_int t6, t5
    branch t7, range_body_1, range_end_1

range_post_1:
    t6++
    jump range_cond_1

range_body_1:
    l = t6
    t8 = convert_int 0
    n = t8
    jump range_post_1

range_end_1:
    t9 = convert_int 1
    n = t9
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func f(n uint) {
  for k := range n {
    n = uint(0)
  }
}`,
				expected: `func f(n:uint)
entry:
    t0 = n
    t1 = var_uint 0
    jump range_cond_0

range_cond_0:
    t2 = lt_uint t1, t0
    branch t2, range_body_0, range_end_0

range_post_0:
    t1++
    jump range_cond_0

range_body_0:
    k = t1
    t3 = convert_uint 0
    n = t3
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

type Counter int

func pprintln(k Counter){}

func f(n Counter) {
  for k := range n {
    pprintln(k)
  }
}`,
				expected: `type Counter int
func pprintln(k:Counter)
entry:
    return

func f(n:Counter)
entry:
    t0 = n
    t1 = var_Counter 0
    jump range_cond_0

range_cond_0:
    t2 = lt_Counter t1, t0
    branch t2, range_body_0, range_end_0

range_post_0:
    t1++
    jump range_cond_0

range_body_0:
    k = t1
    call pprintln(k)
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

type Counter []int

func f(n Counter) {
  for k := range n {
  }
}`,
				expected: `type Counter []int
func f(n:Counter)
entry:
    t0 = n
    t1 = var_int 0
    t2 = len t0
    jump range_cond_0

range_cond_0:
    t3 = lt_int t1, t2
    branch t3, range_body_0, range_end_0

range_post_0:
    t1++
    jump range_cond_0

range_body_0:
    k = t1
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func pprintln(k string, v int){}
func f(m hashmap[string]int) {
  for k, v := range m {
    pprintln(k, v)
  }
}`,
				expected: `func pprintln(k:string, v:int)
entry:
    return

func f(m:hashmap[string]int)
entry:
    t0 = m
    t1 = map_iter t0
    jump range_cond_0

range_cond_0:
    t2 = iter_next t1
    branch t2, range_body_0, range_end_0

range_body_0:
    k = iter_key t1
    v = iter_value t1
    call pprintln(k, v)
    jump range_cond_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func pprintln(k string, v int){}
func f(m map[string]int) {
  for k, v := range m {
    pprintln(k, v)
  }
}`,
				expected: `func pprintln(k:string, v:int)
entry:
    return

func f(m:map[string]int)
entry:
    t0 = m
    t1 = map_iter t0
    jump range_cond_0

range_cond_0:
    t2 = iter_next t1
    branch t2, range_body_0, range_end_0

range_body_0:
    k = iter_key t1
    v = iter_value t1
    call pprintln(k, v)
    jump range_cond_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func pprintln(k string, v int){}
func f(m map[string]int) {
  for k, v := range m {
    continue
  }
}`,
				expected: `func pprintln(k:string, v:int)
entry:
    return

func f(m:map[string]int)
entry:
    t0 = m
    t1 = map_iter t0
    jump range_cond_0

range_cond_0:
    t2 = iter_next t1
    branch t2, range_body_0, range_end_0

range_body_0:
    k = iter_key t1
    v = iter_value t1
    jump range_cond_0

range_end_0:
    return

`,
			},
			{
				data: `package main

func pprintln(v int) {}
func f(m map[string]int) {
  for k, v := range m {
    switch v {
      case int(0):
        pprintln(v * v)
    }
    pprintln(v)
  }
}`,
				expected: `func pprintln(v:int)
entry:
    return

func f(m:map[string]int)
entry:
    t0 = m
    t1 = map_iter t0
    jump range_cond_0

range_cond_0:
    t2 = iter_next t1
    branch t2, range_body_0, range_end_0

range_body_0:
    k = iter_key t1
    v = iter_value t1
    jump switch_1_check_1

switch_1_check_1:
    t4 = convert_int 0
    t3 = eq_bool v, t4
    branch t3, switch_1_case_1, switch_1_end

switch_1_case_1:
    t5 = mul_int v, v
    call pprintln(t5)
    jump switch_1_end

switch_1_end:
    call pprintln(v)
    jump range_cond_0

range_end_0:
    return

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())
			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("dummy_expr_kind", func(t *testing.T) {
		var l *Lower
		kind, _, _ := l.exprTypeKind(&semantic.UntypedNilType{})
		require.Equal(t, exprKindInvalid, kind)
	})

	t.Run("x7", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main

type User struct {
	name string
	age  int
}

func f(u User) string {
	return u.name
}`,
				expected: `type User struct {
  name string
  age int
}

func f(u:User) -> string
entry:
    t0 = field_get u, name
    return t0

`,
			},
			{
				data: `package main

type Name string

type User struct {
  name Name
  age  int
}

func getName(u User) Name {
  return u.name
}`,
				expected: `type Name string
type User struct {
  name Name
  age int
}

func getName(u:User) -> Name
entry:
    t0 = field_get u, name
    return t0

`,
			},
			{
				data: `package main

type Name string

type User struct {
    value Name
}

func (u User) name() Name {
    return u.value
}

func getName(u User) Name {
    return u.name()
}`,
				expected: `type Name string
type User struct {
  value Name
}

func getName(u:User) -> Name
entry:
    t0 = method_get u, name
    t1 = call_method t0()
    return t1

func (u:User) name() -> Name
entry:
    t0 = field_get u, value
    return t0

`,
			},
			{
				data: `package main

type User struct {
    value int
}

func (u User) name(a int) int {
    return u.value + a
}

func getName(u User) int {
    return u.name(int(1))
}`,
				expected: `type User struct {
  value int
}

func getName(u:User) -> int
entry:
    t0 = method_get u, name
    t1 = convert_int 1
    t2 = call_method t0(t1)
    return t2

func (u:User) name(a:int) -> int
entry:
    t0 = field_get u, value
    t1 = add_int t0, a
    return t1

`,
			},
			{
				data: `package main

type User struct {
    value int
}

func (u User) name() int {
    return u.value * u.value
}

func getName(u User) int {
    return u.name()
}`,
				expected: `type User struct {
  value int
}

func getName(u:User) -> int
entry:
    t0 = method_get u, name
    t1 = call_method t0()
    return t1

func (u:User) name() -> int
entry:
    t0 = field_get u, value
    t1 = field_get u, value
    t2 = mul_int t0, t1
    return t2

`,
			},
			{
				data: `package main

type User struct {
    value int
}

func (u User) name() int {
    x := u.value
    return x
}

func getName(u User) int {
    return u.name()
}`,
				expected: `type User struct {
  value int
}

func getName(u:User) -> int
entry:
    t0 = method_get u, name
    t1 = call_method t0()
    return t1

func (u:User) name() -> int
entry:
    t0 = field_get u, value
    x = var_int t0
    return x

`,
			},
			{
				data: `package main

type Address struct {
    city string
}

type User struct {
    address Address
}

func f(u User) string {
    return u.address.city
}`,
				expected: `type Address struct {
  city string
}

type User struct {
  address Address
}

func f(u:User) -> string
entry:
    t0 = field_get u, address
    t1 = field_get t0, city
    return t1

`,
			},
			{
				data: `package main

type Address struct {
    city string
}

type User struct {
    address Address
}

func f(u User) string {
    return u.c()
}

func (u User) c() string {
    return u.address.city
}`,
				expected: `type Address struct {
  city string
}

type User struct {
  address Address
}

func f(u:User) -> string
entry:
    t0 = method_get u, c
    t1 = call_method t0()
    return t1

func (u:User) c() -> string
entry:
    t0 = field_get u, address
    t1 = field_get t0, city
    return t1

`,
			},
			{
				data: `package main

type Address struct {
    city string
}

type User struct {
    address Address
}

func f(u User) string {
    return u.address.getCity()
}

func (a Address) getCity() string {
    return a.city
}`,
				expected: `type Address struct {
  city string
}

type User struct {
  address Address
}

func f(u:User) -> string
entry:
    t0 = field_get u, address
    t1 = method_get t0, getCity
    t2 = call_method t1()
    return t2

func (a:Address) getCity() -> string
entry:
    t0 = field_get a, city
    return t0

`,
			},
			{
				data: `package main

type Address struct {
    city string
}

type User struct {
    address Address
}

func f(u User) string {
    u.address.city = "Paris"
    return u.address.city
}`,
				expected: `type Address struct {
  city string
}

type User struct {
  address Address
}

func f(u:User) -> string
entry:
    t0 = const_string "Paris"
    field_set u, address, city = t0
    t1 = field_get u, address
    t2 = field_get t1, city
    return t2

`,
			},
			{
				data: `package main

type User struct {
  numbers []int
}

func f(u User) {
  for _, v := range u.numbers {}
}`,
				expected: `type User struct {
  numbers []int
}

func f(u:User)
entry:
    t0 = field_get u, numbers
    t1 = t0
    t2 = var_int 0
    t3 = len t1
    jump range_cond_0

range_cond_0:
    t4 = lt_int t2, t3
    branch t4, range_body_0, range_end_0

range_post_0:
    t2++
    jump range_cond_0

range_body_0:
    v = index t1, t2
    jump range_post_0

range_end_0:
    return

`,
			},
			{
				data: `package main

type User struct {
  age int
}

func pprintln(age int) {}

func f(u User) {
  pprintln(u.age)
}`,
				expected: `type User struct {
  age int
}

func pprintln(age:int)
entry:
    return

func f(u:User)
entry:
    t0 = field_get u, age
    call pprintln(t0)
    return

`,
			},
			{
				data: `package main

type User struct {
  age int
}

func pprintln(age int) {}

func f(u User) {
  u.age = 1
  u.age++
  u.age--
  pprintln(u.age)
}`,
				expected: `type User struct {
  age int
}

func pprintln(age:int)
entry:
    return

func f(u:User)
entry:
    field_set u, age = 1
    field_set u, age += 1
    field_set u, age -= 1
    t0 = field_get u, age
    call pprintln(t0)
    return

`,
			},
			{
				data: `package main

type User struct {
  name string
  age int
}

func values() (string, int) {
  return "John", int(25)
}

func f(u User) User {
  u.name, u.age = values()
  return u
}`,
				expected: `type User struct {
  name string
  age int
}

func values() -> (string, int)
entry:
    t0 = const_string "John"
    t1 = convert_int 25
    return t0, t1

func f(u:User) -> User
entry:
    t0 = call values()
    t1 = extract t0, 0
    field_set u, name = t1
    t2 = extract t0, 1
    field_set u, age = t2
    return u

`,
			},
			{
				data: `package main
type Data struct {
  key   string
  value string
}

func f() (c Data, d Data, e string) {
  c.key, c.value = "a", "b"
  d.key, d.value, e = c.key, c.value, "z"
  return
}`,
				expected: `type Data struct {
  key string
  value string
}

func f() -> (c:Data, d:Data, e:string)
entry:
    t0 = const_string "a"
    t1 = t0
    t2 = const_string "b"
    t3 = t2
    field_set c, key = t1
    field_set c, value = t3
    t4 = field_get c, key
    t5 = t4
    t6 = field_get c, value
    t7 = t6
    t8 = const_string "z"
    t9 = t8
    field_set d, key = t5
    field_set d, value = t7
    e = t9
    return

`,
			},
			{
				data: `package main

type Point struct {
  x int
  y int
}

func f(p Point) Point {
  p.x, p.y = p.y, p.x
  return p
}`,
				expected: `type Point struct {
  x int
  y int
}

func f(p:Point) -> Point
entry:
    t0 = field_get p, y
    t1 = t0
    t2 = field_get p, x
    t3 = t2
    field_set p, x = t1
    field_set p, y = t3
    return p

`,
			},
			{
				data: `package main

type Point struct {
  x int
  y int
}

func f(p Point, a int) int {
  p.x, a = a, p.x
  return a
}`,
				expected: `type Point struct {
  x int
  y int
}

func f(p:Point, a:int) -> int
entry:
    t0 = a
    t1 = field_get p, x
    t2 = t1
    field_set p, x = t0
    a = t2
    return a

`,
			},
			{
				data: `package main

type User struct {
  numbers []int
}

func (u User) getNumbers() []int {
  return u.numbers
}

func f(u User) {
  for _, v := range u.getNumbers() {
  }
}`,
				expected: `type User struct {
  numbers []int
}

func f(u:User)
entry:
    t0 = method_get u, getNumbers
    t1 = call_method t0()
    t2 = t1
    t3 = var_int 0
    t4 = len t2
    jump range_cond_0

range_cond_0:
    t5 = lt_int t3, t4
    branch t5, range_body_0, range_end_0

range_post_0:
    t3++
    jump range_cond_0

range_body_0:
    v = index t2, t3
    jump range_post_0

range_end_0:
    return

func (u:User) getNumbers() -> []int
entry:
    t0 = field_get u, numbers
    return t0

`,
			},
			{
				data: `package main

type User struct {
  age int
}

func f(u User, active bool) {
  for active {
    switch u.age {
    case 1:
      return
    }
    return
  }
}`,
				expected: `type User struct {
  age int
}

func f(u:User, active:bool)
entry:
    jump for_cond_0

for_cond_0:
    branch active, for_body_0, for_end_0

for_body_0:
    t0 = field_get u, age
    jump switch_1_check_1

switch_1_check_1:
    t1 = eq_bool t0, 1
    branch t1, switch_1_case_1, switch_1_end

switch_1_case_1:
    return

switch_1_end:
    return

for_end_0:
    return

`,
			},
			{
				data: `package main

func f(x int, active bool) int {
  for active {
    switch x {
    case 1:
      for {
        break
      }
    default:
      return int(2)
    }
  }

  return int(3)
}`,
				expected: `func f(x:int, active:bool) -> int
entry:
    jump for_cond_0

for_cond_0:
    branch active, for_body_0, for_end_0

for_body_0:
    jump switch_1_check_1

switch_1_check_1:
    t0 = eq_bool x, 1
    branch t0, switch_1_case_1, switch_1_default

switch_1_case_1:
    jump for_body_2

for_body_2:
    jump for_end_2

for_end_2:
    jump switch_1_end

switch_1_default:
    t1 = convert_int 2
    return t1

switch_1_end:
    jump for_cond_0

for_end_0:
    t2 = convert_int 3
    return t2

`,
			},
			{
				data: `package main

type Counter struct {
  value int
}

type Data struct {
  counter Counter
}

func f(d Data) int {
  d.counter.value++
  d.counter.value--
  return d.counter.value
}`,
				expected: `type Counter struct {
  value int
}

type Data struct {
  counter Counter
}

func f(d:Data) -> int
entry:
    field_set d, counter, value += 1
    field_set d, counter, value -= 1
    t0 = field_get d, counter
    t1 = field_get t0, value
    return t1

`,
			},
			{
				data: `package main

type User struct {
  name string
  age int
}

func values() (string, int) {
  return "John", int(25)
}

func f(u User) User {
  _, u.age = values()
  return u
}`,
				expected: `type User struct {
  name string
  age int
}

func values() -> (string, int)
entry:
    t0 = const_string "John"
    t1 = convert_int 25
    return t0, t1

func f(u:User) -> User
entry:
    t0 = call values()
    t1 = extract t0, 1
    field_set u, age = t1
    return u

`,
			},
			{
				data: `package main

type Point struct {
  x int
  y int
}

func (p Point) values() (int, int) {
  return p.x, p.y
}

func f(p Point) Point {
  p.x, p.y = p.values()
  return p
}`,
				expected: `type Point struct {
  x int
  y int
}

func f(p:Point) -> Point
entry:
    t0 = method_get p, values
    t1 = call_method t0()
    t2 = extract t1, 0
    field_set p, x = t2
    t3 = extract t1, 1
    field_set p, y = t3
    return p

func (p:Point) values() -> (int, int)
entry:
    t0 = field_get p, x
    t1 = field_get p, y
    return t0, t1

`,
			},
			{
				data: `package main

type Point struct {
  x int
  y int
}

func (p Point) values() (int, int) {
  return p.y, p.x
}

func f(p Point) Point {
  p.x, p.y = p.values()
  return p
}`,
				expected: `type Point struct {
  x int
  y int
}

func f(p:Point) -> Point
entry:
    t0 = method_get p, values
    t1 = call_method t0()
    t2 = extract t1, 0
    field_set p, x = t2
    t3 = extract t1, 1
    field_set p, y = t3
    return p

func (p:Point) values() -> (int, int)
entry:
    t0 = field_get p, y
    t1 = field_get p, x
    return t0, t1

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())
			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("x8", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			// 			{
			// 				// interface as values postponed
			// 				data: `package main
			// type test interface {
			//   foo() string
			// }
			// func f(u test) string {
			//   return u.foo()
			// }`,
			// 				expected: `type test interface {
			//   foo() -> string
			// }

			// func f(u:test) -> string
			// entry:
			//     t0 = method_get u, foo
			//     t1 = call_method t0()
			//     return t1

			// `,
			// 			},
			{
				data: `package main
type A interface {
  X() (i int)
}

type XA struct{x int}
XA implements A

func (x XA) X() int {
  return int(0)
}`,
				expected: `type A interface {
  X() -> (i:int)
}

type XA struct {
  x int
}

XA implements A

func (x:XA) X() -> int
entry:
    t0 = convert_int 0
    return t0

`,
			},
			{
				data: `package main
type A interface {
  X(b int) (i int)
}

type XA struct{x int}
XA implements A

func (a XA) X(b int) int {
  return - b * a.x
}`,
				expected: `type A interface {
  X(b:int) -> (i:int)
}

type XA struct {
  x int
}

XA implements A

func (a:XA) X(b:int) -> int
entry:
    t0 = -b
    t1 = field_get a, x
    t2 = mul_int t0, t1
    return t2

`,
			},
			// 			{
			// 				// interface as values postponed
			// 				data: `package main

			// type Provider interface {
			//   getNumbers() []int
			// }

			// func f(p Provider) {
			//   for _, v := range p.getNumbers() {}
			// }`,
			// 				expected: `type Provider interface {
			//   getNumbers() -> []int
			// }

			// func f(p:Provider)
			// entry:
			//     t0 = method_get p, getNumbers
			//     t1 = call_method t0()
			//     t2 = t1
			//     t3 = var_int 0
			//     t4 = len t2
			//     jump range_cond_0

			// range_cond_0:
			//     t5 = lt_int t3, t4
			//     branch t5, range_body_0, range_end_0

			// range_post_0:
			//     t3++
			//     jump range_cond_0

			// range_body_0:
			//     v = index t2, t3
			//     jump range_post_0

			// range_end_0:

			// `,
			// 			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())
			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("x9", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main

type User struct {
  value int
}

func trace(message string) {}

func makeUser() (u User) {
  trace("receiver")
  u.value = int(10)
  return
}

func nextValue() int {
  trace("argument")
  return int(5)
}

func (u User) process(n int) int {
  trace("method")
  return u.value + n
}

func f() int {
  return makeUser().process(nextValue())
}`,
				expected: `type User struct {
  value int
}

func trace(message:string)
entry:
    return

func makeUser() -> (u:User)
entry:
    t0 = const_string "receiver"
    call trace(t0)
    t1 = convert_int 10
    field_set u, value = t1
    return

func nextValue() -> int
entry:
    t0 = const_string "argument"
    call trace(t0)
    t1 = convert_int 5
    return t1

func f() -> int
entry:
    t0 = call makeUser()
    t1 = method_get t0, process
    t2 = call nextValue()
    t3 = call_method t1(t2)
    return t3

func (u:User) process(n:int) -> int
entry:
    t0 = const_string "method"
    call trace(t0)
    t1 = field_get u, value
    t2 = add_int t1, n
    return t2

`,
			},
			{
				data: `package main

type User struct {
  value int
}

func trace(message string) {}

func makeUser(a int) (u User) {
  trace("receiver")
  u.value = a
  return
}

func nextValue(n int) int {
  trace("argument")
  return n + int(5)
}

func (u User) process(n int, m int) int {
  trace("method")
  return u.value + n * m
}

func f() int {
  return makeUser(int(1)).process(nextValue(int(2)), nextValue(int(3)))
}`,
				expected: `type User struct {
  value int
}

func trace(message:string)
entry:
    return

func makeUser(a:int) -> (u:User)
entry:
    t0 = const_string "receiver"
    call trace(t0)
    field_set u, value = a
    return

func nextValue(n:int) -> int
entry:
    t0 = const_string "argument"
    call trace(t0)
    t1 = convert_int 5
    t2 = add_int n, t1
    return t2

func f() -> int
entry:
    t0 = convert_int 1
    t1 = call makeUser(t0)
    t2 = method_get t1, process
    t3 = convert_int 2
    t4 = call nextValue(t3)
    t5 = convert_int 3
    t6 = call nextValue(t5)
    t7 = call_method t2(t4, t6)
    return t7

func (u:User) process(n:int, m:int) -> int
entry:
    t0 = const_string "method"
    call trace(t0)
    t1 = field_get u, value
    t2 = mul_int n, m
    t3 = add_int t1, t2
    return t3

`,
			},
			{
				data: `package main

type User struct {
  value int
}

func trace(message string) {}

func nextValue(n int) int {
  trace("argument")
  return n + int(5)
}

func (u User) process(n int, m int) int {
  trace("method")
  return u.value + n * m
}

func f(u User, v User) int {
  return u.process(
    v.process(int(2), int(3)),
    nextValue(int(4))
  )
}`,
				expected: `type User struct {
  value int
}

func trace(message:string)
entry:
    return

func nextValue(n:int) -> int
entry:
    t0 = const_string "argument"
    call trace(t0)
    t1 = convert_int 5
    t2 = add_int n, t1
    return t2

func f(u:User, v:User) -> int
entry:
    t0 = method_get u, process
    t1 = method_get v, process
    t2 = convert_int 2
    t3 = convert_int 3
    t4 = call_method t1(t2, t3)
    t5 = convert_int 4
    t6 = call nextValue(t5)
    t7 = call_method t0(t4, t6)
    return t7

func (u:User) process(n:int, m:int) -> int
entry:
    t0 = const_string "method"
    call trace(t0)
    t1 = field_get u, value
    t2 = mul_int n, m
    t3 = add_int t1, t2
    return t3

`,
			},
			{
				data: `package main

type Point struct {
  x int
  y int
}

func (p Point) values(n int) (int, int) {
  return p.x + n, p.y + n
}

func f(p Point) Point {
  p.x, p.y = p.values(int(5))
  return p
}`,
				expected: `type Point struct {
  x int
  y int
}

func f(p:Point) -> Point
entry:
    t0 = method_get p, values
    t1 = convert_int 5
    t2 = call_method t0(t1)
    t3 = extract t2, 0
    field_set p, x = t3
    t4 = extract t2, 1
    field_set p, y = t4
    return p

func (p:Point) values(n:int) -> (int, int)
entry:
    t0 = field_get p, x
    t1 = add_int t0, n
    t2 = field_get p, y
    t3 = add_int t2, n
    return t1, t3

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())
			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("x10", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main

type User struct {
  name string
  age int
}

func createUser() User {
  return User{
    name: "John",
    age: int(25)
  }
}`,
				expected: `type User struct {
  name string
  age int
}

func createUser() -> User
entry:
    t0 = struct_init User
    t1 = const_string "John"
    field_set t0, name = t1
    t2 = convert_int 25
    field_set t0, age = t2
    return t0

`,
			},
			{
				data: `package main

type User struct {
  name string
  age int = int(20)
}

func createUser() User {
  return User{
    name: "John"
  }
}`,
				expected: `type User struct {
  name string
  age int = int(20)
}

func createUser() -> User
entry:
    t0 = struct_init User
    t1 = const_string "John"
    field_set t0, name = t1
    t2 = convert_int 20
    field_set t0, age = t2
    return t0

`,
			},
			{
				data: `package main

type User struct {
  name string
  age int = int(20)
}

func createUser() User {
  return User{
    name: "John",
    age: int(35)
  }
}`,
				expected: `type User struct {
  name string
  age int = int(20)
}

func createUser() -> User
entry:
    t0 = struct_init User
    t1 = const_string "John"
    field_set t0, name = t1
    t2 = convert_int 35
    field_set t0, age = t2
    return t0

`,
			},
			{
				data: `package main

type Address struct {
  city string
}

type User struct {
  name string
  address Address
}

func f() string {
  u := User{
    name: "John",
    address: Address{
      city: "Paris"
    }
  }

  return u.address.city
}`,
				expected: `type Address struct {
  city string
}

type User struct {
  name string
  address Address
}

func f() -> string
entry:
    t0 = struct_init User
    t1 = const_string "John"
    field_set t0, name = t1
    t2 = struct_init Address
    t3 = const_string "Paris"
    field_set t2, city = t3
    field_set t0, address = t2
    u = var_User t0
    t4 = field_get u, address
    t5 = field_get t4, city
    return t5

`,
			},
			{
				data: `package main

type Point struct {
  x int
  y int
}

func nextValue(n int) int {
  return n + int(1)
}

func f() Point {
  return Point{
    y: nextValue(int(2)),
    x: nextValue(int(1))
  }
}`,
				expected: `type Point struct {
  x int
  y int
}

func nextValue(n:int) -> int
entry:
    t0 = convert_int 1
    t1 = add_int n, t0
    return t1

func f() -> Point
entry:
    t0 = struct_init Point
    t1 = convert_int 2
    t2 = call nextValue(t1)
    field_set t0, y = t2
    t3 = convert_int 1
    t4 = call nextValue(t3)
    field_set t0, x = t4
    return t0

`,
			},
			{
				data: `package main

type User struct {
  name string
}

func (u User) display() {}

func f(u User) int {
  u.display()
  return int(1)
}`,
				expected: `type User struct {
  name string
}

func f(u:User) -> int
entry:
    t0 = method_get u, display
    call_method t0()
    t1 = convert_int 1
    return t1

func (u:User) display()
entry:
    return

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())
			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("x11", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main

func main() {
  println("Hello World")
}`,
				expected: `func main()
entry:
    t0 = const_string "Hello World"
    call println(t0)
    return

`,
			},
			{
				data: `package main

func main() {}`,
				expected: `func main()
entry:
    return

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())
			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})

	t.Run("x12", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main

const hw string = "Hello World"

func main() {
  const he string = "Hello Earth"
  println(hw)
  println(he)
}`,
				expected: `func main()
entry:
    t0 = const_string "Hello World"
    hw = const_string t0
    t1 = const_string "Hello Earth"
    he = const_string t1
    call println(hw)
    call println(he)
    return

`,
			},
		}

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())
			var l *Lower
			if i == 0 {
				l = NewLower(true)
			} else {
				l = NewLower(false)
			}
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			assert.Equal(t, tc.expected, dump(lir), i)
		}
	})
}
