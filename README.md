# MihomoWrt

面向 OpenWrt 的独立 Mihomo 管理界面。当前是 **第 0 阶段可运行开发样例**。浏览器请求真实的 Go 管理 API，Mihomo 和 OpenWrt 均由内存模拟器代替。没有流量转发、远程下载、系统路由、DNS、防火墙或进程管理操作。

## 三分钟体验

在 Linux 或 macOS 准备 Go 1.26.12、Node.js 24.24.0（含 npm）、GNU Make 和 POSIX shell。首次安装需要访问 Go 模块代理及 npm。以普通用户在仓库根目录运行。

```sh
make deps
make dev
```

打开 [本机管理页](http://127.0.0.1:8787)。端口冲突可用 `make dev PORT=8788`。静态资源和 API 同源，停止用 Ctrl+C。需要热更新时保持管理服务运行，在另一个终端执行 `npm --prefix web run dev`，通过 Vite 打印的回环地址访问，默认代理端口 8787。不要暴露到局域网。

1. 选择生产实例。WAN2 固定引用订阅 A 的「香港 01」，已绑定 A、B。展开两个订阅查看同名节点的不同 ID 后缀。WAN3 从两个来源筛选「东京」。切到测试实例可看到 WAN4 和 WAN5。
2. 给 WAN2 添加 `192.0.2.1/30`，保存后刷新页面核对。试填 `172.19.3.2/30` 会与测试实例 WAN4 冲突。重置返回上次读到的值。
3. 留在 WAN2，选择「移除『香港 01』」对应的样本，点击「替换并同步」。只触发一次来源替换，后端自动完成同步。B 仍有同名节点，WAN2 进入「已停用 · 等待手动选择」。检查变更原因和两个实例的重载次数。
4. 恢复原始样本，原节点回到候选列表，停用仍在。停止并重启服务也应保持。手动选择有效节点并点击「重选并模拟验证」才恢复。选择新增东京节点后 WAN3 候选增至三个，重复同步不再重载。损坏样本会报错，继续使用上次有效数据。

默认使用 `.run/demo.json` 记录已接受的本地样本、用户设置与停用标记。仅允许单个服务进程独占一个文件。不会自动覆盖损坏或未知版本。需要独立演示可在构建后运行 `./build/manager -state .run/another.json -port 8789`。不要拿旧检查点覆盖现用文件。未保存的表单随切换、重新读取或成功同步重建。

## 工程入口

| 命令 | 用途 |
|---|---|
| `make deps` | 锁定安装前端依赖并下载 Go 模块。依赖缓存就绪后测试无需真实服务 |
| `make generate` | 从 OpenAPI 和字段清单更新 TS 类型、控件参数、Go 限制 |
| `make fmt` / `make check` | 格式化或只读检查，包括 gofmt、vet、模块校验、包边界、类型和生成差异 |
| `make test` | Go、前端校验单元测试及真实进程 HTTP 契约测试，使用临时状态和随机回环端口 |
| `make test-race` | 开发机竞态检测，需支持该模式的 Go 平台与 C 编译器 |
| `make build` | 生成 `build/manager` 与 `web/dist/`，不含 Mihomo 内核 |
| `make browser` | 用 Chromium 对构建结果执行页面回归 |
| `make stage ARCH=arm64` | Linux 交叉编译，生成开发用目录树。尚无原生安装包 |
| `make clean` | 清理构建产物，保留本地状态 |

首次浏览器测试前运行 `node web/node_modules/playwright-core/cli.js install --only-shell chromium`，或给 `CHROMIUM_PATH` 指定兼容的 Chromium 可执行文件。CI 同样调用上述命令。

## 范围和索引

- [产品基线 v0.5](docs/requirements/v0.5.md) 为原文，优先级不变。[阶段边界](docs/requirements/scope.md) 区分确认项、建议和待决事项。
- [架构与目录](docs/architecture/overview.md) · [同步、故障和恢复](docs/architecture/recovery.md) · [上游与图形化验收](docs/architecture/compatibility.md) · [验证和自审](docs/architecture/review.md)
- [决策记录](docs/adr/README.md) · [管理 API](contracts/openapi/manager.json) · [字段描述](contracts/mihomo/fields.v1.json) · [OpenWrt 边界](packaging/openwrt/README.md)

只使用随仓库提供的合成样本。演示不提供身份认证、真实流量保护或掉电保证。服务只监听 IPv4 回环，禁止将其反向代理给其他用户。V1 仍需覆盖目标平台全部可用参数，当前两个控件只验证工程路径。
