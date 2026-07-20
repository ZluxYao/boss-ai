# Boss AI

本地岗位自动采集、规则预筛选、AI 分析和对比工具。面向 [BOSS 直聘](https://www.zhipin.com/) 求职场景，数据保存在本机，由你配置的模型完成岗位评估。

> **不做**自动登录、验证码处理、自动沟通和自动投递。采集范围由你设定，登录与安全校验始终由你本人在浏览器中完成。

## 功能特性

| 模块 | 能力 |
| --- | --- |
| 桌面客户端 | 基于 [Wails 3](https://v3.wails.io/) 的 Windows 应用，同时提供本地 Web 页面 |
| Browser Worker | Tampermonkey 油猴脚本自动发现本地端口，遍历搜索列表与岗位详情，持续上报在线状态 |
| 本地存储 | SQLite 岗位库，去重与详情增量补全；删除采集关联不会误删岗位与 AI 结果 |
| 规则筛选 | 工资、城市、关键词、实习/全职/兼职与状态筛选；全职按月薪 K、实习按元/天，不做日薪/月薪换算 |
| 薪资门槛 | 可选「最低档达标」或「最高档达标」，例如 `180-280元/天` 仅后者满足 `≥250` |
| AI 分析 | 通过 [Eino](https://github.com/cloudwego/eino) 接入 OpenAI-compatible 或 Anthropic；推荐等级、总分、五维评分、评价、投递建议与 JD 原文证据 |
| 任务管理 | 多批次合并选岗、同一岗位自动去重；分析任务可暂停、恢复、终止、重试失败项与删除 |
| 岗位对比 | 在岗位库中选择 2–5 个岗位横向比较 |

## 工作原理

```text
       Wails Desktop / Local Web UI
       配置搜索范围 · 启动任务 · 查看结果
                       │
                       ▼
┌──────────────── Local Go Service ─────────────────┐
│  采集任务队列  ←→  Collector Worker API            │
│  Ingest → 标准化 → 去重 → SQLite                   │
│              ├→ 规则筛选 / 排序                     │
│              └→ Eino → OpenAI / Anthropic API      │
│  REST + 静态资源，仅监听 127.0.0.1                 │
└───────────────────────┬───────────────────────────┘
                        │
                        ▼
┌──────────── 已登录的 BOSS 浏览器标签页 ────────────┐
│  Tampermonkey Browser Worker                       │
│  设置搜索 → 翻页 → 详情补全 → 异常时暂停           │
└────────────────────────────────────────────────────┘
```

- **Go 服务**是唯一业务后端，桌面与 Web 共用同一套 REST API。
- **油猴脚本**只执行本地服务下发的有界动作，不负责筛选与持久化。
- **硬条件**（薪资等）走确定性规则；AI 不参与基础数值判断。
- 默认端口 `17890`，占用时自动尝试 `17891–17894`；服务只绑定本机回环地址。

更完整的设计说明见 [docs/architecture.md](docs/architecture.md)。

## 安全与隐私

- 本地 API 仅监听 `127.0.0.1`，油猴通过本机访问令牌鉴权。
- 账号与密码只存在于你的浏览器会话中，客户端不保存登录凭据。
- 岗位库与筛选结果默认保存在本机配置目录。
- **仅在你主动发起 AI 分析时**，相关 JD 与偏好会发送到你配置的模型服务；使用本地兼容端点可保持离线推理。
- 不绕过验证码、风控或访问控制；检测到登录失效或页面校验时会暂停并等待人工处理。

## 快速开始

### 环境要求

| 用途 | 要求 |
| --- | --- |
| 运行已构建客户端 | Windows 10/11 |
| 浏览器采集 | Chrome / Edge + [Tampermonkey](https://www.tampermonkey.net/) |
| 从源码构建 | Go 1.25+、Node.js 22+、[Wails 3 CLI](https://v3.wails.io/) |

### 使用预构建产物

1. 运行 `bin/boss-ai.exe`（或你构建输出的可执行文件）。
2. 在客户端 **设置 → 油猴连接** 中点击「复制油猴脚本」，按 [油猴安装教程](docs/tampermonkey-guide.md) 安装到 Tampermonkey。
3. 在同一设置页复制访问令牌，于油猴菜单「配置 Boss AI 访问令牌」中粘贴。
4. 打开任意 `https://www.zhipin.com/` 页面，确认客户端顶部显示油猴在线（当前脚本版本 `v0.5.4`）。

升级应用后请同步覆盖 Tampermonkey 中的脚本，保证 Worker 版本与客户端一致。

### 从源码构建

```powershell
# 安装前端依赖
Set-Location frontend
npm install
Set-Location ..

# 运行测试
go test ./...

# 开发模式（热重载）
wails3 dev

# 构建 Windows 客户端
wails3 build
# 产物：bin/boss-ai.exe
```

也可使用项目根目录的 [Taskfile.yml](Taskfile.yml)：

```powershell
task build          # 构建当前平台
task dev            # 开发模式
task build:server   # 仅 HTTP 服务（无 GUI）
```

## 使用流程

1. **采集任务**：填写关键词与采集范围（岗位类型、城市、薪资规则、页数与岗位上限），点击「开始采集」。
2. **首次登录**：在打开的 BOSS 标签页完成登录；之后由油猴执行搜索、翻页与详情补全。
3. **采集结果**：左侧勾选一个或多个采集批次，按条件筛选并勾选要分析的岗位。
4. **AI 分析**：创建分析任务，在「AI 分析任务」中查看进度、排序结果与评价。
5. **岗位库**：查看全部岗位、最新 AI 结果，并选择 2–5 个岗位进行对比。

遇到登录、验证码或安全校验时，请在浏览器中手动处理；脚本会暂停并等待恢复。

## AI 配置

设置页支持两种协议：

| 协议 | 说明 |
| --- | --- |
| `OpenAI-compatible` | 填写 Base URL、API Key 与模型名，可接 OpenAI 或任意兼容服务（含本地推理） |
| `Anthropic` | 填写 Anthropic Base URL、API Key 与模型名 |

说明：

- AI **只分析你主动勾选的岗位**。
- 每次创建任务会保存当时的模型与偏好快照。
- 删除分析任务不会删除岗位或采集结果；岗位库会回退到该岗位上一次已完成的分析。

## 目录结构

```text
main.go                       桌面入口（Wails + 内嵌前端）
cmd/                          辅助工具
internal/
  domain/                     领域对象（岗位 / 采集 / 分析）
  filter/                     硬条件解析与筛选规则
  repository/sqlite/          SQLite 仓储与迁移
  transport/httpapi/          本地 REST API
  analyzer/                   Eino 与模型适配
  aitask/                     AI 分析任务执行
  config/                     本机配置与端口候选
  desktop/                    托盘与桌面相关资源
frontend/                     React + TypeScript + Ant Design
  src/api/                    Web API 客户端
  src/components/             工作台功能组件
userscript/                   油猴 Browser Worker
docs/                         架构、实现计划与安装教程
build/                        各平台 Wails 构建配置
```

## 当前限制

- BOSS 页面结构可能更新，真实页面选择器需要在已登录环境持续回归。
- 城市代码需按 BOSS 来源代码填写；城市文本仍用于本地筛选。
- Wails 3 当前为 alpha，核心业务已与桌面外壳隔离；首发以 Windows 为主，macOS / Linux 保留可移植边界。
- 本项目依赖第三方招聘网站页面结构与用户合规使用，页面改版可能导致采集中断。

## 贡献

欢迎 Issue 与 Pull Request。提交前建议：

1. 运行 `go test ./...` 与前端构建，确认无回归。
2. 涉及采集选择器的改动，请说明在何种页面结构下验证过。
3. 较大功能或架构调整可先开 Issue 讨论。

相关文档：

- [技术架构](docs/architecture.md)
- [实现计划](docs/implementation-plan.md)
- [油猴安装教程](docs/tampermonkey-guide.md)

## 免责声明

本项目仅供个人学习与求职辅助。请遵守 BOSS 直聘及相关平台的用户协议与当地法律法规，控制采集频率与范围，勿用于批量抓取、商业倒卖或其他滥用场景。因使用本工具产生的账号风险、数据合规问题或任何损失，由使用者自行承担。作者不对第三方网站的可用性、页面变更或服务条款变更负责。

## License

尚未添加开源许可证。若你 fork 或公开发布，请先补充 `LICENSE` 文件并在此更新说明。
