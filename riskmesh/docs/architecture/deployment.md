# 本地部署拓扑

```text
Docker Compose
├─ mongodb          单节点 rs0
├─ kafka            KRaft 单节点
├─ influxdb         InfluxDB 3 Core
├─ redis
├─ minio
├─ influxdb-init / kafka-init
├─ api-gateway
├─ incident-service
├─ user-service
├─ risk-service
├─ market-service
├─ im-gateway
├─ im-service
└─ voice-orchestrator
```

`voice-orchestrator` 使用 MongoDB 保存外呼任务，默认注入可替换的内存 Provider；生产环境替换为电话/AI Provider 即可独立部署。FreeSWITCH、Prometheus、Grafana、Loki、Tempo 仍属于后续基础设施。

生产/性能环境应将 Kafka、MongoDB、Risk、Gateway 分离部署，并为事件延迟、Kafka lag、Mongo replication lag、Influx sink backlog、WebSocket queue 建立独立指标和压测报告。

User Service 的 Kubernetes 基线位于 `infra/k8s/user-service.yaml`：默认 3 个副本、滚动更新、PDB、HPA、readiness/liveness；服务不依赖本地会话粘滞，可由 gRPC/HTTP Service 负载均衡。
## IM deployment

`im-service` has a Compose entry on ports `8086/9096` and a three-replica Kubernetes baseline in `infra/k8s/im-service.yaml`. It depends on MongoDB, Kafka, and `user-service`; the WebSocket gateway connects to its gRPC endpoint. The cluster Compose override removes host port conflicts and sets three replicas for both IM components. Each gateway replica uses its own `im.events` consumer group so it can route events to its local connections; a shared external gateway/fan-out layer can be added later if the ingress requires it.

`voice-orchestrator` has an independent Compose entry on `8087` and a three-replica Kubernetes baseline in `infra/k8s/voice-orchestrator.yaml`.
## Cache runtime

Compose starts Redis before User Service when `REDIS_ENABLED=true`. Kubernetes deployments should provide the Redis address and enable the same cache settings. L1 is intentionally process-local; cross-replica invalidation is delivered by Redis Pub/Sub, while short L1/L2 TTLs bound stale data during Redis or process failures.
