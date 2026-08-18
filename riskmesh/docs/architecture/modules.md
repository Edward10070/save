# RiskMesh 模块边界

RiskMesh 的业务模块按“可独立启动、可独立扩容、通过协议通信”组织。每个 `cmd/*` 都是一个独立进程，业务实现位于 `internal/service/<module>`，公共能力位于 `pkg/*`。

后端模块由 `pkg/module` 统一描述和管理：

- `module.Module` 统一生命周期：`Start`、`Stop`、`Health`。
- `module.Runtime` 负责按注册顺序启动、按逆序停止，并在启动失败时回滚已经启动的模块。
- `module.BuiltinRegistry` 记录服务依赖和能力边界，避免把 Mongo、Redis、Kafka 等基础设施混入业务模块依赖图。
- HTTP、gRPC、WebSocket 和 Kafka 消费者属于模块能力；服务之间只通过明确的 API/RPC/事件交互。

前端按职责拆分：

- `src/core`：配置、状态和纯函数，不能依赖 DOM。
- `src/modules`：认证、好友、会话、消息、设置等业务模块，只通过注入的 `state`、`client`、`db` 和回调协作。
- `src/ui`：DOM 查询、弹窗、提示和渲染，保留原型使用的 DOM 结构与 CSS。
- `src/app.js`：唯一的组合根，只负责创建模块、绑定跨模块事件和触发整体渲染。
- `src/api.js` 与 `src/db.js`：分别封装 HTTP/WebSocket 和 IndexedDB，业务模块不直接拼接请求或操作数据库连接。

因此 Electron 和浏览器共用同一套 `src` 代码；Electron 只提供桌面配置桥接，浏览器通过 `web-server.cjs` 直接加载相同页面。
