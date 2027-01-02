package cgen

import (
	"bytes"
	"errors"
	"testing"

	"github.com/orilang/gori/ir"
	"github.com/orilang/gori/lexer"
	"github.com/orilang/gori/lower"
	"github.com/orilang/gori/parser"
	"github.com/orilang/gori/semantic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCgen_Cgen(t *testing.T) {
	t.Run("x1", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main

func main() {
  println("Hello World")
}`,
				expected: `#include <stdio.h>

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

	const ori_string t0 = {
		.data = t0_data,
		.len = sizeof(t0_data) - 1
	};


	ori_println(t0);
	return;
}

int main(void) {
	ori_main();
	return 0;
}

`,
			},
			{
				data: `package main

func main() {
  println("Hello World")
  println("Hello Earth")
}`,
				expected: `#include <stdio.h>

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

	const ori_string t0 = {
		.data = t0_data,
		.len = sizeof(t0_data) - 1
	};


	ori_println(t0);
	static const unsigned char t1_data[] = "Hello Earth";

	const ori_string t1 = {
		.data = t1_data,
		.len = sizeof(t1_data) - 1
	};


	ori_println(t1);
	return;
}

int main(void) {
	ori_main();
	return 0;
}

`,
			},
			{
				data: `package main

func main() {}`,
				expected: `static void ori_main(void) {
	return;
}

int main(void) {
	ori_main();
	return 0;
}

`,
			},
			{
				data: `package main

func main() {
  const s string = "Hello World"
  println(s)
  println(s)
}`,
				expected: `#include <stdio.h>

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

	const ori_string t0 = {
		.data = t0_data,
		.len = sizeof(t0_data) - 1
	};


	const ori_string s = t0;
	ori_println(s);
	ori_println(s);
	return;
}

int main(void) {
	ori_main();
	return 0;
}

`,
			},
			{
				data: `package main

func main() {
  a := "Hello World"
  b := a
  a = "Hello Earth"

  println(a)
  println(b)
}`,
				expected: `#include <stdio.h>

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

	const ori_string t0 = {
		.data = t0_data,
		.len = sizeof(t0_data) - 1
	};


	ori_string a = t0;

	ori_string b = a;

	static const unsigned char t1_data[] = "Hello Earth";

	const ori_string t1 = {
		.data = t1_data,
		.len = sizeof(t1_data) - 1
	};


	a = t1;

	ori_println(a);
	ori_println(b);
	return;
}

int main(void) {
	ori_main();
	return 0;
}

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

			l := lower.NewLower(false)
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			output, cgdiagnostics := Emit(lir)
			require.Equal(t, false, cgdiagnostics.HasErrors())

			assert.Equal(t, tc.expected, output, i)
		}
	})

	t.Run("dummy_emit_error", func(t *testing.T) {
		c := &cgen{
			headers:     &bytes.Buffer{},
			types:       &bytes.Buffer{},
			builtins:    &bytes.Buffer{},
			functions:   &bytes.Buffer{},
			cHeaderSeen: make(map[string]bool),
			typeSeen:    make(map[string]bool),
			funcSeen:    make(map[string]bool),
		}

		c.errors = append(c.errors, Diagnostic{Err: errors.New("error")})
		c.emit(ir.Program{})
		require.Equal(t, 1, len(c.errors))
	})

	t.Run("dummy_genHeader_error", func(t *testing.T) {
		c := &cgen{
			cHeaderSeen: make(map[string]bool),
		}
		c.cHeaderSeen["dummy"] = true
		c.genHeader()
		require.Equal(t, 1, len(c.errors))
	})

	t.Run("dummy_functions_error", func(t *testing.T) {
		c := &cgen{}
		c.genFuncs(nil)
	})

	t.Run("dummy_functions_genOrimain", func(t *testing.T) {
		c := &cgen{
			functions: &bytes.Buffer{},
		}
		c.genOriMain(nil)
	})

	t.Run("dummy_functions_blocks", func(t *testing.T) {
		c := &cgen{
			functions: &bytes.Buffer{},
		}
		c.blocks(nil, 1)
	})

	t.Run("dummy_instructions_error", func(t *testing.T) {
		c := &cgen{
			functions: &bytes.Buffer{},
		}
		c.instructions([]ir.Instruction{&ir.Dummy{}}, 1)
	})

	t.Run("x2", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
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
				expected: `#include <stdio.h>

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

	const ori_string t0 = {
		.data = t0_data,
		.len = sizeof(t0_data) - 1
	};


	ori_string a = t0;

	ori_string b = a;

	static const unsigned char t1_data[] = "Hello Earth";

	const ori_string t1 = {
		.data = t1_data,
		.len = sizeof(t1_data) - 1
	};


	a = t1;

	ori_println(a);
	ori_println(b);
	return;
}

int main(void) {
	ori_main();
	return 0;
}

`,
			},
			{
				data: `package main

func main() {
  var a string = "Hello World"
  b := a
  a = "Hello Earth"

  println(a)
  println(b)
}`,
				expected: `#include <stdio.h>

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

	const ori_string t0 = {
		.data = t0_data,
		.len = sizeof(t0_data) - 1
	};


	ori_string a = t0;

	ori_string b = a;

	static const unsigned char t1_data[] = "Hello Earth";

	const ori_string t1 = {
		.data = t1_data,
		.len = sizeof(t1_data) - 1
	};


	a = t1;

	ori_println(a);
	ori_println(b);
	return;
}

int main(void) {
	ori_main();
	return 0;
}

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

			l := lower.NewLower(false)
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			output, cgdiagnostics := Emit(lir)
			require.Equal(t, false, cgdiagnostics.HasErrors())

			assert.Equal(t, tc.expected, output, i)
		}
	})

	t.Run("x3", func(t *testing.T) {
		tests := []struct {
			data     string
			expected string
		}{
			{
				data: `package main

func main() {
  a := true
  b := a
  a = false
  b = true
	const c bool = true
}`,
				expected: `#include <stdbool.h>

static void ori_main(void) {
	bool a = true;

	bool b = a;

	a = false;

	b = true;

	const bool c = true;
	return;
}

int main(void) {
	ori_main();
	return 0;
}

`,
			},
			{
				data: `package main

func main() {
  var a int = int(8)
  a = int(10)

  const b int32 = int32(32)

  var c int64 = int64(64)
  c += int64(128)
}`,
				expected: `#include <stdint.h>

static void ori_main(void) {
	int t0 = 8;
	int a = t0;
	int t1 = 10;
	a = t1;
	int32_t t2 = 32;
	const int32_t b = t2;
	int64_t t3 = INT64_C(64);
	int64_t c = t3;
	int64_t t4 = INT64_C(128);
	c += t4;
	return;
}

int main(void) {
	ori_main();
	return 0;
}

`,
			},
			{
				data: `package main

func main() {
  var a uint = uint(8)
  a = uint(10)

  const b uint32 = uint32(32)

  var c uint64 = uint64(64)
  c += uint64(128)
}`,
				expected: `#include <stdint.h>

static void ori_main(void) {
	unsigned int t0 = 8;
	unsigned int a = t0;
	unsigned int t1 = 10;
	a = t1;
	uint32_t t2 = 32;
	const uint32_t b = t2;
	uint64_t t3 = UINT64_C(64);
	uint64_t c = t3;
	uint64_t t4 = UINT64_C(128);
	c += t4;
	return;
}

int main(void) {
	ori_main();
	return 0;
}

`,
			},
			{
				data: `package main

func main() {
  const a uint64 = uint64(32)

  var b uint64 = uint64(64)
  b += uint64(128)

  var c uint64 = uint64(18446744073709551615)
}`,
				expected: `#include <stdint.h>

static void ori_main(void) {
	uint64_t t0 = UINT64_C(32);
	const uint64_t a = t0;
	uint64_t t1 = UINT64_C(64);
	uint64_t b = t1;
	uint64_t t2 = UINT64_C(128);
	b += t2;
	uint64_t t3 = UINT64_C(18446744073709551615);
	uint64_t c = t3;
	return;
}

int main(void) {
	ori_main();
	return 0;
}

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

			l := lower.NewLower(false)
			lir, ldiagnostics := l.Lower(spr)
			require.Equal(t, false, ldiagnostics.HasErrors())

			output, cgdiagnostics := Emit(lir)
			require.Equal(t, false, cgdiagnostics.HasErrors())

			assert.Equal(t, tc.expected, output, i)
		}
	})
}
