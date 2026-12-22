# 上游能力与参数覆盖

## 基线与证据

静态核对基线为 [MetaCubeX/mihomo af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0](https://github.com/MetaCubeX/mihomo/tree/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0)。以下为本次核对的源码片段。没有运行该内核，未指定 OpenWrt 发布版本、构建标签或目标机型。在线 [控制 API 文档](https://wiki.metacubex.one/api/) 只辅助解释，发布前应以锁定源码、构建选项和实机复验为准。

| 证据 | 设计推论与待测项 |
|---|---|
| [Selector](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/adapter/outboundgroup/selector.go#L103-L112) 找不到目标会取首项 | 固定引用仅生成已确认的唯一目标，缺失先隔离后显式拒绝。仍需测存量会话 |
| [入站公共字段](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/listener/inbound/base.go#L93-L119)、[指定出站](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/tunnel/tunnel.go#L324-L332)、[子规则缺失](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/tunnel/tunnel.go#L720-L728) | 先解析 proxy，子规则缺失可能走全局规则。拒绝含糊的绑定及失效引用，测试模式切换 |
| [TUN Listener](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/listener/inbound/tun.go#L15-L68)、[配置结构](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/config/config.go#L217-L345) | 监听器使用 inbound 标签，根配置有独立 YAML 定义。地址表属于当前 TUN Listener。平台专属项按标签和运行证据逐一核对 |
| [路由入口](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/hub/route/server.go#L119-L145)、[选择](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/hub/route/proxies.go#L23-L36)、[集合](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/hub/route/provider.go#L16-L31) | 计划通过 GET /version 获取版本，已有策略组切换评估 PUT /proxies/{name}，受控本地集合刷新评估 PUT /providers/proxies/{name}。先校验候选并确认集合来自管理器，禁止内核自行获取同一不可信订阅 |
| [配置入口](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/hub/route/configs.go#L24-L54)、[应用顺序](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/hub/executor/executor.go#L84-L123)、[监听器更新](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/listener/listener.go#L627-L654) | 适配的运行字段才尝试 PATCH /configs，结构变化按实例合并 PUT /configs。内部增量实现不视为独立 Listener 增删 API。重载会暂停处理，监听失败可继续其他项。回查 PID、版本、设备、地址、netifd 状态、引用与实际出口 |
| [启动参数](https://github.com/MetaCubeX/mihomo/blob/af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0/main.go#L61-L75) | 独立工作目录、配置路径或启动参数改变时评估重启。全机内核替换走统一升级事务。禁止从订阅转入启动脚本或控制参数 |

## 图形化验收方法

[字段描述](../../contracts/mihomo/fields.v1.json) 以提交、平台、原生路径、具体类型和条件为身份，记录维护页、默认值、验证、控件、应用方式和证据。当前 `default: null` 表示没有已核对的内核默认值。地址列表数量属于样例限制。`demo` 只表示开发流程覆盖。`pending` 是代表性缺口，完整清单以[基线 §4–5](../requirements/v0.5.md) 为起点继续细分。

| 字段类别 | 当前证据 | V1 待交付 |
|---|---|---|
| 列表 `listeners[].inet4-address` | CIDR 逐行增删、冲突提示、保存回读 | 取消设置、目标配置回读和设备地址核验 |
| 引用 `listeners[].proxy` | 按来源和稳定 ID 选择固定节点 | 组与链、别名映射和真实出站验证 |
| 引用 `listeners[].rule` | 只有模型约束 | 子规则选择、存在性、优先级及回退测试 |
| 标量 `mtu`、`auto-route` | 清单待适配 | 分别区分未设置、零、关闭，显式开启前展示影响 |
| 有序映射 `dns.nameserver-policy` | 清单待适配 | 行编辑、排序与解析顺序核验 |
| 协议嵌套 `proxies[].xhttp-opts.headers` | 清单待适配 | 条件控件、切换确认与其他协议语义保持 |

1. 固定上游提交、目标平台、编译开关和内核校验值。用 Go AST 扫描根结构、递归嵌套、标签、协议分支、规则、命令行与控制路由。补充自定义解码器、默认值、别名和平台条件审查。此扫描器尚待实现。与上一版按路径和条件比较新增、移除、类型与默认变化，未分类项阻止升级。
2. 分别记录可保留、可编辑、可应用、实机验证四列。平台或构建排除须有源码位置和构建证据。例如源码给 recvmsgx 标注 Darwin 专用，先列待核实，未经目标构建确认不得从分母删除。未适配或仅能导入的适用项计为缺口。
3. 按控件注册表和条件生成页面。对有意义的可选值以显式存在标记或指针表达，编码时仅省略未设置。不能用零值或空字符串推断缺省。顺序有意义的映射以有序条目处理。完整导入保存原树与未知字段，报告缺口，仅修改受管路径。
4. 每项建立从搜索、添加、编辑、清除、错误定位、保存、重开到内核行为的记录。以通过全部步骤的适用字段数除以适用字段总数。目标为 100%，分母未核定前不报完成百分比。
