// Command app is the whole application: the web server and every command.
package main

import (
	"os"

	"github.com/ktarila/go-web-boilerplate/internal/cli"
)

// version is set by the Makefile.
var version = "dev"

func main() { os.Exit(cli.Main(version)) }
