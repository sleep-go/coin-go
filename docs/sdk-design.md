# SDK 设计评估与演进路线

结论：保留现有导入路径，以端点为单位补契约测试，逐步把 REST、WebSocket API 和行情推流的职责拆开。不要用一个交易所通用接口重写整个项目。

## 现有设计的取舍

| 设计 | 处理 | 理由 |
| --- | --- | --- |
| Spot / USDⓈ-M Futures / TronGrid 按产品分包 | 保留 | 端点、签名、错误体和连接规则不同；产品包拥有自己的协议模型，不应假定可以互相替代。 |
| 每个端点一个 builder | 兼容保留 | 有大量可选字段的请求可继续用链式 API。独立的简单查询只需要具体请求/响应类型；新端点不默认再加一层只有一个实现的接口。 |
| 请求对象内嵌 `*binance.Client` | 旧类型暂留，新实现组合 | 新请求用私有 `client` 字段，只暴露自己的 API，不把底层客户端方法提升到端点类型。 |
| REST 和 WebSocket 同用一个请求模型 | 逐步拆内部编码 | REST 表单/查询使用字符串；WS JSON 有整数、布尔值和数组，签名输入也不等同于 URL 编码。只共享真正一致的签名算法，不共享协议编码。 |
| `binance.Client` 同持有 HTTP 配置和不同的 WS 状态 | 保留兼容入口，后续分离所有权 | REST 客户端可复用 HTTP 连接池；WS API 和推流各有连接、取消与关闭的责任。未来以新增类型的方式迁移，不必移除旧入口。 |
| `pkg/utils.ParseHttpResponse` 做 Binance 错误解析 | 不当成跨产品通用层 | 保持现有导入可用。新增代码只在 Binance 侧复用该行为；TronGrid 的错误包络和 context 演进单独处理。 |

## 兼容演进

1. 已先收敛 Binance 客户端构造逻辑。新代码用 `NewRSAClient` / `NewEd25519Client` 处理密钥文件错误；原来的构造函数仍可调用，失败仍按历史行为 panic。注入 HTTP 客户端继续使用现有配置；在共享客户端之前完成配置。
2. 优先建立端点清单，逐项核对方法、路径、鉴权、可选参数、JSON 类型、错误体。新增端点至少覆盖本地成功响应、服务端失败、关键参数类型；用 `int64` 表示新增接口上的时间戳/数字 ID，高精度价格和数量保留字符串，避免浮点精度损失。
3. 按协议隔离职责：先覆盖 REST 签名和 WS 报文契约，再把新配置限制在具体客户端；只有出现真实替换需求时才在消费方定义小接口。WS 断线后不自动重放可能已执行的操作。
4. 有兼容破坏的变更（删除公开字段、改响应类型、移动包）放到单独版本决策。先给替代入口与迁移示例，不为了统一命名一次性改全库。

可参考 [Go Code Review Comments：Interfaces](https://go.dev/wiki/CodeReviewComments#interfaces)、[Go 模块布局](https://go.dev/doc/modules/layout) 和 [Binance 开发者文档](https://developers.binance.com/en/docs/introduction)。
