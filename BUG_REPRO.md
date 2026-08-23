# Bug

临时失败后的第二次投递成功，但迟到的旧结果把记录退回 `failed`。

# Trigger

让下游第一次返回临时错误、第二次成功，取得成功响应后再次查询同一投递。

# Error

`queried status = "failed", want delivered; error="temporary provider response arrived late"`
