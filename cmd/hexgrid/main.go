// Command hexgrid generates hexagonal artwork as SVG. Its subcommands run the
// circuit and pcb generators, or serve a web interface for each of them.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/pflag"
)

const usage = `Usage: hexgrid <subcommand> [flags]

Subcommands:
  circuit   Write a circuit-board motif as an SVG file.
  pcb       Write a PCB-inspired layout as an SVG file.
  serve     Serve the web interfaces of both generators.

Run "hexgrid <subcommand> --help" to list the flags of a subcommand.
`

// errWriteOutput marks a failure to write the output file, for which hexgrid
// exits with status 1. It exits with status 2 for every other error.
var errWriteOutput = errors.New("error writing file")

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, errWriteOutput) {
			os.Exit(1)
		}
		os.Exit(2)
	}
}

// run runs the subcommand that arguments names. It returns nil after it prints
// help.
func run(arguments []string, stdout, stderr io.Writer) error {
	if len(arguments) == 0 {
		fmt.Fprint(stdout, usage)
		return nil
	}

	var err error
	switch name, rest := arguments[0], arguments[1:]; name {
	case "-h", "--help":
		fmt.Fprint(stdout, usage)
	case "circuit":
		err = runCircuit(rest, stderr)
	case "pcb":
		err = runPCB(rest, stderr)
	case "serve":
		err = runServe(rest, stderr)
	default:
		err = fmt.Errorf("unknown subcommand %q; run \"hexgrid --help\" to list the subcommands", name)
	}
	if errors.Is(err, pflag.ErrHelp) {
		return nil
	}
	return err
}

// writeSVG writes svg to the file at path.
func writeSVG(path, svg string) error {
	if err := os.WriteFile(path, []byte(svg), 0o666); err != nil {
		return fmt.Errorf("%w: %w", errWriteOutput, err)
	}
	return nil
}
