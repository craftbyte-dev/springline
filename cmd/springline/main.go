// Command springline designs and assesses masonry arches: the shape of the ring, the
// loads on it, its lines of thrust and how it fails.
package main

import (
	"os"

	"github.com/craftbyte-dev/springline/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
