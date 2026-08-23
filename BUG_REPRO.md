# Bug

批量接收人中间出现空值后，请求无法结束，后面的有效用户也未发送。

# Trigger

按“有效用户、空用户、有效用户”的顺序提交批次，并等待请求超时。

# Error

`batch handler did not return after request timeout`
