# Go Shell

A small interactive shell written in Go, using only the standard library. It reads a command, runs it as a builtin or as an external program found on your `PATH`, prints the output, and prompts again.

## Requirements

- Go 1.27.3 or later

## Getting started

Run from the repository root:

```sh
go run ./shell
```

Or build a binary:

```sh
# Windows
go build -o shell.exe ./shell
./shell.exe

# Linux / macOS
go build -o gosh ./shell
./gosh
```

On Linux and macOS the binary needs a name other than `shell`, because that is the name of the source directory.

## Usage

```console
$ echo hello world
hello world
$ type echo
echo is a shell builtin
$ type go
go is C:\Program Files\Go\bin\go.exe
$ type nope
nope: not found
$ go version
go version go1.27.3 windows/amd64
$ nope
nope: command not found
$ exit
```

### Builtins

| Command       | Description                                                                      |
| ------------- | -------------------------------------------------------------------------------- |
| `echo [text]` | Prints the text as typed.                                                        |
| `type <name>` | Shows whether a name is a builtin, an executable on your `PATH`, or not found.   |
| `exit`        | Quits the shell.                                                                 |

Any other command is looked up on your `PATH` and run with the arguments you give it.

## Known limitations

- **Output appears only when a command finishes.** Standard output and standard error are combined, and commands do not receive keyboard input, so interactive programs will not work.
- **No quoting or expansion.** Arguments are split on spaces, and quotes and variables such as `$HOME` are passed through literally.
- **No `cd`, pipes, redirection, or command history.**
- **Pressing Enter on an empty line** prints `: command not found`.
- **End of input** (such as Ctrl+D on Linux and macOS) exits with an error and status 1. Use `exit` to quit cleanly.

## Project structure

```text
.
├── go.mod
├── README.md
└── shell/
    └── main.go   # Input loop, builtins, and command lookup
```
