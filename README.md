# coin-go（币狗）

coin-go 是一个面向 Go 开发者的交易所 API 封装库。仓库包含 Binance 现货 REST 和 WebSocket 客户端、部分合约 REST 接口，以及单独的 TronGrid 封装。项目不是 Binance 官方 SDK，也不提供交易策略。

## 安装

当前源码要求 **Go 1.25.0 或更新版本**。本次 gRPC 和 `golang.org/x/net` 安全更新提高了最低 Go 版本；如果你的项目还在用 Go 1.22–1.24，请先升级 Go 再引用这版 SDK。 生产构建建议使用仍受支持且已更新安全补丁的 Go 版本，而不是最低可编译版本。

```sh
go get github.com/sleep-go/coin-go
```

上面的命令优先安装最新的正式版本标签，不一定包含 `main` 上刚合并的修复。需要试用主分支时，运行 `go get github.com/sleep-go/coin-go@main`；需要可复现的构建时，固定到具体版本或提交。

## 快速开始：无密钥访问现货公共接口

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/sleep-go/coin-go/binance"
    "github.com/sleep-go/coin-go/binance/spot/general"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    client := binance.NewClient("", "")
    if _, err := general.NewPing(client).Call(ctx); err != nil {
        log.Fatal(err)
    }
    log.Println("Binance Spot API reachable")
}
```

公共市场数据不需要 API 密钥。私有接口所需凭据应从环境变量或密钥管理服务读取，不要写进代码、测试、日志或 Issue。示例不会下单。

## 当前范围

| 模块 | 仓库中已有的实现 |
| --- | --- |
| Binance 现货 REST | 公共行情、账户查询、交易请求 |
| Binance 现货 WebSocket | 行情流、用户事件和部分 WebSocket API 请求 |
| Binance 合约 REST | 部分公共行情、账户和交易请求；覆盖不完整 |
| TronGrid | 部分账户、合约、资产与事件查询 |

各产品的具体覆盖和未验证项见 [Binance 接口覆盖清单](docs/binance-coverage.md)。上表不承诺覆盖全部接口或兼容所有线上变更。参考 [Binance 开发者文档](https://developers.binance.com/docs/zh-CN) 和 [Binance 模块说明](binance/README.md)。

RSA 或 Ed25519 密钥文件使用 `binance.NewRSAClient` 或 `binance.NewEd25519Client` 加载。这两个构造函数返回错误，不会因为缺少文件或格式不正确而中止进程。旧构造函数仍保留其原有调用方式。

## 开发和贡献

- [SDK 设计评估与兼容演进路线](docs/sdk-design.md)

- `go test ./...` 运行默认离线测试，不需要交易所密钥。
- `go test -race ./...` 在支持 Go 竞态检测的环境中检查默认测试覆盖到的并发路径。
- 已有的在线集成测试默认不运行。仅在理解各测试的网络请求和账户影响后，使用 `-tags=integration` 选择要运行的用例，不要对生产账户整套运行。合约测试读取 `BINANCE_FUTURES_TEST_API_KEY` 和 `BINANCE_FUTURES_TEST_SECRET_KEY`。
- 欢迎提交最小复现和 PR。请注明 Go 版本、涉及的接口和预期行为；不要附上真实凭据或账户数据。首次贡献可从增加离线回归用例开始。

## 许可证

[MIT](LICENSE)
