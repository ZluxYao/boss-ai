<div align="center">
  <img src="build/appicon.png" width="96" alt="Boss AI Logo">
  <h1>Boss AI</h1>
  <p><strong>把招聘岗位自动收进本地，再用硬条件和 AI 找出真正值得投递的机会。</strong></p>
  <p>
    <img src="https://img.shields.io/badge/license-PolyForm--NC--1.0-c0392b" alt="PolyForm Noncommercial License">
    <img src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white" alt="Go 1.25">
    <img src="https://img.shields.io/badge/Wails-v3-CB3837" alt="Wails v3">
    <img src="https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=20232A" alt="React 18">
    <img src="https://img.shields.io/badge/data-local--first-167D6D" alt="Local-first">
  </p>
</div>

Boss AI 是一个本地优先的岗位采集与筛选工作台。你只需要设置关键词、城市、学历、经验、薪资和采集数量，Tampermonkey Worker 会在已登录的 BOSS 直聘页面完成搜索、滚动、翻页和详情补全。岗位进入本地 SQLite 后，可以继续硬条件筛选、AI 排序、横向对比，最后由你决定是否投递。

> [!IMPORTANT]
> 本项目不是 BOSS 直聘官方产品，也不提供自动登录、验证码绕过、风控规避、自动沟通或自动投递。请遵守目标平台规则，合理设置采集频率和数量。

![AI 分析与岗位排序](docs/images/ai-analysis.png)

## 为什么做这个工具

招聘网站擅长提供职位，但不擅长替你维护一套可复查的求职数据：同一岗位可能重复出现，月薪和日薪容易混在一起，收藏后也很难按个人经历重新排序。

Boss AI 把流程拆成三个确定的阶段：

1. **先采集**：油猴脚本执行网页操作，本地服务负责调度、去重和恢复。
2. **再硬筛**：城市、学历、经验、求职类型和薪资由确定性规则判断，不浪费模型调用。
3. **后分析**：只把你选中的候选岗位交给 AI，输出推荐等级、总分、评价、风险和投递建议。

## 核心能力

| 能力 | 说明 |
|---|---|
| 自动采集 | 自动搜索、模拟滚动加载、翻页、补全岗位详情，并按目标数量停止 |
| 使用平台筛选 | 将学历、经验、求职类型等条件交给 BOSS 页面筛选，再进行本地二次校验 |
| 精确薪资规则 | 月薪与实习日薪分别处理，支持“最低档达标”和“最高档达标” |
| 本地岗位库 | SQLite 持久化、全局去重、详情增量更新，删除采集批次不会误删岗位分析 |
| 多批次选岗 | 可以组合多个采集结果，统一选择岗位并创建一次独立 AI 分析任务 |
| AI 排序与评价 | 支持 OpenAI-compatible 和 Anthropic 协议，保存评分、评价、建议和 JD 证据 |
| 可恢复任务 | 采集和 AI 任务均独立保存，支持暂停、恢复、终止、删除和失败重试 |
| 岗位对比 | 选择 2 至 5 个岗位，集中比较薪资、要求、AI 评分与风险 |
| 桌面与 Web | 同一套 React 界面同时用于 Wails 桌面客户端和本机 Web 页面 |

## 界面预览

### 自动采集任务

设置关键词、类型、学历、薪资规则、最多扫描数量和目标岗位数，剩余流程交给 Browser Worker。

![自动采集任务](docs/images/collection-tasks.png)

### 本地岗位库

所有采集批次统一进入岗位库，可以继续筛选、收藏、忽略、打开原岗位或加入对比。

![本地岗位库](docs/images/job-library.png)

### AI 分析任务

每次分析都是可追踪的独立任务。结果按总分排序，并保留模型给出的评价和投递意见。

![AI 分析任务](docs/images/ai-analysis.png)

## 工作方式

```mermaid
flowchart LR
    UI["Wails 客户端 / 本地 Web"] --> API["Go 本地服务"]
    API --> DB[("SQLite 岗位库")]
    API --> Worker["Tampermonkey Worker"]
    Worker <--> Boss["BOSS 直聘网页"]
    DB --> Filter["硬条件筛选"]
    Filter --> AI["OpenAI-compatible / Anthropic"]
    AI --> UI
```

- 客户端负责创建任务、筛选、对比和展示结果。
- 本地 Go 服务是唯一业务后端，只监听 `127.0.0.1`。
- 油猴脚本只是浏览器中的“手”，负责执行本地服务下发的有限网页动作。
- 岗位、任务和分析结果保存在本机；使用远程模型时，仅所选岗位与 AI 偏好会发往你配置的模型服务。

## 快速开始

### 1. 启动 Boss AI

Windows 用户可以运行 Release 中的 `boss-ai.exe`。应用启动后会同时提供桌面界面和本机 Web 页面，默认地址为 `http://127.0.0.1:17890`；端口被占用时会自动尝试后续端口。

### 2. 安装油猴 Worker

1. 在浏览器安装 Tampermonkey。
2. 打开 Boss AI 的“设置”，点击“复制油猴脚本”。
3. 在 Tampermonkey 中新建脚本并粘贴保存。
4. 从 Boss AI 复制访问令牌，在油猴菜单中选择“配置 Boss AI 访问令牌”。
5. 打开并登录 BOSS 直聘，顶部显示“油猴在线”后即可创建采集任务。

完整步骤和故障排查见 [油猴安装教程](docs/tampermonkey-guide.md)。升级 Boss AI 后，如果顶部提示 Worker 版本不一致，也需要同步更新油猴脚本。

### 3. 配置 AI

设置页支持两种协议：

- **OpenAI-compatible**：适用于 OpenAI 及兼容的本地或云端接口。
- **Anthropic**：适用于 Anthropic Messages API 及兼容端点。

AI 不是采集和硬筛选的前置条件。未配置模型时，岗位库、薪资筛选和对比仍可正常使用；连接本地兼容端点时，可以让推理过程保持在本机。

## 数据与隐私

- Windows 数据库默认位于 `%APPDATA%\BossAI\boss-ai.db`。
- 删除或升级应用不会主动删除数据库。
- 本地服务只绑定回环地址，不面向局域网或公网开放。
- BOSS 登录状态只存在于你的浏览器，Boss AI 不保存账号和密码。
- API Key 和岗位数据属于敏感信息，请勿把本机配置文件或数据库提交到公开仓库。

## 从源码构建

### 环境要求

- Go 1.25+
- Node.js 22+
- Wails 3 CLI
- 对应平台的原生构建环境

项目保留 Windows、Linux 和 macOS 构建配置。当前 Windows 构建已经过验证；Linux 与 macOS 请在对应系统原生构建。

```powershell
# 安装前端依赖
Set-Location frontend
npm install
Set-Location ..

# 测试与静态检查
go test ./...
go vet ./...

# 构建当前平台客户端
wails3 build
```

Windows 构建产物位于 `bin/boss-ai.exe`。

## 项目结构

```text
internal/domain/              领域对象与任务状态
internal/filter/              薪资解析和确定性筛选规则
internal/repository/sqlite/   SQLite 仓储与迁移
internal/transport/httpapi/   本地 REST API
internal/analyzer/            模型协议适配与结构化分析
frontend/src/                 React 工作台
userscript/                   Tampermonkey Browser Worker
docs/                         架构、教程与截图
build/                        Windows、Linux、macOS 构建配置
```

进一步了解设计取舍可阅读 [技术架构](docs/architecture.md)。[早期实现计划](docs/implementation-plan.md) 作为历史设计记录保留。

## 参与贡献

欢迎提交 Issue 和 Pull Request，尤其是以下方向：

- BOSS 页面改版后的选择器兼容与脱敏 fixture。
- Linux、macOS 构建和托盘行为验证。
- 更多 OpenAI-compatible 本地模型端点的兼容性测试。
- 薪资表达、实习周期和岗位去重规则测试样例。
- 不依赖真实招聘网站的端到端测试。

提交前请至少运行 `go test ./...`、`go vet ./...` 和 `npm --prefix frontend run build`。

## License

Boss AI 使用 [PolyForm Noncommercial License 1.0.0](LICENSE)。

- **可以**：个人使用、学习、研究；修改与二次开发；再分发。
- **必须**：保留许可证全文与 Required Notice 署名（Copyright (c) 2026 ZluxYao）。
- **不可以**：任何商业用途 / 盈利用途，包括但不限于付费代采集、打包转卖、集成进收费服务。
- **不要求**：二次开发后必须开源（无 copyleft 义务）。

完整条款见 [LICENSE](LICENSE)。
