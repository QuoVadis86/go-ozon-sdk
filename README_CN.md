<p align="center">
  <img src="assets/logo.png" alt="go-ozon" width="560">
</p>

<h1 align="center">Ozon Seller API 的 Go SDK 与 CLI</h1>

<p align="center">
  <a href="https://pkg.go.dev/github.com/QuoVadis86/go-ozon-sdk"><img src="https://pkg.go.dev/badge/github.com/QuoVadis86/go-ozon-sdk.svg" alt="Go Reference"></a>
  <a href="https://github.com/QuoVadis86/go-ozon-sdk/releases"><img src="https://img.shields.io/github/v/release/QuoVadis86/go-ozon-sdk" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT license"></a>
</p>

<p align="center"><a href="README.md">English</a> · <a href="https://github.com/QuoVadis86/go-ozon-sdk/releases">下载 CLI</a></p>

本项目提供两种使用方式：在 Go 程序中使用强类型 SDK，或下载可执行文件通过 CLI 调用 Ozon Seller API。CLI 使用 JSON 输入输出，适合终端脚本和 AI Agent。

## 1. Go SDK

### 安装

```bash
go get github.com/QuoVadis86/go-ozon-sdk
```

### 第一次调用

从环境变量读取凭据，创建客户端并获取卖家信息：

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

请求和响应都有对应的 Go 类型。例如，查询商品列表：

```go
import "github.com/QuoVadis86/go-ozon-sdk/product"

resp, err := client.Product.GetProductList(ctx, &product.V3GetProductListRequest{
    Limit: 10,
})
```

`NewClient` 的第三个参数可设置超时和 HTTP 客户端。需要指定响应语言时，为单次调用派生 context：

```go
zhCtx := ozon.WithLanguage(ctx, ozon.LanguageZHHans)
resp, err := client.Product.GetProductInfoList(zhCtx, req)
```

API 错误可用 `errors.As` 识别为 `*transport.APIError`，其中包含 HTTP 状态码、API 错误码及消息。SDK 覆盖商品、类目、价格、库存、FBO/FBS 订单、仓库、退货、财务、报告、促销、评价、聊天等卖家业务；可从 [Client 的服务字段](client.go)进入对应模块。

## 2. CLI

### 快速安装

复制对应平台的命令到终端即可。安装脚本自动识别 x64/ARM64，从 [Releases](https://github.com/QuoVadis86/go-ozon-sdk/releases/latest) 获取最新已发布的二进制文件、校验 SHA-256 后安装；**使用 CLI 不需要安装 Go**。

macOS 或 Linux：

```sh
curl -fsSL https://raw.githubusercontent.com/QuoVadis86/go-ozon-sdk/main/scripts/install.sh | sh
```

Windows PowerShell：

```powershell
irm https://raw.githubusercontent.com/QuoVadis86/go-ozon-sdk/main/scripts/install.ps1 | iex
```

macOS/Linux 默认安装到 `~/.local/bin`；如有需要，脚本会将其加入 shell 启动文件，安装后重新打开终端即可使用。Windows 默认安装到 `%LOCALAPPDATA%\Programs\ozon`，并加入用户 `PATH`。可在运行前设置 `OZON_INSTALL_DIR` 指定其他目录；也可以从 [Releases](https://github.com/QuoVadis86/go-ozon-sdk/releases) 手动下载。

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

`list --json` 输出可调用方法及请求、响应类型；`describe` 输出该方法的请求与响应 JSON Schema，并给出可执行的 `call` 命令参数。两者都包含 `deprecated` 布尔字段；旧方法还会给出 `deprecation` 说明。无需凭据或 SDK 源码即可查看。

`find` 用 API 关键词匹配方法名、路径和说明，要求每个关键词都命中。它返回 JSON：首位候选包含请求与响应提示，其余候选是较短的摘要。`effect` 为 `read`、`write` 或 `unknown`，只有维护过的用法指南才会标注读写性质。Swagger 示例会标为 `swagger_example`，其中的示例 ID 需替换。用 `ozon find --limit 10 'product stock'` 查看更多候选；`describe` 保留完整 schema，并附上 Swagger 已提供的请求约束。

查询历史订单时分别搜索 `fbs posting list` 和 `fbo posting list`。这两个方法的指南提供最近七天的请求模板、已验证可用的 89 天历史查询窗口及翻页提示。一个订单可能对应多个货件，统计订单数时应按订单号去重。

`ozon update` 从 GitHub Releases 下载并校验当前系统的最新 CLI，然后替换已安装的程序；`--check` 只检查版本。首次请安装 v0.8.2 或更新版本，之后更新只需一条命令。安装目录需要当前用户有写权限；通过 `go run` 启动的开发版只能使用 `--check`。

在交互终端不带参数运行 `ozon` 时，会显示字符画字标和用法。帮助命令、子命令和重定向输出均不显示字标，便于脚本与 AI Agent 解析。

### 调用 API

只有一套凭据时，设置 `OZON_CLIENT_ID` 和 `OZON_API_KEY` 环境变量：

```bash
ozon call Seller SellerInfo
ozon call --input request.json Product GetProductList
```

需要请求体的方法接收 JSON 对象。`--input -` 从标准输入读取，`--data` 可直接传 JSON；成功响应写入标准输出，错误以 JSON 写入标准错误并返回非零退出码。标志应放在服务名与方法名之前。`--dry-run` 还会检查 Swagger 中的必填项、互斥条件和简单数量限制；Swagger 可能不完整，这些约束不会阻止真实 API 调用。

请求参数可保存在 JSON 文件中；使用 `--output` 保存成功响应：

```bash
printf '%s\n' '{"filter":{},"limit":10}' > request.json
ozon call --dry-run --input request.json Product GetProductList  # 只预览，不请求 API
ozon call --output response.json --input request.json Product GetProductList
```

`request.json` 可供下次调用复用。`--output` 仅在调用成功后创建 `response.json`，不会覆盖已有文件；结果仍写入标准输出。加上 `--output-only` 可只保存、不打印大段响应。`--dry-run` 不需要凭据或网络，可先检查 SDK 编码后的请求参数。

失败时不生成响应文件，而是在标准错误输出 `{"ok":false,"error":{"type":"api","message":"...","status_code":400,"code":7}}` 等 JSON。命令参数或 JSON 输入错误的 `type` 为 `cli`，不带 HTTP 状态码。

直接使用 shell 的 `> response.json` 仍会在失败前创建空文件。通过 `go run` 启动时，Go 工具还会在失败后追加 `exit status 1`；需要纯 JSON 错误输出时请运行编译后的 `ozon`。`ozon version` 可确认正在运行的发布版本。

### 多店铺凭据：用命令添加，加密保存

无需手动编辑配置文件。CLI 每次根据机器标识和当前用户派生相同的密钥；重新安装 CLI 后仍可解密，不需要输入保险库口令。Client ID 和 API Key 的输入不回显。整个 profile 列表采用 AES-GCM 加密，Unix 文件权限自动设为 `600`。

```bash
ozon profile add shop-a
ozon profile add shop-b
ozon profile list
ozon profile verify shop-a   # 无需重新输入密钥，更新到期时间
ozon profile list --json     # 查看名称、到期时间和状态，不显示密钥
ozon profile list --names    # 只输出名称，适合脚本
ozon call --profile shop-a Seller SellerInfo
ozon profile set shop-a       # 更新凭据
ozon profile remove shop-b    # 删除凭据
```

`profile add` 和 `profile set` 会先调用 Ozon 的 `RolesByToken`。凭据校验失败时本次添加或更新失败，保险库保持原样，可重新输入 Client ID 和 API Key。接口返回的密钥到期时间会保存在加密保险库中；默认的 `profile list` 会展示名称、到期时间，以及 `unexpired`、`expired` 或旧 profile 的 `unknown` 状态。旧 profile 可运行 `profile verify 名称`，用已保存的凭据补齐到期时间，无需重新输入。`--json` 用于结构化输出，`--names` 保留原先只输出名称的格式。使用已到期的 profile 时会直接提示更新凭据。添加、更新和验证需要联网。

使用 profile 时无需解锁提示。非交互添加可使用 `--client-id ID --api-key-env 环境变量名`。`OZON_PROFILE` 设置默认 profile；`OZON_CONFIG` 或 `--config FILE` 可切换保险库路径。不选择 profile 时仍使用 `OZON_CLIENT_ID` 和 `OZON_API_KEY`。

### 适合 AI Agent 与脚本

只有 CLI 可执行文件的 Agent 可先把任务拆成 API 关键词，运行 `ozon find 'get product stock'`；首位结果会给出请求约束与模板、主要响应字段及准确的 `call` 参数。需要完整嵌套 schema 时再用 `describe`。已设置环境变量凭据时，例如：

```bash
ozon find 'product list'
ozon describe Product GetProductList
printf '%s\n' '{"filter":{},"limit":10}' | ozon call --input - Product GetProductList
```

加密 profile 也可以直接配合管道输入 JSON，无需额外交互。请求解析错误会提示对应的 `describe` 命令。Schema 展示 SDK 支持的 JSON 字段、说明、已知枚举及 Swagger 提供的请求约束；上游可能未完整描述所有规则和响应变体。可选参数包括 `--language zh-Hans`、`--timeout 10s` 和 `--base-url URL`。

CLI 使用本机专属密钥加密保存凭据；同一用户重装 CLI 后仍可自动读取，无需口令。

## 许可证

MIT。
