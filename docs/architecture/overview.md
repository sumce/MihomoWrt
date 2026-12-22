# 工程架构

## 边界与依赖

一个管理进程提供静态 WebUI 和版本化 HTTP API。开发时以受限的配置计划为终点。未来管理进程之外的 Mihomo 进程和 OpenWrt 网络平面归独立适配器对接，浏览器永远不持有控制器凭据。箭头表示源码依赖或跨边界调用。启动装配和静态文件分发省略连线。

```mermaid
flowchart TD
  UI["Vue 页面"] -->|"OpenAPI v1"| H["HTTP"]
  H --> A["应用用例与端口"]
  A --> S["订阅解析器"]
  A --> C["计划编译器"]
  A --> D["领域"]
  S --> D
  C --> D
  F["样本与检查点适配器"] --> A
  M["Mihomo 模拟器"] --> C
  O["OpenWrt 模拟器"] --> D
  H -->|"错误分类"| S
```

端口由使用方定义。Go 隐式接口使模拟执行器无须导入应用包。`cmd/manager` 选择具体实现。`scripts/boundaries.mjs` 通过 `go list` 验证生产依赖白名单，测试可通过外部测试包组合真实样本。Go 编译器拒绝循环导入。不得将系统操作放入领域、编译器、解析器或 HTTP。

## 物理目录与维护入口

| 仓库路径 | 实际职责和允许依赖 |
|---|---|
| `backend/cmd/manager/main.go` | 参数、日志、装配、固定回环监听、信号退出，可引用各适配器与传输层 |
| `backend/internal/domain/model.go` | ID、来源快照、绑定、选择、按来源查找、失效锁定。配置由用户拥有，节点快照由订阅拥有 |
| `backend/internal/domain/validate.go` | 全主机检查接口、设备、网段、控制地址与可写目录，引用生成的 `limits_gen.go`。只用标准库 |
| `backend/internal/subscription/parse.go` | 按白名单读取单文档 YAML、验证全部条目、标识与规范排序。依赖领域和 go.yaml.in/yaml/v3 |
| `backend/internal/compiler/plan.go` | 实例意图与快照生成只读目标，按顺序复制规则。只依赖领域 |
| `backend/internal/application/state.go` | 定义 Core、Guard、Store，持有唯一写状态，隔离查询副本和运行观察 |
| `backend/internal/application/sync.go` | 来源票号、候选重算、限制、按实例比较和部分失败重试 |
| `backend/internal/application/edit.go` | 带版本的表单保存、引用校验、验证后解除限制、写失败恢复 |
| `backend/internal/adapters/samples/fixtures.go` | 本地样本目录及两个实例种子。只允许固定文件名，依赖应用、解析和领域 |
| `backend/internal/adapters/checkpoint/file.go` | 单进程 JSON 检查点，依赖应用状态模型，读失败不会静默回到种子 |
| `backend/internal/adapters/mihomo/simulator.go` | 计划不变量与模拟内核回读，依赖编译器和领域 |
| `backend/internal/adapters/openwrt/simulator.go` | 按接口 ID 表示独立限制，只依赖领域，无系统命令 |
| `backend/internal/transport/http/` | `server.go` 控制来源、请求大小、白名单命令和错误，`dto.go` 只投影允许展示的数据 |
| `contracts/openapi/`、`contracts/mihomo/` | 管理接口与目标参数分别维护。前者不等同于 Mihomo API |
| `web/src/app/`、`web/src/layouts/` | Vue 入口、全局异常、页面快照与导航。只保存实例和接口 ID，派生当前对象 |
| `web/src/features/interfaces/` | `TunnelTable` 读状态，`TunnelEditor` 持有局部草稿，`SamplePanel` 替换样本并展示计划 |
| `web/src/schema/`、`web/src/api/`、`web/src/shared/` | 生成控件描述与客户端类型、手写即时校验和请求、无业务状态的来源标记。底层模块不反向引用页面 |
| `web/scripts/contracts.mjs`、`scripts/boundaries.mjs` | 生成与漂移检查、后端依赖检查 |
| `tests/fixtures/`、`tests/integration/` | 五个合成 YAML，临时管理进程、黑盒 HTTP 和浏览器场景。Go 测试及表单测试随包 |
| `packaging/openwrt/` | 交叉编译输出暂存及生产安装边界 |
| `docs/requirements/`、`docs/architecture/`、`docs/adr/` | 产品基线与范围、系统行为、决策与复审条件 |
| `Makefile`、`.github/workflows/ci.yml` | 本地和 CI 复用相同任务，不含发布动作 |

## 模型与扩展

- 一台主机最终只维护一个活动内核版本。每个实例独占进程、控制端点和工作目录。进程级 DNS、模式、缓存和日志级别禁止在接口页面伪装成独立配置。接口具有独立 ID、设备名、逻辑接口、地址、来源集合和策略。网段检查仅针对演示模型，按独占 IPv4 CIDR 和保守的监听通配冲突处理。
- `Binding` 描述指定出站、独立子规则或跟随实例。`Selection` 描述指定出站的固定引用或动态筛选。当前只编译指定出站，其他值明确报错。将来独立子规则要求规则模式且引用存在，仅写 `rule`。跟随实例省略两者。完整导入保留冲突原值，提示 `proxy` 优先并阻止不明确的应用。
- 生产新增编排图时在 `domain` 维护实例范围的组、链路和规则引用。编译前做三色 DFS，报告闭环路径、失效边和规则序号。固定中转失效使相应用途显式拒绝，保留规则位置。节点别名与中转按用途生成，不污染全局节点。动态候选为空也拒绝。当前规则只验证顺序，未实现规则匹配和图编辑器。
- 待真实需要后新增 `adapters/download`、`adapters/storage` 和版本化的输出编码器。HTTP 不读文件，下载器不解释规则，存储层不判断是否解锁。保留编译器固定输入，无磁盘、网络或时间依赖。
- 前端以服务器回读为准。请求期间禁止重复编辑，重选字段只有明确操作才提交。切换实例与成功同步会重建草稿。若要长期编辑，下一步按实例、接口和基础版本保存草稿，冲突提示合并，绝不把旧选择自动重放到新快照。
