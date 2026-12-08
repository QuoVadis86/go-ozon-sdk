package main

import "strings"

const startupBanner = `
   ____   ___          ___  _____  ___  _   _
  / ___| / _ \   ___  / _ \|__  / / _ \| \ | |
 | |  _ | | | | |___|| | | | / / | | | |  \| |
 | |_| || |_| |      | |_| |/ /_ | |_| | |\  |
  \____| \___/        \___//____| \___/|_| \_|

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
	case "call", "describe", "config-path":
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
