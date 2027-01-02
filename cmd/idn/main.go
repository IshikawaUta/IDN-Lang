package main

import "os"

func main() {
	if source, perms, ok := readEmbeddedProgram(); ok {
		os.Exit(runEmbeddedProgram(source, perms, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.LookupEnv, isTerminal))
	}
	os.Exit(runCLI(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.LookupEnv, isTerminal))
}
