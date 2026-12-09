# 收到新版 Swagger 后如何维护 SDK

本文件是给下一位维护者或 AI 的完整交接说明。输入可以只有一份新版 `swagger.json`；不能假设维护者知道以前的 issue 或聊天记录。`AGENTS.md` 是入口，本文件保存具体操作和历史原因。

## 先认识仓库

- `origin/swagger.json` 是提交到仓库的 Ozon Seller Swagger 快照。`gen.go` 从这里生成各服务目录的 `types.go`、`service.go` 和 `service_test.go`。
- `product/attributes_v4_json.go`、`product/attributes_v3_compat.go`、`returns/legacy_rfbs.go` 是**非生成文件**。生成器不应覆盖它们。
- `client.go` 暴露 SDK 入口，`transport/` 处理 HTTP 和语言请求头。公开的 `NewClient(clientID, apiKey, opts)` 调用方式必须保持兼容。
- 生成器把已有方法、类型、字段保留在原顺序，新内容按名称排序后追加。不要重新全量按字母排序，避免每次更新出现数千行无意义重排。

## 1. 保存并核验输入

从用户提供的新版 Swagger 获取 JSON，保存到 `origin/swagger.json`。如果下载需要登录，仅把 JSON 文件提交到仓库；不要把 `Cookie`、访问令牌、请求头或带签名的 URL 写入代码、文档、日志或提交。先保留旧快照：

```sh
git show HEAD:origin/swagger.json > /tmp/ozon-swagger-before.json
# 将新版 JSON 放入 origin/swagger.json
python3 -m json.tool origin/swagger.json > /dev/null
python3 scripts/swagger_diff.py /tmp/ozon-swagger-before.json origin/swagger.json
```

报告会列出新增/移除路径、相同 `operationId` 的路径迁移、新增废弃标记、标签与请求/响应模型引用变化。逐项判断：路径拼写修正不等于新接口；标签变化可能把方法从 `beta` 移到 `fbs`；从 Swagger 消失不等于已经实测线上下线。必要时对照 Ozon 官方文档或经授权的真实响应，记录证据。

## 2. 更新生成代码，但保护公开 API

运行 `go run gen.go`，然后运行 `go run scripts/cli_metadata.go` 更新 CLI 内嵌的方法说明、字段注释、枚举值及 Swagger 请求约束。独立 CLI 的 `find`、`describe` 和 `--dry-run` 依赖 `cmd/ozon/metadata.json`，不能让它落后于生成的 SDK 类型或 Swagger。CLI 方法目录在 `cmd/ozon/catalog.go`，搜索规则在 `find_search.go`，任务模板在 `find_guides.go`，Schema 构建在 `schema.go`。任务模板应通过真实只读调用或本地模拟验证；Swagger 示例可能带有限定性的示例 ID，不能直接当成“查询全部”的模板。随后检查生成变动，尤其是 `service.go` 删除的方法、公开方法的参数/返回类型、`types.go` 删除或改名的类型及字段：

```sh
git diff -- '*/service.go' | rg '^[+-]func '
git diff -- '*/types.go' | rg '^[+-]type '
```

不要以“能通过仓库测试”为唯一标准：仓库内部可能没有使用旧公开类型，外部用户仍会编译失败。如果命令没有匹配项，`rg` 返回退出码 1，表示没有这种差异。

对于 Swagger 删除的旧路径，优先把旧方法和必要请求/响应类型留在独立的非生成文件，并添加独立段落的 Go 文档标记：

```go
// OldMethod explains the old API.
//
// Deprecated: this endpoint is absent from the current Ozon Swagger; use the documented replacement.
```

如果没有确定的新接口，不要编造替代方案；说明“已从当前 Swagger 移除，线上可用性未经验证”。`product/attributes_v3_compat.go` 保留旧的商品特征方法并转发 V4；`returns/legacy_rfbs.go` 保留五条已移除的 rFBS 方法，但仍请求旧路径。标签迁移也要检查旧 SDK 包中的方法是否需要兼容入口。只有明确决定进行破坏性版本升级时，才删除这些兼容代码。

生成器会根据 Swagger 的 `deprecated` 标记以及描述中的“停用/弃用/废弃”输出提示。`Deprecated:` 必须是注释中的**独立段落**，否则编辑器可能不识别；`deprecation_test.go` 检查当前废弃方法。新版如果出现其他废弃措辞，要扩展识别规则并补测试。

## 3. 记住 Swagger 曾经写错的三种响应形状

`POST /v4/product/info/attributes` 曾在真实响应中返回：

| 字段 | Swagger 快照 | 已观察到的 JSON | SDK 兼容方式 |
| --- | --- | --- | --- |
| `images[]` | `type: "array of strings"`，但 `items` 引用对象模型 | URL 字符串或对象 | `GetProductAttributesResponseImage.UnmarshalJSON` 接收两种形状；URL 保存在 `.URL` |
| `sku` | `string` | 数字或字符串 | 保持公开 `SKU string`，解码时转换数字 |
| `total` | `string`、`format: int64` | 数字或字符串 | 保持公开 `Total string`，解码时转换数字 |

这些问题来自文档声明与真实响应不一致，单纯重新生成会重现错误。`product/attributes_v4_json.go` 负责三处解码，`gen.go` 为图片模型保留 `URL` 字段；`product/attributes_v4_test.go` 覆盖字符串、数字和两种图片形状。不要把兼容解码写入生成文件，也不要因新版 Swagger 仍写 `string` 就删除它。只有拿到可信的新响应证据且验证兼容性后才能改。

`POST /v1/finance/cash-flow-statement/list` 的 `result.details[].payments` 是另一个 Swagger 结构问题：快照把字段写成 `type: "array"`，却将 `DetailsPayment` 的 `$ref` 放在字段自身，`items` 为 `null`。开启 `with_details` 后，实际响应中的 `payments` 是对象数组。生成器须先判断数组形状，再把这种同级 `$ref` 当作元素类型；生成的 `report.CashFlowStatementListResponseDetails.Payments` 应为 `[]DetailsPayment`。`report/cash_flow_test.go` 验证响应解码，`gen_order_test.go` 验证解析规则。刷新 Swagger 时检查上游是否修正了此结构，不能让字段退回单个结构体。

还要核对 `gen.go` 中的 `stableSchemaNames`：以前 Swagger 键的遍历顺序曾使 `seller.StatusEnum`、`warehouse.FirstMileType` 等公开类型被重命名或覆盖。`TopSku` 的实际请求路径曾需修正为 `/v1/question/top-sku`。这些特殊处理不可仅凭一次生成差异删除。

`POST /v4/posting/fbs/list` 的 `filter.last_changed_status_date` 在未设置时必须从请求 JSON 中省略，否则 Ozon 会把空的 `from`、`to` 当作无效时间戳并返回 400。`fbs/posting_fbs_list_json.go` 在非生成文件中实现筛选器的 `MarshalJSON`，保留公开字段 `LastChangedStatusDate` 的值类型；只给生成字段加 `omitempty` 无法省略零值结构体。重新生成后运行 `fbs/posting_fbs_list_json_test.go`，确认未设置时省略整个字段、设置时保留 `from` 和 `to`。

`POST /v5/product/info/prices` 的 `MarketingAction.value` 在 Swagger 中是 `int32`，但真实响应可能是小数（如 `46.68`）。生成器应保留 `MarketingAction.Value float64` 的例外；`prices/marketing_action_test.go` 同时检查整数、小数和同页价格字段的解码。不能仅按 Swagger 的整数声明重新生成此字段。

Swagger 中名为 `type` 的属性必须生成 `json:"type"`，Go 字段名可以正常使用 `Type`。旧生成器曾错误地把所有此类 JSON 键改成 `type_`，导致库存仓库类型等响应字段解码为空；`prices/stocks_type_test.go` 检查这一点。刷新 Swagger 时不要恢复该映射。

`POST /v4/product/info/limit` 的 `operation_limits` 和 `total.quota_by_category` 在当前 Swagger 中都引用单个 `object`，但 2026-12-08 授权账号的真实响应中两者都是对象数组。`gen.go` 为这两个字段保留旧的单对象公开字段，同时生成 `OperationLimitsList` 和 `QuotaByCategories` 两个完整列表字段；`product/upload_quota_json.go` 兼容单对象和数组输入，并把首个元素填回旧字段。`product/upload_quota_json_test.go` 覆盖两种形状。刷新 Swagger 时先核对上游是否修正，再决定是否调整生成器例外；不要让 CLI 因对象/数组不匹配而无法读取限额。

2026 年 11 月快照把五个商品实例操作的标签从 `BetaMethod` 改到了 FBS，生成方法因此从 `beta.Service` 移入 `fbs.Service`。`beta/legacy_fbs_exemplar.go` 现保留旧方法、类型别名和枚举常量；不要因为方法仍在 `fbs.Service` 就删除这些旧入口。

2026 年 12 月快照将 `/v1/finance/balance` 和 `/v1/report/realization/posting/create` 从 `BetaMethod` 移到 `ReportAPI`。`beta/legacy_report.go` 保留旧方法及相关类型别名；后者在新快照中已标记废弃。新快照还新增了 `ReviewAPIBeta` 标签，生成器须将其映射至 `review`，否则八个新增评价接口不会生成。

同一快照把 FBP 货件 `status` 从数字声明改为字符串，并为部分货件状态补充枚举描述。`gen.go` 保留旧公开字段的类型；`beta/fbp_status_json.go` 接收数字和字符串，字符串状态放在 `.StatusText`。促销折扣的 `CURRENCY` 以及 Premium 分析中的部分指标/维度从描述中消失，旧常量保留在 `promo/legacy_discount_currency.go` 和 `premium/legacy_analytics_values.go`，但线上可用性未经验证。

## 4. 语言行为不能被生成更新破坏

语言头是 `x-o3-language`。公开的 `LanguageDefault`、`LanguageRU`、`LanguageEN`、`LanguageTR`、`LanguageZHHans` 是受限常量，`LanguageZHHans` 映射到准确值 `zh-Hans`。同一个 client 应通过 `WithLanguage(ctx, ...)` 按请求覆盖；原 `ctx` 不受影响。客户端默认值是可选项，不得修改 `NewClient` 既有签名。语言头可本地化部分属性名，但不能承诺所有错误正文都是中文。测试见 `client_language_test.go` 和 `transport/client_test.go`。

## 5. 验证与发布清单

```sh
go test gen.go gen_order_test.go
go run scripts/cli_metadata.go
env -u OZON_CLIENT_ID -u OZON_API_KEY go test ./...
git diff --check
```

生成的 `service_test.go` 在设置了 `OZON_CLIENT_ID` 和 `OZON_API_KEY` 时可能访问真实接口；普通回归测试务必先移除这两个变量。按需单独运行 `product/attributes_v4_test.go`、`report/cash_flow_test.go`、`returns/legacy_rfbs_test.go` 和根目录的 `deprecation_test.go`。检查同一份 Swagger 重复运行 `go run gen.go` 后，生成文件字节不再变化。核对 `README.md`、`README_CN.md` 中的 API 覆盖说明；如有接口/模型数或服务表，也要同步更新。

可将第一次生成后的跟踪文件差异保存到临时文件，再运行一次生成器并比较。这个检查会覆盖 `types.go`、`service.go` 和 `service_test.go`：

```sh
git diff -- . ':!origin/swagger.json' > /tmp/ozon-first-generation.diff
go run gen.go
git diff -- . ':!origin/swagger.json' > /tmp/ozon-second-generation.diff
cmp /tmp/ozon-first-generation.diff /tmp/ozon-second-generation.diff
```

发布前逐项回答：新增路径是否有方法；消失/改名的旧公开方法是否保留或明确说明；废弃方法是否有独立 `Deprecated:` 段落；公开 client 初始化方式和语言按请求切换是否仍兼容；V4 商品特征三种响应形状是否仍能解码。通过 PR 合并后，版本 tag 指向合并提交。不要把用户已有的本地改动混入提交。
