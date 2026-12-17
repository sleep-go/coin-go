# 币安接口清单：基线与核对方式

2026-12-17 查阅 [Binance API Reference](https://developers.binance.com/en/docs/catalog) 时，目录列出 38 个产品、1,139 项操作，包含 REST、WebSocket API 和市场流。按产品记录的[官方目录快照](../tools/binance-catalog/products.tsv)中，`catalog_slug` 对应 `https://developers.binance.com/en/docs/catalog/{slug}/api/rest-api`。各产品的文档和使用权限可能随时变化。

单独核对 [Binance 官方 Go connector 的固定提交](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0) 可得到 27 个客户端包、969 项操作（784 REST、85 WS 请求、100 条流）。这里有 13 项 Mining、1 项 CMS 不在上述目录内。其余 25 个产品共列出 955 项；Wallet 为 50 项，而目录为 51 项；另有 13 个目录产品未映射到该 Go 快照的客户端包。数量相等并不代表各接口、参数或响应已逐个对应。以上均是**参考源统计，并非 coin-go 原生实现数量或联调结果**。

## 重建可核对的清单

需要 Git 和 Python 3.9+，不需要 API Key。只读取本地 Git 对象，不执行下载的代码；也不会向交易所发送请求。

```sh
git clone https://github.com/binance/binance-connector-go.git /tmp/binance-connector-go
cd tools/binance-catalog
python3 -B -m unittest
python3 -B inventory.py /tmp/binance-connector-go > /tmp/binance-operations.tsv
```

输出按客户端、协议/HTTP 方法、请求路径或流模板排序，包含上游方法名和对应文档 URL。工具把每个生成方法的文档与实际执行方法、路径字面量做交叉核对；匹配失败或键重复就退出。标准错误单独输出数量差异，便于优先检查未映射的产品。工具并不验证权限、签名、参数、服务端响应、断线恢复或资金操作；验收必须另行核对这些行为。更新版本时应同时复核官方目录、固定提交和生成器格式。
