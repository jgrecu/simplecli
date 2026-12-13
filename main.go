// Command simplecli prints basic information about the system it runs on.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
)

// version is the application version, set at build time via
// -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("simplecli", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var showVersion bool
	fs.BoolVar(&showVersion, "version", false, "print the version and exit")
	fs.BoolVar(&showVersion, "v", false, "print the version and exit (shorthand)")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	if showVersion {
		_, err := fmt.Fprintf(out, "simplecli %s\n", version)
		return err
	}

	_, err := fmt.Fprintf(out,
		"Operating System: %s\nArchitecture: %s\nNumber of CPUs: %d\nVersion: %s\nGo Version: %s\n",
		runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), version, runtime.Version())
	return err
}
