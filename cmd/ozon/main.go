// Command ozon calls the typed Ozon Seller SDK from a shell.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

var version = "dev"

func main() {
	args := os.Args[1:]
	if shouldShowBanner(args, term.IsTerminal(int(os.Stdout.Fd())), term.IsTerminal(int(os.Stderr.Fd()))) {
		fmt.Fprint(os.Stdout, startupBanner)
	}
	if err := run(context.Background(), args, os.Getenv, os.Stdin, os.Stdout, os.Stderr); err != nil {
		_ = writeCLIError(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		usage(stdout)
		return nil
	}
	switch args[0] {
	case "version", "--version":
		if len(args) != 1 {
			return errors.New("usage: ozon version")
		}
		_, err := fmt.Fprintln(stdout, version)
		return err
	case "update":
		return runUpdate(ctx, args[1:], stdout)
	case "list":
		return listCommand(args[1:], stdout, stderr)
	case "find":
		return findCommand(args[1:], stdout)
	case "describe":
		return describe(args[1:], stdout)
	case "config-path":
		if len(args) != 1 {
			return errors.New("usage: ozon config-path")
		}
		path, err := configPath("", getenv)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(stdout, path)
		return err
	case "profiles":
		return runProfile(ctx, append([]string{"list"}, args[1:]...), getenv, stdout, stderr)
	case "profile":
		return runProfile(ctx, args[1:], getenv, stdout, stderr)
	case "call":
		return call(ctx, args[1:], getenv, stdin, stdout, stderr)
	default:
		return fmt.Errorf("unknown command %q (use ozon help)", args[0])
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  ozon version")
	fmt.Fprintln(w, "  ozon update [--check]  (update the installed CLI from GitHub Releases)")
	fmt.Fprintln(w, "  ozon list [service]")
	fmt.Fprintln(w, "  ozon list --json [service]")
	fmt.Fprintln(w, "  ozon find [--limit N] <api keywords>  (JSON method search; all keywords must match)")
	fmt.Fprintln(w, "  ozon describe <service> <method>  (JSON request and response schemas)")
	fmt.Fprintln(w, "  ozon config-path")
	fmt.Fprintln(w, "  ozon profile add|set|verify|list|remove [flags] [name]")
	fmt.Fprintln(w, "  ozon profiles [--json|--names] [--config FILE]  (alias for profile list)")
	fmt.Fprintln(w, "  ozon call [flags] <service> <method>")
	fmt.Fprintln(w, "Profile add/set flags: --client-id ID  --api-key-env NAME  --config FILE  --base-url URL")
	fmt.Fprintln(w, "Profile verify flags: --config FILE  --base-url URL  (refresh expiration without re-entering credentials)")
	fmt.Fprintln(w, "Profile list flags: --json  --names  --config FILE  (show expiration by default; --names for scripts)")
	fmt.Fprintln(w, "Profiles are encrypted with a key derived from this machine and user; no password is needed.")
	fmt.Fprintln(w, "Flags for call: --profile NAME  --config FILE  --input FILE|-  --data JSON  --output FILE  --output-only  --dry-run")
	fmt.Fprintln(w, "                --language RU|EN|TR|zh-Hans  --timeout 30s  --base-url URL")
	fmt.Fprintln(w, "Use --output FILE to save a successful response without creating an empty file on failure.")
	fmt.Fprintln(w, "Set OZON_CLIENT_ID and OZON_API_KEY, or use an encrypted profile. Flags must precede service and method.")
	fmt.Fprintln(w, "AI workflow: search API keywords (e.g. get product stock), then call; use describe for full schemas.")
}
