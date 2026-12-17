# 可选模块：Binance 官方 Go 客户端适配

这里是独立的 Go 1.26+ 模块，不是根模块的直接依赖。它对每个产品暴露官方客户端的具体类型，保留官方的方法、响应、错误和鉴权配置；**没有**把上游客户端的每个方法重写为 coin-go 自有接口。只需导入使用的产品子包。继续使用原生 SDK 的项目不必引入这里的依赖。

## 使用

在应用项目中执行以下命令，把 `COMMIT` 换成包含本模块的远程提交或本模块版本号。根模块的版本标签不代表此子模块的版本。

```sh
go get github.com/sleep-go/coin-go/binance/official/spot@COMMIT
```

下面是读取公共服务器时间的示例。构造函数本身不会联网；调用 `Execute` 才发起请求。默认使用相应产品的**生产**地址。示例显式指定现货测试网，避免误用主网。

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/binance/binance-connector-go/common/v2/common"
    "github.com/sleep-go/coin-go/binance/official/spot"
)

func main() {
    c, err := spot.NewREST(common.WithBasePath(common.SpotRestApiTestnetUrl))
    if err != nil {
        log.Fatal(err)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    r, err := c.GeneralAPI.Time(ctx).Execute()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(r.Data.GetServerTime())
}
```

- REST 配置使用 `common.WithBasePath`，WebSocket 请求及市场流分别使用 `common.WithWsAPIBasePath`、`common.WithWsStreamsBasePath`。仅允许 HTTPS / WSS 或本机回环 HTTP / WS。给自定义地址配置凭据前先确认接收方。调用者需要显式连接 WebSocket 并在用完后关闭。
- 每次构造都创建独立配置，并复制自定义 HTTP 请求头。本模块强制关闭上游 REST 应用层自动重试，即使传入 `common.WithRetries` 也不会重试。超时不能证明订单未执行，先核对状态再决定是否重发。
- 适配器不自动加载密钥。签名、账户权限、地区可用性、WebSocket 重连及事件分发规则以具体上游产品文档为准。不要在日志中输出带签名的 URL、原始响应或凭据。
- [参考源与复现清单](../../docs/binance-sources.md)区分官方目录、Go connector 和本项目。构造器覆盖不等于逐接口联调。上游 Go 模块以 `d8eb5bac` 解析到的版本固定在 `go.mod`，并由 `go.sum` 校验；无本地替换。

## 产品入口

| 产品子包 | 构造函数 | 参考 |
| --- | --- | --- |
| [algo](./algo) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/algo) |
| [alpha](./alpha) | NewREST, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/alpha) |
| [c2c](./c2c) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/c2c) |
| [cms](./cms) | NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/cms) |
| [convert](./convert) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/convert) |
| [copytrading](./copytrading) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/copytrading) |
| [cryptoloan](./cryptoloan) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/cryptoloan) |
| [coinm](./coinm) | NewREST, NewWS, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/derivativestradingcoinfutures) |
| [options](./options) | NewREST, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/derivativestradingoptions) |
| [portfolio](./portfolio) | NewREST, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/derivativestradingportfoliomargin) |
| [portfoliopro](./portfoliopro) | NewREST, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/derivativestradingportfoliomarginpro) |
| [usdm](./usdm) | NewREST, NewWS, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/derivativestradingusdsfutures) |
| [dualinvestment](./dualinvestment) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/dualinvestment) |
| [fiat](./fiat) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/fiat) |
| [giftcard](./giftcard) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/giftcard) |
| [margin](./margin) | NewREST, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/margintrading) |
| [mining](./mining) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/mining) |
| [pay](./pay) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/pay) |
| [rebate](./rebate) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/rebate) |
| [simpleearn](./simpleearn) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/simpleearn) |
| [spot](./spot) | NewREST, NewWS, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/spot) |
| [staking](./staking) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/staking) |
| [stocks](./stocks) | NewREST, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/stocks) |
| [subaccount](./subaccount) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/subaccount) |
| [viploan](./viploan) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/viploan) |
| [w3wprediction](./w3wprediction) | NewREST, NewStreams | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/w3wprediction) |
| [wallet](./wallet) | NewREST | [上游](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/wallet) |

## 离线验收

根目录的 `go test ./...` 不包含嵌套模块。依赖下载后在此目录单独执行：

```sh
GOWORK=off go mod verify
GOWORK=off go test -race -count=1 ./...
GOWORK=off go vet ./...
```

测试构造全部产品入口，并对现货时间查询使用本机 HTTP 服务检查路径、解析、错误、重试次数和请求头隔离。没有向交易所发单、划转或连接线上 WebSocket。
