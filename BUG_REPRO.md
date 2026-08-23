# Bug

三条短信连续投递时第三条耗尽租约，摘要丢失前两条成功，结束后仍有活动租约。

# Trigger

使用容量为 2 的租约池顺序发送三条消息，然后读取报告、下游数量和活动计数。

# Error

`three-message batch returned error: delivery lease pool exhausted`
