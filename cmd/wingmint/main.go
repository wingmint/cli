package main

import (
	"os"

	"github.com/wingmint/cli/internal/cmd"
)

var (
	version = "dev"
	commit  = ""
	date    = ""
)

func main() {
	info := cmd.BuildInfo{
		Version: version,
		Commit:  commit,
		Date:    date,
	}
	os.Exit(cmd.Execute(os.Args[1:], info, os.Stdin, os.Stdout, os.Stderr))
}
