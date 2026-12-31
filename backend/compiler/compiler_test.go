package compiler

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/orilang/gori/backend/cgen"
	"github.com/orilang/gori/lexer"
	"github.com/orilang/gori/lower"
	"github.com/orilang/gori/parser"
	"github.com/orilang/gori/semantic"
	"github.com/stretchr/testify/require"
)

func TestCompiler_Build(t *testing.T) {
	t.Run("x1", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main

func main() {
  println("Hello World")
}`,
			},
			{
				data: `package main

func main() {
  println("Hello World")
  println("Hello Earth")
}`,
			},
			{
				data: `package main

func main() {}`,
			},
			{
				data: `package main

func main() {
  const s string = "Hello World"
  println(s)
  println(s)
}`,
			},
		}

		filename := "main.ori"
		cfilename := "main.c"
		defer func() {
			_ = os.Remove(filepath.Join(".build", filename))
			_ = os.Remove(filepath.Join(".build", cfilename))
		}()

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())

			l := lower.NewLower(false)
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			output, cgdiagnostics := cgen.Emit(lir)
			require.Equal(t, false, cgdiagnostics.HasErrors())

			crdiagnostics := Build(filename, output)
			// if crdiagnostics.HasErrors() {
			// 	fmt.Println("ERROR", crdiagnostics[0].Err.Error())
			// }
			require.Equal(t, tc.err, crdiagnostics.HasErrors(), i)
		}
	})

	t.Run("dummy_build_error", func(t *testing.T) {
		c := &compiler{
			buildDir: ".build",
		}
		c.writeFile = func(name string, data []byte, perm os.FileMode) error {
			return errors.New("error")
		}

		c.errors = append(c.errors, Diagnostic{Err: errors.New("error")})
		c.build("main.ori", "")
		require.Equal(t, 2, len(c.errors))
	})

	t.Run("dummy_build_exec_error", func(t *testing.T) {
		c := &compiler{
			buildDir:  ".build",
			writeFile: os.WriteFile,
		}

		filename := "dummy_build_exec_error.ori"
		cfilename := "dummy_build_exec_error.c"
		defer func() {
			_ = os.Remove(filepath.Join(".build", filename))
			_ = os.Remove(filepath.Join(".build", cfilename))
		}()

		data := `#include <stdio.h>

typedef struct {
	const unsigned char *data;
	size_t len;
} ori_string;

static void ori_println(ori_string s) {
	fwrite(s.data, 1, s.len, stdout);
	fputc('\n', stdout);
}

static void ori_main(void) {
	static const unsigned char t0_data[] = "Hello World";

	static const unsigned char s_data[] = t0;

	const ori_string s = {
		.data = s_data,
		.len = sizeof(s_data) - 1
	};

	ori_println(s);
	ori_println(s);
	return;
}

int main(void) {
	ori_main();
	return 0;
}`
		c.build(filename, data)
		require.Equal(t, 1, len(c.errors))
	})

	t.Run("x2", func(t *testing.T) {
		tests := []struct {
			data string
			err  bool
		}{
			{
				data: `package main

func main() {
  a := "Hello World"
  b := a
  a = "Hello Earth"

  println(a)
  println(b)
}`,
			},
		}

		filename := "main.ori"
		cfilename := "main.c"
		defer func() {
			_ = os.Remove(filepath.Join(".build", filename))
			_ = os.Remove(filepath.Join(".build", cfilename))
		}()

		for i, tc := range tests {
			lex, err := lexer.NewLexer(lexer.Config{StringOnly: true})
			require.NoError(t, err)
			parser := parser.New(lex.FetchTokensFromString(tc.data))
			pr := parser.ParseFile()
			require.Equal(t, 0, len(parser.Errors))
			check := semantic.NewChecker()

			spr, diagnostics := check.Check(pr)
			require.Equal(t, false, diagnostics.HasErrors())

			l := lower.NewLower(false)
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			output, cgdiagnostics := cgen.Emit(lir)
			require.Equal(t, false, cgdiagnostics.HasErrors())

			crdiagnostics := Build(filename, output)
			// if crdiagnostics.HasErrors() {
			// 	fmt.Println("ERROR", crdiagnostics[0].Err.Error())
			// }
			require.Equal(t, tc.err, crdiagnostics.HasErrors(), i)
		}
	})
}
