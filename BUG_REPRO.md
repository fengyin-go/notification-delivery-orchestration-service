# Bug

异步投递请求取消后仍持续重试，服务关闭等待超时。

# Trigger

让 webhook 持续返回临时错误，在第一次调用后取消请求，再执行带 50ms 截止时间的关闭。

# Error

`shutdown after cancellation: context deadline exceeded`
