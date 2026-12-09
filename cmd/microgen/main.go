package main

import (
	"os"

	"github.com/pozeydon-code/microservices-generator-csharp/internal/cli"
)

func main() {
	os.Exit(cli.RunTerminal(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
