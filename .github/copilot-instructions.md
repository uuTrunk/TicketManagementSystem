# 项目背景 (Project Context)
本项目是一个“IT供应链系统运维工单管理系统” Demo。核心目标是展示后端 API 开发、前端后台界面构建，以及面向运维 (SRE) 的系统设计思维（如系统鲁棒性、日志记录、状态机校验）。

# 技术栈 (Tech Stack)
- **后端**: Golang (1.21+), Gin (Web 框架), GORM (ORM 框架)
- **数据库**: SQLite (本地持久化文件，命名为 `data.db`)
- **前端**: Vue 3 (Composition API, `<script setup>`), Element Plus (UI 组件库), Vite, Axios
- **架构**: 采用完全的前后端分离架构，通过 RESTful API 进行数据通信

# 核心数据模型：工单 (Ticket Model)
核心实体为 `Ticket`。所有数据库迁移和 GORM 模型定义必须遵循以下结构：
- `ID`: uint, 主键
- `Title`: string, 必填
- `Description`: text, 问题描述
- `Severity`: int, 紧急程度约束：0 (P0), 1 (P1), 2 (P2)
- `Status`: int, 状态约束：0 (待处理), 1 (处理中), 2 (已完成)。默认值为 0。
- `Creator`: string (提交工单的用户名)
- `Handler`: string (处理工单的运维人员，初始可为空)
- `CreatedAt`: datetime, 创建时间
- `UpdatedAt`: datetime, 最后更新时间

# 业务逻辑与约束 (Business Logic & Constraints)
在生成与业务逻辑相关的代码时，请严格遵守以下规则：

1. **伪鉴权与角色管理 (Pseudo-Auth & Roles):**
   - 系统**不包含**真实的登录注册模块。
   - 前端需要在 `localStorage` 中维护当前角色（如 `currentRole: 'Employee' | 'Admin'`）以及一个模拟用户名（如 `currentUser: 'Alice'`）。
   - 前端 Axios 拦截器必须在所有请求的 Headers 中注入 `X-Role` 和 `X-User`。
   - 后端必须通过 Gin 中间件提取 Headers 中的 `X-Role` 和 `X-User`，并将其注入请求上下文中 (Context) 用于权限控制。

2. **数据可见性 (Data Visibility - 列表接口):**
   - 若 `X-Role == 'Employee'` (普通员工)，数据库查询必须附加 `WHERE creator = ?` 条件，仅返回当前用户自己创建的工单。
   - 若 `X-Role == 'Admin'` (运维人员)，查询返回全部工单。

3. **严格的状态机流转 (Strict State Machine):**
   - 状态流转必须严格遵循单向顺序：`0 (待处理)` -> `1 (处理中)` -> `2 (已完成)`。
   - 后端**必须**在状态更新接口中校验流转的合法性。拒绝任何越级或逆向的非法状态变更（例如从 0 直接跳到 2，或从 2 退回 1），并返回 HTTP 400 错误。
   - 仅有 `Admin` 角色可以调用状态变更接口。
   - 当工单状态由 0 变更为 1 时，必须将 `Handler` 字段自动更新为当前的 `X-User`。

# 代码风格与 SRE 最佳实践
生成的代码需体现严谨的工程规范：
1. **错误处理**: Golang 后端应优雅地处理错误，严禁在 Controller 中直接使用 `panic`。所有 API 统一返回标准 JSON 结构，例如 `{"code": 0, "msg": "success", "data": ...}`。
2. **日志与可观测性**: 后端在执行核心写入或状态变更操作时，必须打印标准格式日志。例如：`[INFO] Ticket #101 status changed from 0 to 1 by admin_user`。
3. **原子操作**: 确保 GORM 的数据更新使用 `.Updates()`，以触发自动更新 `UpdatedAt` 字段。
4. **前端规范**: 严格使用 Vue 3 的组合式 API (`ref`, `reactive`, `computed`) 以及 `async/await` 处理异步逻辑。禁止生成过时的 Vue 2 Options API 代码。
5. **组件化拆分**: 前端需将复杂的列表页拆分为独立的子组件（如 `TicketTable.vue`, `CreateTicketDialog.vue`），保持视图层代码简洁。