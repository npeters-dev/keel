// Command keel is the Keel command line. It is a thin adapter over the
// engine; see internal/cli.
package main

import (
	"os"

	"github.com/npeters-dev/keel/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
