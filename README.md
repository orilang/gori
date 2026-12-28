# gori

Gori is `Ori`:
- lexer
- parser
- type checker for semantic analysis
- high-level intermediate representation (HIR)
- lower-level intermediate representation (LIR)
- cgen to generate C code
- build to compile the generated C code.

On this December 28th 2026 at 2:26pm Paris time (UTC +1), marks the 1st successful build and execution:
```
go run main.go build -f ../tmp/compiler/HelloWorld.ori
No errors found
```

```
ls -lrta
total 88
drwxr-xr-x  31 REDACTED  staff    992 28 déc.  11:29 ..
-rw-r--r--   1 REDACTED  staff     72 28 déc.  11:29 .gitignore
-rw-r--r--   1 REDACTED  staff    430 28 déc.  14:26 HelloWorld.c
drwxr-xr-x   5 REDACTED  staff    160 28 déc.  14:26 .
-rwxr-xr-x   1 REDACTED  staff  33608 28 déc.  14:26 HelloWorld
```

```
./HelloWorld
Hello World
```

This is a HUGE milestone done with careful design and handwritten!

