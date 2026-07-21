package main

import (
	"fmt"
	"os"

	"kf/cmd"
)

func main() {
	if len(os.Args) < 2 {
		cmd.Usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "create":
		if err := cmd.Create(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "list":
		cmd.List()
	case "version", "-v", "--version":
		cmd.Version()
	case "help", "-h", "--help":
		cmd.Usage()
	default:
		fmt.Fprintf(os.Stderr, "error: unknown command %q\n\n", os.Args[1])
		cmd.Usage()
		os.Exit(1)
	}
}
