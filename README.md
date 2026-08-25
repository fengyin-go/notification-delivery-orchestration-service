# 通知推送（notification）

纯 Go 标准库实现的通知推送后端服务。零第三方依赖，开箱即跑。

## 功能特性

- **渠道管理**：管理 email/sms/push/webhook 四类通知渠道，支持启用/禁用。
- **模板管理**：带 `{{占位符}}` 的通知模板，支持渲染与占位符提取。
- **订阅管理**：用户按渠道订阅通知，同一用户+渠道唯一。
- **通知发送**：选模板+渠道+用户发送，渲染模板生成通知记录，状态机（pending → sent/failed）。
- **投递编排**：按请求生命周期派发外部消息，临时失败可重试，保存隔离的投递快照。

## 技术栈

- Go 1.22+，仅使用标准库 `net/http`
- 标准工程分层：`cmd` / `internal`（app/config/model/store/service/handler）/ `pkg`
- 内存存储，线程安全（`sync.RWMutex`）

## 运行

```bash
# 在 origin/ 目录下
go run ./cmd/server

# 或指定端口
PORT=9090 go run ./cmd/server
```

服务默认监听 `:8080`。环境变量：`PORT`、`ADDR`、`MAX_PAGE_SIZE`、`MAX_RETRY`、`LOG_LEVEL`。

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/channels` | 创建渠道 |
| GET | `/api/channels` | 分页查询渠道（`type`/`keyword`） |
| GET | `/api/channels/{id}` | 获取渠道详情 |
| PUT | `/api/channels/{id}` | 更新渠道 |
| DELETE | `/api/channels/{id}` | 删除渠道 |
| GET | `/api/channels/stats` | 渠道统计 |
| POST | `/api/templates` | 创建模板 |
| GET | `/api/templates` | 分页查询模板（`type`/`keyword`） |
| GET | `/api/templates/{id}` | 获取模板详情 |
| PUT | `/api/templates/{id}` | 更新模板 |
| DELETE | `/api/templates/{id}` | 删除模板 |
| POST | `/api/templates/{id}/render` | 渲染模板 |
| POST | `/api/subscriptions` | 创建订阅 |
| GET | `/api/subscriptions` | 分页查询订阅（`user_id`/`channel_id`） |
| PUT | `/api/subscriptions/{id}` | 更新订阅（启用/禁用） |
| DELETE | `/api/subscriptions/{id}` | 删除订阅 |
| GET | `/api/subscriptions/users` | 订阅某渠道的用户列表（`channel_id`） |
| GET | `/api/subscriptions/channels` | 用户订阅的渠道列表（`user_id`） |
| POST | `/api/notifications/send` | 发送通知 |
| POST | `/api/notifications/send-subscribers` | 向订阅某渠道的全部用户发送 |
| GET | `/api/notifications` | 分页查询通知（`user_id`/`channel_id`/`status`） |
| GET | `/api/notifications/stats` | 通知统计（`user_id`） |
| GET | `/api/notifications/{id}` | 获取通知详情 |
| POST | `/api/notifications/{id}/sent` | 标记送达 |
| POST | `/api/notifications/{id}/failed` | 标记失败 |
| POST | `/api/notifications/{id}/retry` | 重试失败通知 |
| POST | `/api/deliveries` | 派发一条通知消息 |
| GET | `/api/deliveries/{id}` | 获取投递状态 |

统一响应结构：`{"code":0,"message":"ok","data":...}`。

## 测试

```bash
go test ./...
```
