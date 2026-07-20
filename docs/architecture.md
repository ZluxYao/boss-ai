# Boss AI 本地岗位筛选工具：技术架构

## 1. 文档目标

本文定义第一版产品的技术架构。产品只解决以下闭环：

1. 用户只在本地客户端填写搜索范围、筛选偏好和采集上限。
2. 客户端启动采集任务并打开 BOSS 工作标签页。
3. 油猴脚本作为浏览器执行器，自动设置搜索条件、遍历结果页和岗位详情页。
4. 本地服务清洗、去重并保存到 SQLite。
5. 根据工资、城市、经验等明确条件执行规则预筛选。
6. 用户从一个或多个采集结果中合并选岗，创建独立 AI 分析任务。
7. 调用用户配置的 OpenAI-compatible 或 Anthropic 接口执行 AI 筛选。
8. 在 Wails 桌面客户端或本地 Web 页面中按推荐等级和评分展示、比较并选择岗位。
8. 用户只在最终选中的岗位上自行沟通或投递。

第一版支持用户从客户端主动启动、有明确范围和停止条件的自动采集任务。用户不需要手工搜索或逐页浏览；只在首次登录、登录失效、验证码或平台验证时介入。系统不做自动沟通和自动投递。

## 2. 总体结论

采用“本地 Go 服务 + SQLite + React Web 前端 + Wails 桌面外壳 + 油猴采集器”的结构。

```text
       Wails Desktop / Local Web UI
       配置搜索范围、启动任务、查看结果
                       │
                       ▼
┌──────────────────── Local Go Service ────────────────────────────┐
│  搜索计划 → 采集任务队列 ←→ Collector Worker API                 │
│                         │                                        │
│  Ingest API → 标准化 → 去重 → SQLite                             │
│                          │                                       │
│                          ├→ 规则筛选 / 排序                       │
│                          └→ Eino → OpenAI / Anthropic API         │
│                                                                  │
│  REST API + 静态 Web 资源，仅监听 127.0.0.1                       │
└───────────────────────┬──────────────────────────────────────────┘
                        │ 下一步动作 / 采集数据
                        ▼
┌──────────────────── BOSS 直聘（已登录浏览器） ────────────────────┐
│  Tampermonkey Browser Worker                                     │
│  设置搜索条件 → 执行搜索 → 自动翻页 → 逐个详情 → 异常暂停        │
└──────────────────────────────────────────────────────────────────┘
```

关键原则：

- Go 服务是唯一业务后端，桌面版和 Web 版不重复实现业务逻辑。
- React 前端只有一套源码，通过运行环境适配桌面和浏览器。
- 客户端定义搜索计划，本地服务调度，油猴充当浏览器中的“手”。
- 油猴执行本地服务下发的有界动作，不负责业务筛选和持久化。
- 工资等硬条件必须使用确定性规则；AI 不参与基础数值判断。
- 岗位库和筛选结果保存在本机；只有 AI 分析所需字段会发送到用户明确配置的模型接口。

## 3. 技术选型

| 层级 | 选型 | 说明 |
|---|---|---|
| 桌面容器 | Wails v3 | 使用 v3 桌面能力；核心业务与预发布阶段的外壳 API 隔离 |
| 后端 | Go | 同时承担本地 API、静态资源服务和领域逻辑 |
| Web 前端 | React + TypeScript + Vite | 一套构建产物同时用于 Wails 和浏览器 |
| UI | Ant Design | 适合筛选表单、密集表格、抽屉和对比视图 |
| 状态/请求 | TanStack Query + Zustand | 服务端状态与少量客户端状态分开管理 |
| 数据库 | SQLite | 单机部署简单，不要求用户安装数据库 |
| SQLite 驱动 | modernc.org/sqlite | 纯 Go 驱动，降低跨平台构建复杂度 |
| 数据迁移 | 内嵌 SQL migrations | 随应用启动自动升级数据库结构 |
| 日志 | slog + 文件轮转 | 结构化日志，默认不记录完整简历和 JD |
| 页面采集 | Tampermonkey userscript | 复用用户现有登录态，快速验证采集方案 |
| AI 编排 | Eino | 统一模型调用、结构化输出、重试和后续工作流扩展 |
| 模型接口 | OpenAI-compatible + Anthropic | 用户配置 Base URL、API Key 和模型，可连接云端或本地兼容服务 |
| 测试 | Go testing + Vitest + Playwright | 覆盖规则、API、组件及关键流程 |

第一版目标平台为 Windows。代码边界保留 macOS/Linux 的可移植性，但不把多平台打包作为首发验收项。

## 4. 运行形态

### 4.1 桌面模式

用户启动 Wails 应用后：

1. 初始化配置目录和 SQLite。
2. 启动本地 HTTP 服务，例如 `127.0.0.1:17890`。
3. HTTP 服务同时接收油猴数据并提供 REST API。
4. Wails 窗口加载内嵌的 React 构建产物。
5. 前端通过统一的数据访问接口调用本地 REST API。
6. 用户点击开始采集时，客户端检查 Collector 心跳；没有可用 BOSS 标签页时，通过系统浏览器打开 BOSS 入口页。

桌面端也使用 REST，而不是把核心功能只暴露为 Wails bindings。这样浏览器版和桌面版的行为完全一致，测试成本更低。

### 4.2 Web 模式

支持独立命令启动本地服务：

```text
boss-ai serve --addr 127.0.0.1:17890
```

浏览器访问 `http://127.0.0.1:17890`，由 Go 服务返回同一套 React 静态资源。Web 模式仍是本地工具，不提供公网部署和多用户能力。

### 4.3 单实例和端口

- 默认端口：`17890`，允许在配置中修改。
- 服务只绑定 `127.0.0.1`，禁止默认监听 `0.0.0.0`。
- 桌面端启动时检测已有实例；若服务已运行，则复用服务或提示端口冲突。
- `/api/v1/health` 用于检测服务状态与协议版本。

## 5. 模块划分

### 5.1 Collector：油猴采集器

职责：

- 在 BOSS 页面加载后向本地服务注册为 Collector Worker，并持续领取动作。
- 接收客户端创建的搜索计划，包括关键词、城市、经验、学历、工资和采集上限。
- 自动导航到搜索入口并设置 BOSS 页面提供的搜索条件。
- 提交搜索后校验页面显示的条件与任务是否一致。
- 识别搜索结果页、岗位详情页、登录页和验证页。
- 自动遍历搜索结果页，将岗位链接加入本地详情队列。
- 按本地任务队列逐个打开岗位详情并补全 JD。
- 读取浏览器正常加载后当前页面中可见的数据。
- 将页面字段转换为约定的采集 DTO。
- 显示任务阶段、页数、岗位数、失败数和暂停原因。
- 将数据发送到本地 Ingest API。
- 响应本地服务的开始、暂停、继续和停止指令。

不承担：

- 自动登录、绕过验证码、风控或访问控制。
- 绕过页面正常导航直接调用未公开接口。
- 没有最大页数、最大岗位数或停止条件的无限采集。
- 工资计算、筛选、AI 分析或数据持久化。

油猴使用 `GM_xmlhttpRequest` 访问本地服务，并声明 `@connect 127.0.0.1`。选择器优先依赖稳定的语义、链接和 `data-*` 属性，避免依赖可能变化的哈希类名。原始页面结构变化时，只修改采集器，不影响本地领域模型。

油猴无法在尚未打开的 BOSS 页面之外自行运行。因此，客户端启动任务时负责通过系统默认浏览器打开一个 BOSS 入口页；页面加载油猴后，后续导航全部由油猴接管。登录会话只存在于用户浏览器中，客户端不保存账号和密码。

自动采集分为三个阶段：

1. `bootstrap`：Collector 领取搜索计划，进入搜索入口，设置条件并确认搜索结果页已加载。
2. `listing`：提取本页岗位并通过页面正常的下一页导航继续，直到没有下一页或达到任务上限。
3. `detail`：从本地服务领取一个待补全岗位，在同一采集标签页正常打开详情；提交后领取下一项，直到队列清空。

采集标签页由任务占用。任务游标、待处理 URL 和失败记录保存在 SQLite，因此意外刷新或应用重启后可以继续。检测到登录失效、验证码、异常页面、连续空页或页面结构不匹配时必须暂停，不能尝试规避。

### 5.2 Collection Coordinator：采集任务协调器

职责：

- 将客户端条件展开为一个或多个来源搜索计划；例如多个关键词可以形成多个去重子任务。
- 创建采集任务并保存搜索关键词、来源筛选条件、最大页数、最大岗位数和页面等待间隔。
- 保存 `pending`、`bootstrap`、`listing`、`detail`、`paused`、`completed`、`failed` 等任务状态。
- 接收每页列表数据并建立去重后的详情队列。
- 为油猴脚本返回下一步动作和目标 URL。
- 记录心跳、进度、失败原因和可重试项。
- 确保同一个任务不会被多个标签页重复消费。
- 跟踪 Collector 心跳；没有 Worker 时通知客户端打开 BOSS 工作标签页。

页面等待间隔用于避免加载未完成和意外高频操作，不用于规避平台检测。默认值应保守，并允许用户随时停止。

### 5.3 Ingest：采集接入层

职责：

- 校验本地访问令牌和请求体大小。
- 对采集 DTO 做字段校验。
- 保存必要的原始快照，方便修复解析问题。
- 调用标准化、工资解析和去重逻辑。
- 返回新增、更新、忽略和失败数量。

列表页数据允许不完整；详情页数据到达后执行增量合并，不能用空字段覆盖已有的有效字段。

### 5.4 Normalizer：标准化层

主要规则：

- 清理标题、公司、城市和 JD 的多余空白。
- 将 `15-25K·13薪` 转换为结构化工资字段。
- 将区县信息和城市信息分开保存。
- 统一经验、学历和职位状态枚举。
- 保留原始文本，避免标准化导致信息丢失。
- 根据来源岗位 ID 生成稳定的唯一键。

无法确定的数据标记为 `unknown`，不凭空推断。

### 5.5 Filter：规则筛选层

第一版支持：

- 期望最低月薪、最高月薪。
- 城市、区域。
- 经验要求。
- 学历要求。
- 关键词包含、排除。
- 公司名排除。
- 是否隐藏已读、已忽略或已过期岗位。
- 采集时间范围。

工资策略必须可配置：

- `salary_max >= expected_min`：岗位工资区间与期望存在交集。
- `salary_min >= expected_min`：岗位给出的下限已达到期望。
- 工资面议或解析失败时，可选择保留或排除。

默认使用第一种策略并明确标识工资不确定的岗位。筛选结果需要保存“命中/排除原因”，便于用户理解。

### 5.6 Job Workspace：岗位工作台

当前页面：

1. `采集任务`：填写关键词和来源搜索条件，启动、暂停、继续任务并查看 Browser Worker 状态。
2. `岗位库`：表格展示全部已采集岗位，支持筛选、排序和批量操作。
3. `采集结果`：同时选择多个采集任务，展示其岗位并按 `job_id` 去重；筛选、勾选后创建 AI 分析任务。
4. `AI 分析任务`：每次分析独立保存，支持暂停、继续、终止、失败重试和删除；结果按推荐等级、总分排序。
5. `岗位对比`：在岗位库选择 2 至 5 个岗位横向比较。
6. `岗位详情`：显示 JD、最新 AI 结果、来源链接和用户备注。
7. `设置`：访问令牌与 AI 配置。

岗位状态建议使用：

```text
new → viewed → shortlisted → applied
               └──────────→ ignored
```

第一版只负责状态记录，不执行投递动作。

### 5.7 AI Analyzer：AI 筛选层

AI 是第一版筛选流程的一部分，但只分析已通过硬条件预筛选的岗位。工资、城市和经验仍由规则引擎完成，减少误判和 API 成本。

AI 处理：

- 从非结构化 JD 中提取技能和职责。
- 根据用户偏好生成匹配说明。
- 提示岗位描述中的不确定点和风险词。
- 为对比页面生成带原文证据的摘要。

后端使用 Eino 的 `ChatModel` 抽象组织调用，并在基础设施层提供两类适配器：

- OpenAI-compatible：配置 `baseURL`、`apiKey` 和 `model`，兼容 OpenAI 及实现兼容协议的本地或第三方服务。
- Anthropic：配置 `baseURL`、`apiKey` 和 `model`，使用 Anthropic 消息协议。

这里的“本地 AI 筛选”指筛选流程、任务编排、缓存和结果均由本地应用管理。若 Base URL 指向云端，必要的 JD 字段仍会发送给该服务；若要求完全离线，可将 OpenAI-compatible Base URL 指向本地推理服务，领域层和 UI 无需改变。

领域层只依赖项目自定义的 `JobAnalyzer` 接口，不直接依赖 Eino 类型。如果某个 Eino provider 组件不能满足自定义端点要求，可以在同一接口后改用官方 SDK，不影响筛选和 UI。

AI 输出必须使用 JSON Schema 校验，并保存：

- 模型名称和版本。
- 提示词版本。
- 分析时间。
- 结构化结论。
- 对应的 JD 原文证据。

模型调用采用有限并发、超时、指数退避和内容哈希缓存。JD 被视为不可信数据，调用过程不授予模型文件、浏览器或其他工具权限，避免 JD 中的指令影响应用行为。模型失败不能影响岗位采集和基础筛选，失败项可以由用户重试。

## 6. 前端双端复用设计

前端不得直接散落调用 `window.go.*` 或写死 HTTP 地址。定义统一的数据访问接口：

```ts
interface JobApi {
  listJobs(query: JobQuery): Promise<Page<JobSummary>>
  getJob(id: string): Promise<JobDetail>
  updateJobStatus(id: string, status: JobStatus): Promise<void>
  listFilterProfiles(): Promise<FilterProfile[]>
  compareJobs(ids: string[]): Promise<JobComparison>
}
```

第一版只实现 `HttpJobApi`。Wails 和浏览器均使用它。运行时从当前页面地址或 Wails 注入配置中取得本地服务地址和访问令牌。

这样保留未来增加 `WailsJobApi` 的可能，但没有必要为第一版维护两个后端协议。

## 7. 数据模型

### 7.1 核心表

`jobs`

| 字段 | 说明 |
|---|---|
| `id` | 本地 UUID |
| `source` | 数据来源，如 `boss` |
| `source_job_id` | 来源站点岗位 ID |
| `source_url` | 原岗位链接 |
| `title` | 岗位名称 |
| `company_name` | 公司名称 |
| `salary_text` | 原始工资文本 |
| `salary_min_k` | 最低月薪，单位 K |
| `salary_max_k` | 最高月薪，单位 K |
| `salary_months` | 薪数，例如 12、13、14 |
| `city` / `district` | 城市和区域 |
| `experience_text` | 原始经验要求 |
| `education_text` | 原始学历要求 |
| `description` | 完整 JD |
| `status` | 用户处理状态 |
| `first_seen_at` | 首次采集时间 |
| `last_seen_at` | 最近采集时间 |
| `created_at` / `updated_at` | 本地记录时间 |

唯一约束：`(source, source_job_id)`。如果页面暂时无法获得岗位 ID，则使用规范化 URL 的哈希作为临时键，并在详情数据到达后合并。

其他表：

- `job_snapshots`：保存字段变化和必要的原始采集数据。
- `collection_tasks`：客户端搜索条件、采集范围、阶段、游标、心跳和统计信息。
- `collection_items`：任务中的岗位 URL、详情状态、重试次数和错误原因。
- `filter_profiles`：保存用户筛选方案和工资策略。
- `job_tags` / `tags`：用户自定义标签。
- `ai_profiles`：用户的岗位偏好、评分维度和硬性排除要求。
- `ai_tasks`：一次批量分析的采集来源、模型配置和用户偏好快照、状态与进度。
- `ai_task_items`：任务内逐岗状态、维度评分、推荐等级、评价、建议、风险和证据。
- `ai_analyses`：岗位库最新有效分析的投影；删除最新任务后从历史任务回退。
- `schema_migrations`：数据库迁移版本。
- `app_settings`：非敏感配置；访问令牌不明文写入普通日志。

### 7.2 采集 DTO 示例

```json
{
  "schemaVersion": 1,
  "source": "boss",
  "pageType": "detail",
  "collectedAt": "2026-07-20T10:00:00+08:00",
  "jobs": [
    {
      "sourceJobId": "example-id",
      "sourceUrl": "https://www.zhipin.com/job_detail/example.html",
      "title": "Go 后端开发",
      "companyName": "示例公司",
      "salaryText": "20-30K·13薪",
      "locationText": "上海·浦东新区",
      "experienceText": "3-5年",
      "educationText": "本科",
      "description": "岗位职责和要求原文"
    }
  ]
}
```

协议必须包含 `schemaVersion`，便于油猴脚本和本地服务独立升级。

## 8. 本地 API

建议第一版 REST API：

| Method | Path | 用途 |
|---|---|---|
| `GET` | `/api/v1/health` | 服务和协议版本检测 |
| `POST` | `/api/v1/collection-tasks` | 创建自动采集任务 |
| `GET` | `/api/v1/collection-tasks/{id}` | 查询任务进度和下一步动作 |
| `POST` | `/api/v1/collection-tasks/{id}/pause` | 暂停采集任务 |
| `POST` | `/api/v1/collection-tasks/{id}/resume` | 继续采集任务 |
| `POST` | `/api/v1/collection-tasks/{id}/stop` | 停止采集任务 |
| `POST` | `/api/v1/collector/register` | 油猴标签页注册为 Browser Worker |
| `GET` | `/api/v1/collector/next-action` | Worker 长轮询领取导航、搜索或采集动作 |
| `POST` | `/api/v1/collector/actions/{id}/complete` | Worker 回报动作结果或暂停原因 |
| `POST` | `/api/v1/ingest/jobs` | 油猴提交岗位数据 |
| `GET` | `/api/v1/jobs` | 分页、筛选和排序 |
| `GET` | `/api/v1/jobs/{id}` | 岗位详情 |
| `PATCH` | `/api/v1/jobs/{id}` | 更新状态、备注等用户字段 |
| `POST` | `/api/v1/jobs/compare` | 获取标准化对比数据 |
| `GET` | `/api/v1/filter-profiles` | 筛选方案列表 |
| `POST` | `/api/v1/filter-profiles` | 新建筛选方案 |
| `PUT` | `/api/v1/filter-profiles/{id}` | 更新筛选方案 |
| `DELETE` | `/api/v1/filter-profiles/{id}` | 删除筛选方案 |
| `POST` | `/api/v1/ai/providers/test` | 测试模型接口配置 |
| `POST` | `/api/v1/jobs/analyze` | 分析通过预筛选的岗位 |
| `GET` | `/api/v1/jobs/{id}/analysis` | 获取岗位 AI 结论和证据 |
| `GET` | `/api/v1/settings` | 获取安全的公开配置 |

筛选和分页在 Go/SQLite 中执行，不把全部岗位加载到前端后再过滤。

## 9. 安全和隐私

- HTTP 服务只监听环回地址。
- 首次启动生成随机访问令牌；油猴请求必须携带令牌。
- 对写接口校验 `Origin`、令牌、请求体大小和 `Content-Type`。
- CORS 只允许本地 UI 来源；油猴通过专用请求能力访问。
- 不接受远程 URL 让后端代为抓取，避免 SSRF。
- 数据库、日志和导出文件默认位于用户应用数据目录。
- 日志对令牌、完整 JD、简历等敏感内容做脱敏。
- AI 设置页明确显示数据将发送到哪个 Base URL；只发送分析所需的岗位字段和用户偏好。
- API Key 使用操作系统凭据存储；无法使用时才采用权限受限的本地配置文件。
- 提供“删除全部本地数据”和数据库备份能力。

需要注意：本地令牌用于防止其他网页随意写入，并不是抵御已控制本机的恶意软件。

## 10. 建议目录结构

```text
boss-ai/
├─ cmd/
│  ├─ desktop/                 # Wails 桌面入口
│  └─ server/                  # 独立本地 Web 服务入口
├─ internal/
│  ├─ app/                     # 应用初始化和生命周期
│  ├─ config/                  # 配置与数据目录
│  ├─ domain/job/              # 岗位领域模型和规则
│  ├─ collection/              # 自动采集任务和队列
│  ├─ ingest/                  # 采集 DTO、校验和标准化
│  ├─ filter/                  # 硬条件筛选
│  ├─ repository/sqlite/       # SQLite 持久化
│  ├─ analyzer/                # JobAnalyzer、Eino 和模型适配器
│  └─ transport/http/          # REST API 和静态资源
├─ migrations/                 # 内嵌数据库迁移
├─ frontend/                   # React + TypeScript + Vite
├─ userscript/                 # Tampermonkey 脚本
├─ docs/
├─ main.go                     # 可按 Wails 工具约束调整
└─ wails.json
```

具体入口位置可在初始化 Wails 工程时按其脚手架要求微调，但领域层、存储层和 HTTP 层的边界保持不变。

## 11. 错误处理与可观测性

- 每次采集生成 `requestId`，前端错误可与日志对应。
- Ingest 返回逐条错误，不因单个岗位格式异常丢弃整批数据。
- UI 显示本地服务状态、最后采集时间和最近一次错误。
- 数据库写入使用事务；迁移失败时停止启动并保留原数据库。
- 采集任务通过心跳识别失联标签页，并允许恢复或停止。
- AI 调用设置超时、取消和有限并发，不阻塞采集、UI 与规则筛选。

## 12. 架构边界

本架构明确不覆盖：

- 云端账号、跨设备同步和多人使用。
- BOSS 直聘之外的平台适配；领域模型会保留 `source` 以便以后扩展。
- 自动投递、自动聊天或代替用户做外部操作。
- 绕过招聘平台安全措施的数据获取方式。
- MCP 接口；当前闭环不需要它。

## 13. 关键架构决策摘要

1. Wails 和浏览器复用同一个 React 前端。
2. Go 本地 HTTP API 是唯一应用协议，Wails bindings 暂不承载业务接口。
3. 油猴按本地持久化任务队列自动遍历列表和详情页，异常时暂停。
4. SQLite 是唯一事实来源，筛选在后端执行。
5. 硬条件筛选先于 AI，AI 通过 Eino 接入 OpenAI-compatible 或 Anthropic 接口。
6. 第一版是单用户、本地存储、自动采集、AI 辅助筛选、人工选择和投递的工具。
