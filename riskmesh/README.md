# RiskMesh 后端基础建设

RiskMesh 是面向 24×7 数字资产市场的实时风险与可靠性事件控制面。本次实现对应 M0 架构骨架：后端 Go monorepo、服务边界、Canonical Event、MongoDB/InfluxDB/Kafka/Redis/MinIO 开发依赖、HTTP/Swagger、gRPC RPC、WebSocket Gateway 和最小 Incident 闭环。

## 服务拆分

| 服务 | 入口 | 职责 |
| --- | --- | --- |
| `api-gateway` | `cmd/api-gateway` | REST/JSON 控制面入口，调用内部 RPC |
| `incident-service` | `cmd/incident-service` | Incident 事实、生命周期、MongoDB 持久化、gRPC |
| `user-service` | `cmd/user-service` | 四类账号、用户存储、角色权限、单聊授权、HTTP/gRPC |
| `risk-service` | `cmd/risk-service` | keyed in-memory risk state，消费 Canonical Event |
| `market-service` | `cmd/market-service` | 市场事件接入/模拟器入口，发布到 Kafka |
| `im-gateway` | `cmd/im-gateway` | WebSocket 连接、Kafka 命令投递和按用户实时推送 |
| `im-service` | `cmd/im-service` | 单聊消息、会话分区持久化、消息类型标准化、已读游标和 Kafka 消费 |
| `voice-orchestrator` | `cmd/voice-orchestrator` | AI 外呼任务、可插拔 Provider、MongoDB 持久化和 Kafka 作业事件 |

数据边界遵循文档：MongoDB 保存业务事实和协作状态，InfluxDB 保存近期时序，Kafka 是事件流与回放边界，Redis 是短期热状态；Risk Service 的实时计算不查询数据库。

## 快速启动

```bash
docker compose up --build
```

启动后：

- REST/Swagger UI: <http://localhost:8080/swagger>
- User Service Swagger UI: <http://localhost:8085/swagger>
- User Service OpenAPI: <http://localhost:8085/openapi.yaml>
- OpenAPI 文档: <http://localhost:8080/openapi.yaml>
- Incident Service health: <http://localhost:8081/healthz>
- IM Service Swagger: <http://localhost:8086/swagger>
- IM WebSocket: `ws://localhost:8083/ws?recipientUserId=usr_bob` with `X-Actor-User-ID`
- Voice Orchestrator Swagger: <http://localhost:8087/swagger>
- InfluxDB: <http://localhost:8181>
- MinIO Console: <http://localhost:9001>

服务默认使用 Docker Compose 内网地址；本地直接运行时可复制 `.env.example` 为 `.env`，并将 `MONGO_URI`、`KAFKA_BROKERS` 改为本机地址，或设置 `KAFKA_ENABLED=false`。

## API 示例

```bash
curl http://localhost:8080/api/v1/incidents

curl -X POST http://localhost:8080/api/v1/incidents \
  -H 'Content-Type: application/json' \
  -d '{"type":"VENUE_DEGRADATION","severity":"P2","title":"Demo venue degraded"}'

# Risk-system trigger boundary; this is also available as POST /api/v1/incidents/trigger in Swagger.
curl -X POST http://localhost:8080/api/v1/incidents/trigger \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: trigger-demo-1' \
  -d '{"source":"swagger","traceId":"trace-demo-1","correlationId":"corr-demo-1","type":"BTC_HEDGE_DEGRADATION","severity":"P1","scopeType":"PORTFOLIO","scopeId":"PF-BTC-MAIN","visibility":"PRIVATE","riskCategory":"MARGIN_RISK","impactScore":91,"titleKey":"incident.btc.hedge_degradation","summary":"BTC hedge execution is degrading","title":"BTC Hedge Degradation","relatedSignalIds":["SIG-1","SIG-2"],"relatedEventIds":["EVT-1"],"correlationFingerprint":"BTC|window-1"}'
```

当前实现包含 `frontend/` Electron IM 客户端；市场真实 Connector、完整 Risk Rule DSL、On-call 通道和真实电话 Provider 仍通过接口预留，后续沿 `api/proto`、`pkg/events` 和各服务边界扩展。

## User Service 账号模型

User Service 支持四种互斥账号类型：

- `ADMIN`：租户管理员，拥有完整用户、角色、权限和 IM 管理能力
- `NORMAL`：普通用户，默认可读写单聊和读取系统提示
- `INTERNAL`：内部人员，额外拥有用户读取和单聊管理权限
- `SYSTEM`：系统账号，例如 Risk Service，用于发送系统提示和事件通知，不允许管理角色或用户

首次创建管理员可在本地使用 `USER_BOOTSTRAP_TOKEN` + `X-Bootstrap-Token`；生产环境必须替换为正式认证上下文，不能继续信任开发 Header。

User Service 为无状态服务，MongoDB 保存事实，单 Pod 权限缓存只按 User version/TTL 加速读取。Kubernetes 集群基线见 `infra/k8s/user-service.yaml`，默认 3 副本并支持 HPA。

Docker Compose 单机验证使用 `8085/9095` 端口；需要在 Compose 网络内启动多副本时使用：

```bash
docker compose -f docker-compose.yml -f docker-compose.cluster.yml up -d --build --scale user-service=3 user-service
```
## Electron IM 前端

IM 前端位于 `frontend/`，采用 Electron 主进程 + 安全 preload + 原生渲染层架构。渲染层通过 HTTP/WebSocket 连接后端，并使用 IndexedDB 缓存会话、消息和已读游标，支持桌面端跨平台运行。

```bash
cd frontend
npm install
npm run dev
```

前端默认连接 `127.0.0.1:8086` 的 IM HTTP 服务和 `127.0.0.1:8083` 的 WebSocket Gateway，可在右上角连接设置中修改租户、当前用户和联系人。

前端也支持浏览器运行：

```bash
cd frontend
npm run web
```

然后访问 <http://127.0.0.1:5173>。浏览器使用原生 Fetch、WebSocket 和 IndexedDB，Electron preload 仅用于桌面端配置持久化。

## GoLand 本地启动

后端服务可以直接从 GoLand 启动，不需要运行 Docker 业务容器。服务会按服务名使用独立的本机端口，MongoDB 等基础设施仍可由 Docker 提供。启动顺序和环境变量见 [GoLand 本地启动](docs/development/goland.md)。

## IM Service

The backend includes a stateless `im-service` (`8086` HTTP/Swagger, `9096` gRPC) and an `im-gateway` WebSocket entrypoint (`8083`). IM supports one-to-one conversations only. With Kafka enabled, the gateway publishes `IMSendMessageRequested`, `IMMarkReadRequested`, and `IMRetractMessageRequested` to `im.commands`; `im-service` consumes those commands, atomically allocates `serverSeq`, persists the canonical message/read cursor in MongoDB, and publishes `IMMessageSent`, `IMMessageRetracted`, `IMReadUpdated`, or `IMMessageRejected` to `im.events`. Each gateway replica consumes `im.events` and routes durable results to its local sender/recipient connections.

Use `X-Actor-User-ID` for the local development boundary. A WebSocket connection is opened with `recipientUserId`, for example `ws://localhost:8083/ws?recipientUserId=usr_x`; send `{"type":"TEXT","clientMessageId":"client-1","payload":{"body":"hello"}}`. The HTTP API and Swagger document are available at <http://localhost:8086/swagger> and <http://localhost:8086/openapi.yaml>.

Supported message types are `TEXT`, `VOICE`, `IMAGE`, `VIDEO`, `RICH_TEXT`, `QUOTE`, and system notification types `SYSTEM_NOTICE`, `FRIEND_REQUEST`, `FRIEND_ACCEPTED`, and `SYSTEM_NOTIFICATION`. The normalized content envelope also carries `@` mentions, quote metadata, message `status`, and a per-message `read` projection derived from the monotonic read cursor. Server sequence allocation is atomic per conversation; retries with the same client message ID are idempotent, and recall uses a logical `RETRACTED` transition. See [IM architecture](docs/architecture/im.md).

The Docker-backed IM end-to-end tests are opt-in and create isolated users and real MongoDB records. With the local Compose stack running, execute `RISK_MESH_IM_E2E=1 go test ./internal/service/im -run TestReal -count=1`; on a host connecting to the local single-node replica set, use `RISK_MESH_MONGO_URI=mongodb://127.0.0.1:27017/riskmesh?replicaSet=rs0&directConnection=true`.
## Storage and cache upgrade

MongoDB access is centralized in `pkg/mongostore`: one pooled client per service, generic typed repositories, shared transaction lifecycle, index creation, and duplicate/not-found helpers. User, IM, and Incident repositories now use this layer.

User reads use `pkg/cache` with L1 in-process memory, L2 Redis, and MongoDB as the source of truth. Cache invalidation is broadcast through Redis Pub/Sub so multiple service replicas evict their local L1; user updates use pre-delete, database mutation, post-delete, and delayed delete. Cache failures do not make the database write fail; L1/L2 TTLs provide recovery when Redis is unavailable.

## Second version IM client

The browser and Electron clients now start with real account authentication.
Registration creates a normal user, while login returns a stateless
signed access token. After authentication the client loads the current
friends and conversations, restores IndexedDB history, and opens a WebSocket
for the selected direct conversation. The Friends dialog supports user search,
direct friend creation, and opening a chat.

User service endpoints:

- POST /api/v1/auth/register
- POST /api/v1/auth/login
- GET /api/v1/auth/me
- GET /api/v1/users/search
- GET or POST /api/v1/friends

Set the same AUTH_SECRET on every user-service replica. For manual GoLand
startup, use the local service ports documented in docs/development/goland.md.

## Package layout

`cmd/` contains process entrypoints only. Reusable infrastructure lives in `pkg/`: application lifecycle, configuration, HTTP/Swagger, Kafka bus, events, cache, MongoDB, observability, and TSDB adapters. Business implementations live under `internal/service/`: User, IM, Incident, Market, and Risk; Incident's repositories are under `internal/service/incident/store`, and service RPC adapters are under `internal/service/rpc`. `internal/domain` contains internal cross-service domain contracts, while generated API contracts remain under `api/` and `gen/`.
