# Bug

已经取消的投递仍进入下游，持久化记录停在 `sending`。

# Trigger

创建已取消的请求上下文，再发起一次通知投递，随后检查下游消息和该投递记录。

# Error

`canceled dispatch returned <nil>, want context.Canceled`
