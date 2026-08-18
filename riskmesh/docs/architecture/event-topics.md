# Canonical Event 与 Topic 基线

## Envelope

`pkg/events.Envelope` 是所有服务之间的最小稳定传输结构：

| 字段 | 说明 |
| --- | --- |
| `eventId` | 全局事件 ID；下游用于去重 |
| `eventType` | 例如 `MarketBboUpdated`、`IncidentTriggered` |
| `schemaVersion` | Payload schema 版本，不允许下游依赖交易所 JSON |
| `source` | Connector 或内部服务名 |
| `partitionKey` | Kafka 分区和局部顺序依据 |
| `eventTimeNs` | 源事件时间 |
| `receiveTimeNs` | Connector 接收时间 |
| `sequence` | 交易所 sequence/trade id（有则填） |
| `traceId` / `correlationId` | 端到端可观测和 Incident 关联 |
| `payload` | 版本化 Canonical payload |
| `rawReference` | 原始事件归档引用，不把大 Raw payload 塞进 Mongo |

## Topic

| Topic | Key | 语义 |
| --- | --- | --- |
| `market.raw` | `venue|instrument` | 原始元数据/归档边界 |
| `market.normalized` | `venue|instrument` | Trade/BBO/BookDelta |
| `account.events` | `account` | Order/Fill/Position/Balance |
| `chain.events` | `chain|address-group` | Block/Transaction/Transfer |
| `risk.signals` | `scope` | Risk Engine 输出 |
| `incident.events` | `incidentId` | Incident 状态和 timeline |
| `notification.jobs` | `incidentId` | 通知投递任务 |
| `im.commands` | `conversationId` | WebSocket 发给 IM Service 的发送/已读命令 |
| `im.events` | `conversationId` | IM 持久化结果、拒绝和已读更新 |
| `audit.events` | `aggregate` | 不可变审计副本 |
| `deadletter.events` | 原始 key | 无法处理事件 |

M0 的 `market-service` 和 `incident-service` 已使用上述契约发布事件，`risk-service` 已消费 `market.normalized`。其余 Topic 由 Compose 初始化，但暂不实现业务消费者。
