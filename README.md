# IT Supply Chain Ticket Management System 🎫

## 📖 项目简介 (Overview)

这是一个极简但结构严谨的 IT 供应链运维工单系统 Demo。本项目旨在展示面向运维 (SRE) 场景下的全栈系统设计思维，不仅包含整洁的前后端协作实现，更深度融合了**强一致性的状态机校验**、**细粒度级别的角色可见性控制**以及标准化的系统日志追踪。非常适合作为基础的高要求业务脚手架演示。

## 🛠 技术栈介绍 (Tech Stack)

本项目采用完全的前后端分离架构，通过 RESTful API 进行数据通信。

### 后端 (Backend)
* **语言**: Golang (1.21+)
* **Web 框架**: Gin (高性能路由与中间件支持)
* **ORM 框架**: GORM (数据模型映射与灵活查询)
* **数据库**: SQLite (本地持久化单文件 `data.db`，开箱即用)

### 前端 (Frontend)
* **框架**: Vue 3 (全面基于更现代紧凑的 Composition API `<script setup>`)
* **构建工具**: Vite (极速的本地开发与打包构建)
* **UI 组件库**: Element Plus (优雅的企业级组件)
* **网络请求**: Axios (封装无感拦截器)

## ⚙️ 核心业务逻辑 (Core Logic)

本系统抽离了繁杂的真实鉴权，通过极简的 `X-Role` / `X-User` 请求头实现伪鉴权，并以此为基础构筑了以下核心设计点：

1. **基于角色的数据可见性控制 (Role-Based Visibility)**
   * **普通员工 (Employee)**: 前端/后端双向限制，只能查看与统计其个人提交的工单数据，保障数据隐私。
   * **运维人员 (Admin)**: 拥有全局视角，可浏览、操作全站工单，并在 Dashboard 查看全局运维宏观指标。

2. **严格的单向状态机流转 (Strict State Machine)**
   * 工单流转强制遵循 SRE 标准周期：`0 (待处理) -> 1 (处理中) -> 2 (已完成)`。
   * 后端实现了严密的状态机防篡改拦截，拒绝一切越权、越级或逆向的非法状态变更（并返回 400 Bad Request 与标准化 `[WARN]` 告警日志）。
   * **自动响应**: 在运维接单 (`0 -> 1`) 的瞬间，底层自动化赋予当前操作者为 `Handler` 责任人，体现了良好的规范闭环。

## � 项目结构 (Project Structure)

### 后端引擎 (Backend)
```text
backend/
├── main.go             # Gin 核心路由与 API 逻辑控制入口 (含中间件鉴权、无状态接口)
├── models/
│   └── ticket.go       # 核心业务工单 GORM 数据模型定义
├── database/
│   └── db.go           # SQLite 初始化、连接与 AutoMigrate 实例管理
├── go.mod              # Go 模块与依赖声明
└── data.db             # 自动生成的本地 SQLite 数据库文件 (运行时生成)
```

### 前端应用 (Frontend)
```text
frontend/
├── src/
│   ├── api/
│   │   └── request.js  # Axios 实例封装 (包含 X-Role 与 X-User 的鉴权无感 Header 注入)
│   ├── router/
│   │   └── index.js    # Vue Router 核心路由配置表
│   ├── views/
│   │   ├── TicketList.vue  # 工单大厅 (包含列表检索、状态栏渲染、权限分发管控与模态框)
│   │   └── Dashboard.vue   # 运维大盘 (基于角色的智能化统计图卡聚合)
│   ├── App.vue         # 根组件视图 (承载顶层响应式导航及轻量级角色模拟切换引擎)
│   ├── main.js         # 全局组件系统、路由总线与 UI 库注册入口
│   └── style.css       # 基础统一样式与全屏响应式布局配置
├── vite.config.js      # Vite 工程配置 (含面向本地域名后端的接口跨域 Proxy 配置)
└── package.json        # 依赖树记录与构建指令宏
```

## �🚀 项目启动说明 (Getting Started)

要运行此项目，您需要在系统中安装好 `Node.js` 以及 `Golang` 环境。请分别开启两个终端执行下述命令：

### 启动后端 (运行于 8080 端口)
```bash
# 1. 进入后端目录
cd backend

# 2. 同步并下载依赖
go mod tidy

# 3. 运行服务 (启动时将自动进行 SQLite GORM AutoMigrate)
go run main.go
```

### 启动前端 (默认运行于 5173 / 3000 端口)
```bash
# 1. 进入前端目录
cd frontend

# 2. 安装前端依赖
npm install

# 3. 启动 Vite 开发服务器
npm run dev
```

## 🎮 用户体验指南 (Demo Guide)

为了能够完整地体验并测试系统的各项防御性设计，您可以按照以下步骤进行深度体验：

1. **提交工单测试**: 打开前端页面，默认角色为 `Employee (Alice)`。点击 `Create Ticket` 发起一个紧急 P0 工单任务。
2. **可视度切换测试**: 在页面右上角，通过下拉菜单切换人员为 `Admin (Bob)`。页面刷新后，您会发现 `Admin` 视角下，刚才的记录多出了专属的 `Actions` 操作列。
3. **状态机单向流转测试**: 作为 `Admin` 点击 `Take`，触发 `0 -> 1` 流转，可见分配人瞬间绑定为 Bob。接着点击 `Complete` 触发 `1 -> 2` 完结。
4. **防御性校验测试**: 您可以在前端代码处或者 Postman 中，强行向后端发起从 `0 直接跳到 2` 的 `/status` 更新。后端控制台将完美拦截并打印出清晰的规范警告日志。
5. **仪表盘洞察**: 探索顶部的 `Dashboard`，它将根据您当前身份的角色不同，智能化计算属于个人的、或者系统全局的统计看板视图。
