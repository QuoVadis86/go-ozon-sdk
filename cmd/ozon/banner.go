package main

import "strings"

const startupBanner = `
   ____ _____        ____  ____  ____  ____
  / __ ` + "`" + `/ __ \______/ __ \/_  / / __ \/ __ \
 / /_/ / /_/ /_____/ /_/ / / /_/ /_/ / / / /
 \__, /\____/      \____/ /___/\____/_/ /_/
/____/

`

// The banner belongs to an interactive terminal, never to JSON or API output.
func shouldShowBanner(args []string, stdoutTTY, stderrTTY bool) bool {
	if !stdoutTTY || !stderrTTY {
		return false
	}
	if len(args) == 0 {
		return true
	}
	switch args[0] {
	case "call", "describe", "config-path", "version", "--version", "update":
		return false
	case "list":
		for _, arg := range args[1:] {
			if arg == "--json" || arg == "-json" || strings.HasPrefix(arg, "--json=") || strings.HasPrefix(arg, "-json=") {
				return false
			}
		}
	}
	return true
}
