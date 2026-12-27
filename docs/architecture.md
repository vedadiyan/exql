# Architecture

| Package | Task |
|---|---|
| `exql` | parses and evaluates expressions, and provides the default context |
| `lang` | grammar, tokens and evaluation |
| `lib` | conversions and errors for the libraries |
| `lib/*` | one package for each library |

`lang/lang.y` contains the grammar, from which goyacc generates `lang/lang.go`. `lang/lex.go` splits the text into tokens. The parser creates a tree of nodes, and each node evaluates itself with a `Context`, which provides variables and functions.

A library is a `Context` that is stored as a variable. So `string.upper(x)` calls the function `upper` of the context in the variable `string`.

The tree is not changed by an evaluation, so it can be used by several goroutines at the same time.

## Adding a function

1. Add a function that returns the name and the implementation to the package of the library, and list it at the end of the file.
2. Return values of `lang`, not of Go, and an error for arguments that cannot be used. `TestLibrariesDoNotPanic` checks the latter.
3. Describe it in the README of the library.
