// Command openspec-tui is a read-only terminal browser for OpenSpec projects.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/tomstejskal/openspec-tui/internal/openspec"
	"github.com/tomstejskal/openspec-tui/internal/ui"
)

// version is set at build time with -ldflags "-X main.version=…".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, ui.Run))
}

const usage = `Usage: openspec-tui [flags] [path]

Browse the OpenSpec changes and specs of the project at path (default: the
current directory). The nearest directory at or above path that contains an
openspec/ folder is used.

Flags:
  --list       print a plain-text summary and exit
  --no-watch   do not reload when files change
  --version    print the version and exit
  --help       print this help
`

func run(args []string, stdout, stderr io.Writer, runUI func(ui.Options) error) int {
	fs := flag.NewFlagSet("openspec-tui", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {} // printed below, to stdout for --help and stderr otherwise
	list := fs.Bool("list", false, "")
	noWatch := fs.Bool("no-watch", false, "")
	showVersion := fs.Bool("version", false, "")

	// Accept flags before and after the path.
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprint(stdout, usage)
				return 0
			}
			fmt.Fprint(stderr, usage)
			return 2
		}
		if fs.NArg() == 0 {
			break
		}
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}

	if *showVersion {
		fmt.Fprintln(stdout, "openspec-tui", version)
		return 0
	}
	if len(pos) > 1 {
		fmt.Fprintln(stderr, "openspec-tui: expected at most one path")
		fmt.Fprint(stderr, usage)
		return 2
	}
	start := "."
	if len(pos) == 1 {
		start = pos[0]
	}
	root, err := openspec.FindRoot(start)
	if err != nil {
		fmt.Fprintln(stderr, "openspec-tui:", err)
		return 1
	}
	if *list {
		ws, err := openspec.LoadRoot(root)
		if err != nil {
			fmt.Fprintln(stderr, "openspec-tui:", err)
			return 1
		}
		printList(stdout, ws)
		for _, w := range ws.Warnings {
			fmt.Fprintln(stderr, "warning:", w)
		}
		return 0
	}
	if err := runUI(ui.Options{Root: root, Watch: !*noWatch}); err != nil {
		fmt.Fprintln(stderr, "openspec-tui:", err)
		return 1
	}
	return 0
}

func printList(w io.Writer, ws *openspec.Workspace) {
	fmt.Fprintf(w, "root %s\n", ws.Root)

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "\nChanges (%d)\n", len(ws.Changes))
	for _, c := range ws.Changes {
		fmt.Fprintf(tw, "  %s\t%s\t%d/%d\n", c.ID, c.Status(), c.Tasks.Done, c.Tasks.Total)
	}
	tw.Flush()

	fmt.Fprintf(tw, "\nSpecs (%d)\n", len(ws.Specs))
	for _, s := range ws.Specs {
		fmt.Fprintf(tw, "  %s\t%d requirements\t%d scenarios\n", s.ID, s.Requirements, s.Scenarios)
	}
	tw.Flush()

	fmt.Fprintf(tw, "\nArchive (%d)\n", len(ws.Archived))
	for _, c := range ws.Archived {
		date := c.ArchivedOn
		if date == "" {
			date = "—"
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\n", date, c.ID, c.Status())
	}
	tw.Flush()
}
