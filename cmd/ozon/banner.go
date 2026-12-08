package main

const startupBanner = `
   ____ _____        ____  ____  ____  ____
  / __ ` + "`" + `/ __ \______/ __ \/_  / / __ \/ __ \
 / /_/ / /_/ /_____/ /_/ / / /_/ /_/ / / / /
 \__, /\____/      \____/ /___/\____/_/ /_/
/____/

`

// The banner appears only when a person starts ozon without a command.
func shouldShowBanner(args []string, stdoutTTY, stderrTTY bool) bool {
	return len(args) == 0 && stdoutTTY && stderrTTY
}
