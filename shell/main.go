package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
)

var osType string = runtime.GOOS

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("$ ")
		command, err := reader.ReadString('\n')

		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}

		delimiter := "\n"

		if osType == "windows" {
			delimiter = "\r\n"
		}

		command = strings.TrimSpace(command)
		command, args, _ := strings.Cut(command, " ")

		if shellType(command, "", true) == 2 {
			splitArgs := strings.Split(args, " ")
			splitArgs = slices.DeleteFunc(splitArgs, func(item string) bool {
				return item == ""
			})
			cmd := exec.Command(command, splitArgs...)

			output, err := cmd.CombinedOutput()

			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}

			fmt.Printf("%s", output)

			continue
		}

		switch command {
		case "echo":
			echo(args)
			continue
		case "type":
			shellType(args, delimiter, false)
			continue
		}

		if command == "exit" {
			break
		}

		fmt.Printf("%s: command not found%s", command, delimiter)
	}
}

func echo(args string) {
	fmt.Println(args)
}

/*
 * 0 - not existing
 * 1 - builtin
 * 2 - executable
 */
func shellType(args string, delimiter string, suppress_stdout bool) int {
	shellBuiltIns := []string{
		"echo",
		"exit",
		"type",
	}

	isBuiltIn := false

	for _, item := range shellBuiltIns {
		if item == args {
			isBuiltIn = true
			break
		}
	}

	if isBuiltIn {
		if !suppress_stdout {
			fmt.Printf("%s is a shell builtin%s", args, delimiter)
		}
		return 1
	}

	path, err := exec.LookPath(args)

	if err == nil {
		if !suppress_stdout {
			fmt.Printf("%s is %s%s", args, path, delimiter)
		}
		return 2
	} else {
		if !suppress_stdout {
			fmt.Printf("%s: not found%s", args, delimiter)
		}
	}

	return 0
}
