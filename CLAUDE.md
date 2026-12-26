# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`oak` is a Go CLI (modeled on the `go` tool) that compiles and runs Java exercise solutions and their JUnit tests for in-house Java training courses. It shells out to `javac`/`java`; it is not a general Java build tool. Subcommands: `run`, `test`, `doc`, `version`, `help`.

## Commands

- Build: `go build -o bin/oak`
- Go unit tests (`util_test.go`, `doc_test.go`): `go test ./...` — single test: `go test -run TestName .`
- Full integration suite: `./all.bash` — sets `OAK_HOME=$PWD` (only so the test scripts can find `$OAK_HOME/bin/oak`), rebuilds `bin/oak`, then runs `tests/<dir>/run.bash` for each directory listed in the script. Requires a JDK on `PATH`.
- Single integration test: build first, then `export OAK_HOME=$PWD; cd tests/issues/076 && ./run.bash`
- New integration test cases must be added by hand to the directory list in `all.bash`. Several cases are JavaFX apps (e.g. `bugfixes/002`, `issues/047`, `issues/066`–`076`), so the full suite needs `PATH_TO_FX` pointing at a JavaFX SDK that matches the JDK (JavaFX 27 for JDK 27); they open windows while running.

Useful global flags (parsed before the subcommand, e.g. `oak -d test`): `-d` debug output (and `exit()` panics instead of exiting, giving a stack trace), `-l` keep the temp bin dir, `-temp` temp dir, `-p N` enable Java preview features for release N, `-trace`/profiling flags in `trace.go`/`profile.go`.

## Test-First Development

Test-first development is mandatory for all behavioral changes.

- Write tests before implementing the behavior.
- Verify that the tests fail for the expected reason (RED).
- A compile error is not RED: if a test calls a function that doesn't exist yet, first add a stub with an empty body (returning zero values) so that the test compiles and fails on its assertions.
- For behavior that is hard to unit test, such as `javac`/`java` invocations, JavaFX, and exit codes, write an integration test `tests/<dir>/run.bash`, add the directory to `all.bash`, and confirm RED with it before the change.
- Implement the behavior and verify that the tests pass (GREEN).
- Refactor while keeping the tests passing.
- For bug fixes, write a failing regression test before the fix.
- Do not skip RED without explicit approval.
- Never weaken tests merely to make them pass.

## Environment

- oak itself does not read `OAK_HOME`: the JUnit jars are embedded (see below).
- `PATH_TO_JAVA_SRC`: used only by `oak doc` (`doc.go`); a directory where the JDK's `lib/src.zip` is extracted. `doc` walks it for `<Class>.java`, finds Javadoc comments of the class or a member (method, field or enum constant) text based (no parser); an upper case last element such as `Integer.MAX_VALUE` is tried as a class first and then as a member (`resolveDocTarget`), and asks on stdin when several packages or overloads match. `-src` doesn't rely on Javadoc: `findMemberSources` scans the source skipping comments, literals and method bodies, and finds members of the top-level class only. Its integration test `tests/doc` uses a fake source tree, so it doesn't need the JDK sources.
- `PATH_TO_FX` (optional): when set, JavaFX module options are added to every `javac`/`java` call (`java.go`). The SDK must match the JDK: an old SDK such as JavaFX 19 fails on JDK 26+ (`Module jdk.jsobject not found`), even for non-JavaFX programs, because the options are always added.

## Architecture

Single `main` package. `main.go` defines a `Command` struct/registry copied from the `go` tool's design; each subcommand lives in its own file (`run.go`, `test.go`, `doc.go`, `version.go`) and sets its `Run` func in `init()`.

Key behaviors that span files:

- **Working dir layout.** All output goes to a temp dir (`/tmp/oak` or `C:\Windows\Temp\oak`, see `const*.go`): classes go to `<temp>/bin`, which is deleted and recreated on every invocation (`recreateBin`), *except* the compiled JUnitRunner path, which is kept for speed.
- **Embedded JUnit runner.** `runner/src/.../JUnitRunner.java` is embedded via `go:embed` (`runner.go`) and written out and compiled once into `<temp>/src<runnerVersion>`. That compile is cached by directory existence, so **if you edit JUnitRunner.java you must bump `runnerVersion` in `runner.go`**, or stale compiled runners will be reused. The runner defaults to JUnit 5 (via `ConsoleLauncher`) and receives `-v` and `-run=<regex>`.
- **Embedded JUnit jars.** `junit.go` embeds the jars in `tools/junit` that are listed by name in its `go:embed` lines; other jars in that directory are ignored. `oak test` writes them to `<temp>/junit` (rewriting only when the content differs) and uses them as the JUnit class path. To upgrade JUnit, commit the new jar and update the `go:embed` lines.
- **Source discovery is text based, not parser based** (`util.go`, `run.go`): package from the `package` line, main class from `public static void main(` / `static public void main(` (or a JavaFX `start(Stage`), and test files as "imports `org.junit.` and has a line starting with `@Test`". Java `\uXXXX` escapes are unescaped before matching (`unescapeUnicode`).
- **`src`/`test` layout.** When the package path ends in a `test` or `src` directory, oak changes to the parent and uses `-sourcepath ../src:../test:.`; `test` compiles the matching `src` package first (`compileAllJavaFilesUnderSrc`) and warns about JUnit files found under `src`. All files in the current directory must share one package.
- **Non-Java files** in the current directory are copied into the bin dir so programs can load resources.
- **java launcher options.** `javaFXOptions()` is for both `javac` and `java`; `javaFXRuntimeOptions()` adds `--enable-native-access` for the JavaFX modules and is for `java` only (`javac` rejects it). `withJavaRuntimeOptions()` adds those plus `--enable-preview` for `-p`; it is used by `java()` and by `run -t/-k`. `javaTimeout()` adds no options itself, so any new caller must add them (the `oak test` path adds the JavaFX ones in `compileAndRunTest`).
- **Timeouts and exit codes.** Tests are killed after one minute; `run -t N` / `-k N` set a timeout (with `-k`, a timeout counts as success). Distinct exit codes (compile error, timeout, test failure, no main, …) are defined in `main.go` and are what the `run.bash` scripts check.

External dependency: `github.com/YoshikiShibata/tools` (file listing/reading helpers).

## Releases and CI

- The module path is `github.com/YoshikiShibata/oak/v2` (installed with `go install github.com/YoshikiShibata/oak/v2@latest`; the binary is still `oak`). A future major version needs the module path suffix changed too, or Go rejects the tag.
- Keep `oakVersion` in `version.go` equal to the release tag (without the `v`). Tags are GPG-signed annotated tags (the owner's git config sets `tag.gpgsign`), so create them with `git tag -m vX.Y.Z vX.Y.Z`; GitHub releases are made with `gh release create`.
- Changes go through a branch and a PR to `master`, merged with a merge commit.
- CI is only the CodeQL workflow (`.github/workflows/codeql-analysis.yml`); `all.bash` is not run in CI. GitHub disables the workflow after a long period of inactivity; re-enable it with `gh workflow enable CodeQL`.
