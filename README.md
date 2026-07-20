# Boss AI

本地岗位自动采集、规则预筛选、AI 分析和对比工具。

## 当前能力

- Wails 3 Windows 桌面客户端。
- 同时提供本地 Web 页面，默认使用 `http://127.0.0.1:17890`；端口占用时自动尝试 `17891-17894`。
- 油猴 Browser Worker 0.3 自动发现本地端口、遍历 BOSS 搜索列表和岗位详情，并持续上报在线状态。
- SQLite 本地存储、岗位去重和详情增量补全。
- 工资、城市、关键词、实习/全职/兼职和状态筛选。
- Eino 接入 OpenAI-compatible 或 Anthropic API。
- 多个采集结果合并选岗，同一岗位自动去重。
- 持久化 AI 分析任务，可暂停、恢复、终止、重试失败项和删除。
- AI 推荐等级、总分、五项维度分、评价、投递建议和 JD 原文证据。
- 全职按月薪 K、实习按元/天分别筛选，不做日薪/月薪换算。
- 薪资门槛可选择“最低档达标”或“最高档达标”，例如 `180-280元/天` 只满足后者的 `≥250`。
- 采集任务和单条采集结果可删除；删除采集关联不会误删岗位库与 AI 结果。
- 选择 2 至 5 个岗位横向比较。

应用不执行登录、验证码处理、自动沟通和自动投递。

## 使用

1. 运行 `bin/boss-ai.exe`。
2. 在客户端“设置 → 油猴连接”中点击“复制油猴脚本”，按 [油猴安装教程](docs/tampermonkey-guide.md) 安装到 Tampermonkey。
3. 打开客户端设置，在“油猴连接”中复制访问令牌。
4. 在油猴菜单“配置 Boss AI 访问令牌”中粘贴令牌。
5. 在客户端“采集任务”中填写关键词和采集范围，点击“开始采集”。
6. 首次使用时在打开的 BOSS 标签页完成登录；之后由油猴执行搜索、翻页和详情补全。
7. 在“采集结果”左侧勾选一个或多个采集批次，筛选并勾选要分析的岗位。
8. 创建 AI 分析任务，在“AI 分析任务”中查看进度、排序结果和评价。
9. 在“岗位库”中查看全部岗位、最新 AI 结果并进行岗位对比。

升级应用后也需要同步更新 Tampermonkey 中的脚本；客户端顶部会显示 Worker 版本和在线状态。

## AI 配置

设置页支持两种协议：

- `OpenAI-compatible`：填写 Base URL、API Key 和模型名，可接 OpenAI 或兼容服务。
- `Anthropic`：填写 Anthropic Base URL、API Key 和模型名。

AI 只分析用户主动选择的岗位。每次创建都会保存当时的模型和偏好快照；删除分析任务不会删除岗位或采集结果，岗位库会回退到该岗位上一次已完成的分析。使用云端 Base URL 时，岗位 JD 和偏好会发送到对应服务；使用本地兼容端点时可保持离线推理。

## 开发

环境要求：

- Go 1.24+
- Node.js 22+
- Wails 3 CLI

```powershell
# 安装前端依赖
Set-Location frontend
npm install
Set-Location ..

# 运行测试
go test ./...

# 构建 Windows 客户端
wails3 build
```

构建产物为 `bin/boss-ai.exe`。

## 目录

```text
internal/domain/              领域对象
internal/filter/              硬条件解析和筛选规则
internal/repository/sqlite/   SQLite 仓储与迁移
internal/transport/httpapi/   本地 REST API
internal/analyzer/            Eino 与模型适配
frontend/src/api/             Web API 客户端
frontend/src/components/      工作台功能组件
userscript/                   油猴 Browser Worker
docs/                         架构与实现计划
```

## 当前限制

- BOSS 页面结构可能更新，真实页面选择器需要在已登录环境持续回归。
- 城市代码需要按 BOSS 的来源代码填写；城市文本仍用于本地筛选。
- Wails 3 当前使用 alpha 版本，核心业务已与桌面外壳隔离。
