<p align="center">
  <img src="assets/logo.png" alt="go-ozon" width="560">
</p>

<h1 align="center">Go SDK and CLI for the Ozon Seller API</h1>

<p align="center">
  <a href="https://pkg.go.dev/github.com/QuoVadis86/go-ozon-sdk"><img src="https://pkg.go.dev/badge/github.com/QuoVadis86/go-ozon-sdk.svg" alt="Go Reference"></a>
  <a href="https://github.com/QuoVadis86/go-ozon-sdk/releases"><img src="https://img.shields.io/github/v/release/QuoVadis86/go-ozon-sdk" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT license"></a>
</p>

<p align="center"><a href="README_CN.md">简体中文</a> · <a href="https://github.com/QuoVadis86/go-ozon-sdk/releases">Download CLI</a></p>

This project offers two ways to use the Ozon Seller API: a typed Go SDK for applications and a standalone CLI for terminal scripts and AI agents. The CLI accepts JSON requests and returns JSON responses.

## 1. Go SDK

### Install

```bash
go get github.com/QuoVadis86/go-ozon-sdk
```

### First call

Read credentials from the environment, create a client, and get seller information:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    ozon "github.com/QuoVadis86/go-ozon-sdk"
)

func main() {
    client := ozon.NewClient(os.Getenv("OZON_CLIENT_ID"), os.Getenv("OZON_API_KEY"), nil)
    info, err := client.Seller.SellerInfo(context.Background())
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(info.Company.Name)
}
```

Requests and responses use Go types. For example, to list products:

```go
import "github.com/QuoVadis86/go-ozon-sdk/product"

resp, err := client.Product.GetProductList(ctx, &product.V3GetProductListRequest{
    Limit: 10,
})
```

The third `NewClient` argument accepts optional timeout and HTTP client settings. For a single call with a chosen response language, derive a context:

```go
zhCtx := ozon.WithLanguage(ctx, ozon.LanguageZHHans)
resp, err := client.Product.GetProductInfoList(zhCtx, req)
```

Use `errors.As` to inspect API failures as `*transport.APIError`, including the HTTP status, API code, and message. The SDK covers products, categories, prices, stocks, FBO/FBS orders, warehouses, returns, finance, reports, promotions, reviews, chat, and other seller operations. Start with the [service fields on Client](client.go) to find the right package.

## 2. CLI

### Install

Copy the command for your platform into a terminal. The installer detects x64/ARM64, downloads the latest published binary from [Releases](https://github.com/QuoVadis86/go-ozon-sdk/releases/latest), verifies its SHA-256 checksum, and installs it without Go.

macOS or Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/QuoVadis86/go-ozon-sdk/main/scripts/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/QuoVadis86/go-ozon-sdk/main/scripts/install.ps1 | iex
```

On macOS/Linux, the binary goes to `~/.local/bin`; if needed, the installer adds that directory to your shell startup file. Open a new terminal after installation. On Windows, it goes to `%LOCALAPPDATA%\Programs\ozon` and is added to your user `PATH`. Set `OZON_INSTALL_DIR` before running the installer to choose another directory. You can also [download an archive manually](https://github.com/QuoVadis86/go-ozon-sdk/releases).

```bash
ozon help
ozon version
ozon update --check
ozon update
ozon list
ozon find stock
ozon find 'fbs posting list'
ozon list Product
ozon list --json Product
ozon describe Product GetProductList
```

`list --json` prints callable methods and request/response types. `describe` prints the method's request and response JSON Schemas plus `call` command arguments. Both include a `deprecated` boolean and a `deprecation` note for old methods. Neither command needs credentials or SDK source files.

`find` matches API keywords against method names, paths, and descriptions; every keyword must match. It returns JSON with the best candidate's request and response hints, plus shorter cards for alternatives. Its `effect` is `read`, `write`, or `unknown`; only maintained guides classify an operation. Swagger examples are labeled `swagger_example` and may contain placeholder IDs. Use `ozon find --limit 10 'product stock'` for more candidates. `describe` retains the full schema and includes available Swagger request constraints.

For order history, search `fbs posting list` and `fbo posting list`. Their guides include a seven-day request template, a verified 89-day history window, and pagination hints. An order can contain multiple postings, so count distinct order numbers when reporting orders.

`ozon update` downloads and verifies the latest CLI for your platform from GitHub Releases, then replaces the installed executable; `--check` only checks versions. Install v0.8.2 or later once, then future updates take one command. The executable's directory must be writable by your user. Development builds started with `go run` support only `--check`.

Running `ozon` without arguments in an interactive terminal shows the ASCII wordmark and usage. Help, subcommands, and redirected output stay free of the banner for scripts and AI agents.

### Call the API

For one credential pair, set the `OZON_CLIENT_ID` and `OZON_API_KEY` environment variables:

```bash
ozon call Seller SellerInfo
ozon call --input request.json Product GetProductList
```

Methods with a request body accept a JSON object. `--input -` reads standard input, while `--data` accepts inline JSON. Successful responses go to standard output; errors are JSON on standard error with a nonzero exit code. Put flags before the service and method names. `--dry-run` checks documented required fields, alternatives, and simple bounds; Swagger may be incomplete, so these constraints do not block live calls.

Keep the request in a JSON file and save successful responses with `--output`:

```bash
printf '%s\n' '{"filter":{},"limit":10}' > request.json
ozon call --dry-run --input request.json Product GetProductList  # Preview without an API call
ozon call --output response.json --input request.json Product GetProductList
```

The request file can be reused for another call. `--output` creates `response.json` only after a successful call, refuses to overwrite an existing file, and still prints the response to standard output. Add `--output-only` to save without printing a large response. `--dry-run` needs no credentials or network access to show the SDK-encoded request.

On failure, no response file is created. Standard error contains JSON such as `{"ok":false,"error":{"type":"api","message":"...","status_code":400,"code":7}}`. Flag and JSON input errors use `type: "cli"` without an HTTP status.

Shell redirection with `> response.json` still creates an empty file before the CLI runs. `go run` adds its own `exit status 1` line after failures; run the built `ozon` executable when parsing stderr as JSON. `ozon version` identifies the release you are running.

### Multiple shops: add credentials with a command

The CLI creates and manages the vault; there is no config file to edit. It derives the same encryption key from the machine identity and current user on every run, including after reinstalling the CLI. No vault password is needed. Client ID and API key are entered without terminal echo. The profile list is encrypted with AES-GCM, and the vault uses mode `600` on Unix.

```bash
ozon profile add shop-a
ozon profile add shop-b
ozon profile list
ozon profile verify shop-a   # Refresh expiration from Ozon without re-entering the key
ozon profile list --json     # Names, expiration dates, and status; no API keys
ozon profile list --names    # Names only, for scripts
ozon call --profile shop-a Seller SellerInfo
ozon profile set shop-a       # Update credentials
ozon profile remove shop-b    # Delete credentials
```

`profile add` and `profile set` call Ozon's `RolesByToken` before saving. If the credentials are rejected, the request fails, the vault is unchanged, and you can enter the Client ID and API key again. The returned key expiration is saved in the encrypted vault. `profile list` shows names, expiration dates, and `unexpired`, `expired`, or `unknown` status for older profiles. Run `profile verify NAME` to fill in or refresh the expiration of a saved profile without re-entering its credentials. Use `--json` for structured output or `--names` for the previous names-only output. Expired profiles are rejected locally when used. Adding, updating, and verifying require network access.

Profiles can be used without an unlock prompt. For non-interactive addition, use `--client-id ID --api-key-env ENV_NAME` to avoid placing the API key on the command line. `OZON_PROFILE` sets the default profile; `OZON_CONFIG` or `--config FILE` selects another vault path. Without a profile, the original `OZON_CLIENT_ID` and `OZON_API_KEY` variables still work.

### For AI agents and scripts

An agent with only the CLI executable can turn the task into API keywords and run `ozon find 'get product stock'`. The first match includes request constraints, a template when available, response field names, and exact `call` arguments. Use `describe` when the complete nested schema is needed. With environment credentials set:

```bash
ozon find 'product list'
ozon describe Product GetProductList
printf '%s\n' '{"filter":{},"limit":10}' | ozon call --input - Product GetProductList
```

Encrypted profiles also work with piped JSON input without a prompt. Request decoding errors point to the corresponding `describe` command. Schemas show SDK JSON fields, descriptions, known enum values, and available Swagger request constraints. Some API rules and response variants are not fully documented upstream. Other options include `--language zh-Hans`, `--timeout 10s`, and `--base-url URL`.

The CLI encrypts credentials with a machine-bound key. The same user can reinstall the CLI and read the vault automatically, without a password.

## License

MIT.
