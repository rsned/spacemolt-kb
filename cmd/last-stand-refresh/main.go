// Command last-stand-refresh has the helper steps for updating the "Last
// Stand" page after a rebalance: what the patch notes say changed, what the
// ship and item catalogs say changed, and whether real battle logs still
// match the rules file. docs/LAST_STAND_REFRESH.md walks through the whole
// process.
package main

import (
	"fmt"
	"os"
)

const usage = `usage:
  last-stand-refresh changelog -since VERSION     combat patch notes newer than VERSION
  last-stand-refresh catalog-diff -from DIR -to DIR [-rules FILE]
                                                  ship and module changes
  last-stand-refresh check-logs [-rules FILE] LOG.raw.json...
                                                  replay real battles against the rules`

func main() {
	commands := map[string]func([]string) error{
		"changelog":    runChangelog,
		"catalog-diff": runCatalogDiff,
		"check-logs":   runCheckLogs,
	}
	if len(os.Args) < 2 || commands[os.Args[1]] == nil {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := commands[os.Args[1]](os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "last-stand-refresh %s: %v\n", os.Args[1], err)
		os.Exit(1)
	}
}
