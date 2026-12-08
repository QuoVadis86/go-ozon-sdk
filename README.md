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

### Download and run

Download the archive for your OS and architecture from [Releases](https://github.com/QuoVadis86/go-ozon-sdk/releases), extract it, and run `ozon` (`ozon.exe` on Windows). **The CLI does not require Go on the user's machine.** Add the executable to `PATH` to use the commands below; otherwise use `./ozon` on macOS/Linux or `.\ozon.exe` in Windows PowerShell.

```bash
ozon help
ozon list
ozon list Product
```

`list` shows callable methods and request types without requiring credentials.

### Call the API

For one credential pair, set the `OZON_CLIENT_ID` and `OZON_API_KEY` environment variables:

```bash
ozon call Seller SellerInfo
ozon call --input request.json Product GetProductList
```

Methods with a request body accept a JSON object. `--input -` reads standard input, while `--data` accepts inline JSON. Successful responses go to standard output; errors go to standard error with a nonzero exit code. Put flags before the service and method names.

### Multiple shops: add credentials with a command

The CLI creates and manages the vault; there is no config file to edit. It derives the same encryption key from the machine identity and current user on every run, including after reinstalling the CLI. No vault password is needed. Client ID and API key are entered without terminal echo. The profile list is encrypted with AES-GCM, and the vault uses mode `600` on Unix.

```bash
ozon profile add shop-a
ozon profile add shop-b
ozon profile list
ozon call --profile shop-a Seller SellerInfo
ozon profile set shop-a       # Update credentials
ozon profile remove shop-b    # Delete credentials
```

Profiles can be used without an unlock prompt. For non-interactive addition, use `--client-id ID --api-key-env ENV_NAME` to avoid placing the API key on the command line. `OZON_PROFILE` sets the default profile; `OZON_CONFIG` or `--config FILE` selects another vault path. Without a profile, the original `OZON_CLIENT_ID` and `OZON_API_KEY` variables still work.

### For AI agents and scripts

The CLI exposes a discoverable method list, JSON requests, and JSON responses, so an agent can use the SDK without writing a Go program for each operation. With environment credentials set:

```bash
ozon list Product
printf '%s\n' '{"filter":{},"limit":10}' | ozon call --input - Product GetProductList
```

Encrypted profiles also work with piped JSON input without a prompt. Other options include `--language zh-Hans`, `--timeout 10s`, and `--base-url URL`.

The vault can be reopened on the same OS installation by the same user. An OS reinstall, machine identity change, or another user account may require adding the credentials again. Machine identifiers are accessible locally, so this encryption protects against casual disclosure of a copied config file, not against someone with access to the machine.

## License

MIT.
