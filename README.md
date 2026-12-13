# go-analyzer-no-grouped-parameters

A Go analyzer that reports names sharing one written type in a type parameter list, a parameter list or a result list, and fixes every report by writing the type after each name: `a, b int` becomes `a int, b int`.

## Why

In `func F[K comparable, V, R any](a, b int)`, a reader has to find the end of each group to learn a name's type, and can attach `V` to `comparable` at a glance. Changing a group's type changes every name in it, which an edit meant for one name does without a word. Written out, `func F[K comparable, V any, R any](a int, b int)`, each name's type stands beside it, an edit to one name touches only its own text, and a search for `R any` or `b int` finds the declaration.

## What it reports

A field that declares two or more names with one type, in:

- the type parameters, parameters and results of a function declaration, a method, a function literal and a function type;
- the parameters and results of an interface's methods;
- the type parameters of a generic type declaration.

These pass:

- each name with its own type, `a int, b int`;
- unnamed parameters, `func(int, int)`;
- struct fields, `X, Y int`, which this analyzer doesn't read;
- a generic type's receiver, `func (p Pair[A, B]) Swap()`, which writes no types;
- a generated file, one with a `// Code generated … DO NOT EDIT.` line, which its generator writes.

## It fixes every report

Every report carries one fix, and the tests check that they do: the fix inserts the group's type after each name but the last. It changes how the code is written, never what it means, and keeps a comment between the names where it was, so `a /* first */, b int` becomes `a int /* first */, b int`. So it can run with its fixes applied on every edit, reporting nothing, and a project's check, run without them, reports only code that reached the project some other way.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-grouped-parameters/cmd/go-analyzer-no-grouped-parameters
go tool go-analyzer-no-grouped-parameters ./...       # report
go tool go-analyzer-no-grouped-parameters -fix ./...  # fix in place
```

- **The pattern `./...`** reads the module's own packages.
- **Test files** are read too. Add `-test=false` to leave them out.

Without `-fix` it exits with status 3 when it reports anything. With `-fix` it writes the fixes and exits 0, unless the package doesn't load or a fix can't be applied.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
