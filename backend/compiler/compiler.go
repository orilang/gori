package compiler

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Build builds the provided source code and returns diagnostics if any
func Build(filename, codegen string) Diagnostics {
	c := &compiler{
		buildDir:  ".build",
		writeFile: os.WriteFile,
	}

	return c.build(filename, codegen)
}

// build builds the provided source code and returns diagnostics if any.
// It's a local call for Build func.
func (c *compiler) build(filename, codegen string) Diagnostics {
	cwd, _ := os.Getwd()
	filename = strings.TrimSuffix(filename, ".ori")
	cfilename := filename + ".c"
	cfile := filepath.Join(cwd, c.buildDir, cfilename)
	outputFile := filepath.Join(cwd, c.buildDir, filename)

	if err := c.writeFile(cfile, []byte(codegen), 0644); err != nil {
		c.errors = append(c.errors, Diagnostic{Err: err})
		return c.errors
	}

	// Clang LLVM compiler is used to compile the file
	// Source [here](https://clang.llvm.org/docs/UsersManual.html)
	// We used C standard version 17 from 2018
	// Source [here](https://en.wikipedia.org/wiki/C17_(C_standard_revision))
	// Use version 21+ ex: cc -dumpversion will output 21.0.0
	// Diagnostic flags -W meaning [here](https://clang.llvm.org/docs/DiagnosticsReference.html)

	// normal build.  : cc -std=c17 -Wall -Wextra -Werror -pedantic-errors -O0 -o HelloWorld HelloWorld.c
	// optimized build: cc -std=c17 -Wall -Wextra -Werror -pedantic-errors -O2 -o HelloWorld HelloWorld.c
	args := []string{
		"-std=c17",
		"-Wall",            // Turns on almost all warnings like unused/uninitialized vars
		"-Wextra",          // Turns on extra checks (goes with -Wall) like unused params
		"-Werror",          // Turn warnings into errors
		"-pedantic-errors", // Error on language extensions
		"-O0",              // Normal build
		"-o",               // Output file
		outputFile,         // output file
		cfile,              // source file
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "cc", args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		ferr := fmt.Errorf("%s output %s", err, output)
		c.errors = append(c.errors, Diagnostic{Err: ferr})
		return c.errors
	}

	return c.errors
}

// HasErrors returns true when errors found
func (d Diagnostics) HasErrors() bool {
	return len(d) > 0
}
