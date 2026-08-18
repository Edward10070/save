# GoLand 本地启动

所有 `cmd/*/main.go` 都可以直接从 GoLand 启动，不需要把业务服务放进 Docker。
`pkg/config` 会根据服务名选择互不冲突的本机端口，环境变量仍然拥有最高优先级：
如果使用共享的 GoLand 环境文件，请不要设置全局 `HTTP_ADDR`/`RPC_ADDR`，让服务名默认值生效，或在每个 Run Configuration 中单独覆盖。

| 服务 | HTTP | gRPC |
| --- | ---: | ---: |
| api-gateway | 8080 | 9090 |
| incident-service | 8081 | 9091 |
| risk-service | 8082 | - |
| im-gateway | 8083 | - |
| market-service | 8084 | - |
| user-service | 8085 | 9095 |
| im-service | 8086 | 9096 |
| voice-orchestrator | 8087 | - |

本机模式默认连接：

- MongoDB：`mongodb://127.0.0.1:27017/riskmesh?replicaSet=rs0&directConnection=true`
- Kafka：`127.0.0.1:29092`，默认关闭；需要验证 Kafka 链路时设置 `KAFKA_ENABLED=true`
- Redis：`127.0.0.1:6379`，默认关闭
- User bootstrap token：本地环境默认为 `riskmesh-local-bootstrap`

如果只用 Docker 提供基础设施，可以启动 MongoDB、Kafka、Redis，业务服务全部从
GoLand 启动：

```powershell
docker compose up -d mongodb mongo-init kafka kafka-init redis
```

推荐启动顺序：`user-service` → `im-service` → `im-gateway`。GoLand 的 Run/Debug
Configuration 工作目录设置为项目根目录，入口分别选择对应的 `cmd/*/main.go`。
如需 Kafka 实链路，在三个相关服务的 Environment variables 中加入：

```text
KAFKA_BROKERS=127.0.0.1:29092;KAFKA_ENABLED=true
```

IM 网关启用跨实例在线状态时，在每个 `im-gateway` Run Configuration 中增加：

```text
REDIS_ADDR=127.0.0.1:6379;REDIS_ENABLED=true
```

浏览器开发模式默认允许本地跨域。生产环境请设置精确源：

```text
HTTP_ALLOWED_ORIGINS=http://127.0.0.1:5173,http://localhost:5173
```
