// SPDX-License-Identifier: Apache-2.0

// Command my-wishes manages owner lists from the terminal.
package main

import (
	"os"

	"github.com/ostendorf-cloud/my-wishes/internal/cli"
)

var (
	version  = "dev"
	revision = "unknown"
)

func main() { os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, version, revision)) }
