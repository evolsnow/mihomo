# sing-mux 定制源码

来源：`github.com/metacubex/sing-mux v0.3.14`。

原始模块校验值：`h1:9zVoa7TtpwUwi5Jm5f4hYpXSWP2au+om/nb9Z047TJs=`。

保留上游源码（含内嵌的 `http2/` 包）、测试和许可证。定制部分包括可配置的 h2mux 单流接收窗口（直接通过内嵌 `http2.Transport.MaxReceiveBufferPerStream` 和 `configFromTransport` 接线），以及窗口和连接复用测试。

因 `v0.3.14` 已内嵌 `http2` 包，不再需要 `net/http` `http.HTTP2Config` 桥接或 Go 1.24 版本限制。
