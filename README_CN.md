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

### 下载与运行

从 [Releases](https://github.com/QuoVadis86/go-ozon-sdk/releases) 下载与你的系统和架构匹配的压缩包，解压后运行 `ozon`（Windows 为 `ozon.exe`）。**使用 CLI 不需要安装 Go。** 将程序加入 `PATH` 后可直接使用以下命令；否则在 macOS/Linux 上写 `./ozon`，在 Windows PowerShell 中写 `.\ozon.exe`。

```bash
ozon help
ozon list
ozon list Product
```

`list` 会列出可调用的方法和请求类型，不需要凭据。

### 调用 API

只有一套凭据时，设置 `OZON_CLIENT_ID` 和 `OZON_API_KEY` 环境变量：

```bash
ozon call Seller SellerInfo
ozon call --input request.json Product GetProductList
```

需要请求体的方法接收 JSON 对象。`--input -` 从标准输入读取，`--data` 可直接传 JSON；成功响应写入标准输出，错误写入标准错误并返回非零退出码。标志应放在服务名与方法名之前。

### 多店铺凭据：用命令添加，加密保存

无需手动编辑配置文件。CLI 每次根据机器标识和当前用户派生相同的密钥；重新安装 CLI 后仍可解密，不需要输入保险库口令。Client ID 和 API Key 的输入不回显。整个 profile 列表采用 AES-GCM 加密，Unix 文件权限自动设为 `600`。

```bash
ozon profile add shop-a
ozon profile add shop-b
ozon profile list
ozon call --profile shop-a Seller SellerInfo
ozon profile set shop-a       # 更新凭据
ozon profile remove shop-b    # 删除凭据
```

使用 profile 时无需解锁提示。非交互添加可使用 `--client-id ID --api-key-env 环境变量名`。`OZON_PROFILE` 设置默认 profile；`OZON_CONFIG` 或 `--config FILE` 可切换保险库路径。不选择 profile 时仍使用 `OZON_CLIENT_ID` 和 `OZON_API_KEY`。

### 适合 AI Agent 与脚本

CLI 提供可发现的方法列表、JSON 请求体和 JSON 响应，便于 Agent 通过命令调用 SDK，而不必为每个 API 编写 Go 程序。例如，在已设置环境变量凭据时：

```bash
ozon list Product
printf '%s\n' '{"filter":{},"limit":10}' | ozon call --input - Product GetProductList
```

加密 profile 也可以直接配合管道输入 JSON，无需额外交互。可选参数包括 `--language zh-Hans`、`--timeout 10s` 和 `--base-url URL`。

同一系统安装、同一用户可以反复打开保险库；重装系统、更换机器标识或切换用户后可能需要重新添加凭据。机器标识可被本机用户读取，因此这种加密主要防止配置文件被单独拷走后直接看到明文，无法防范已取得本机访问权限的人。

## 许可证

MIT。
