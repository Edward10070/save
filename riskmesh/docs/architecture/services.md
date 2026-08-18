# RiskMesh 服务拆分（M0）

本拆分将控制面与数据面分开，服务之间通过 Canonical Event 和内部 RPC 协作。M0 只建立边界，不实现真实交易所连接、完整规则 DSL、通知渠道或前端。

## 服务边界

| 服务 | 所有权 | 对外协议 | 依赖 | 当前 M0 能力 |
| --- | --- | --- | --- | --- |
| `api-gateway` | REST 控制面入口 | HTTP/JSON + Swagger | `incident-service` gRPC | Incident REST 路由、健康检查、OpenAPI |
| `incident-service` | Incident、timeline、Outbox | HTTP/JSON + gRPC | MongoDB、Kafka | 创建/查询/ACK、乐观版本字段、事件发布 |
| `user-service` | 用户、账号类型、角色、权限 | HTTP/JSON + Swagger + gRPC | MongoDB、Kafka | 四类账号、内置/自定义角色、权限检查、单聊授权 |
| `risk-service` | keyed risk state | HTTP/JSON | Kafka | 消费 `market.normalized`，维护内存快照 |
| `market-service` | 市场标准事件接入 | HTTP/JSON | Kafka | 接受标准事件并发布 `market.normalized` |
| `im-gateway` | WebSocket session/连接路由 | HTTP/WebSocket | `im-service` gRPC、Kafka | Kafka 命令投递、历史回放、按用户定向推送 |
| `im-service` | 单聊消息、已读游标 | HTTP/Swagger + gRPC | MongoDB、User RPC、Kafka | 多类型消息、通知、引用/@at、幂等、已读和异步事件 |
| `voice-orchestrator` | AI 外呼 Call Job | HTTP/Swagger | MongoDB、Kafka、可插拔 Provider | 独立运行、任务状态、取消、持久化和作业事件 |

## 关键规则

1. `risk-service` 不读取 MongoDB/InfluxDB 计算每个 Tick；实时状态由 keyed state 管理，持久化通过 Kafka replay、snapshot 或异步 sink 演进。
2. `incident-service` 是 Incident 事实的唯一写入方；`api-gateway` 不直接访问 MongoDB。
3. 外部交易所或链节点的 JSON 不穿透到业务层，必须先转换为 `pkg/events.Envelope`。
4. Market 数据按 `venue|instrument` 分区；Account 按 `account`；Risk 按 `portfolio`；Incident 按 `incidentId`；IM 按 `conversationId`。
5. 用户身份只来自认证上下文或本地开发身份头；业务请求不携带租户字段。
6. `user-service` 不保存会话或 WebSocket 状态，MongoDB 是身份事实源；权限缓存只存在于单个 Pod 并按 User version/TTL 失效，因此可以水平扩展。

## 进程入口

```text
cmd/api-gateway/main.go
cmd/incident-service/main.go
cmd/risk-service/main.go
cmd/market-service/main.go
cmd/im-gateway/main.go
cmd/im-service/main.go
cmd/user-service/main.go
cmd/voice-orchestrator/main.go
```

共享契约位于 `pkg/events`、`api/proto` 和生成后的 `gen/incident/v1`。每个服务拥有自己的 `main`，方便 Docker/Kubernetes 单独扩缩容。
## IM implementation boundary

`im-service` is the single-chat source of truth. It validates the actor through `user-service` RPC, stores conversation metadata, bounded message buckets, idempotency records, and `im_read_cursors` in MongoDB, consumes `IMSendMessageRequested`/`IMMarkReadRequested`/`IMRetractMessageRequested` from `im.commands`, and publishes durable results to `im.events`. It atomically allocates `serverSeq`, appends to the corresponding bucket, and records client idempotency in one transaction; it derives `READ` from the monotonic cursor and applies logical `RETRACTED` transitions without changing message identity or sequence. `im-gateway` is stateless with respect to message data: it accepts WebSocket connections, asks `im-service` for the canonical conversation, replays recent history, publishes WebSocket input to Kafka, and routes durable results to local sender/recipient connections. There is deliberately no group/room creation API.
