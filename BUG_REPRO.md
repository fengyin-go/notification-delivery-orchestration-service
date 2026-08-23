# Bug

不可用或崩溃的推送适配器只得到普通 500，投递状态残留为 `sending`。

# Trigger

分别使用 typed-nil 适配器和调用时 panic 的适配器提交投递，再读取已保存记录。

# Error

`transport failure status = 500, want 503`
