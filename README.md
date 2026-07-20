<div align="center">

# PaiSmart RAG

**面向企业知识管理的智能文档检索与问答平台**

从文档上传、解析、切分和索引，到权限过滤、混合检索、流式问答与来源引用，构建完整的 RAG 知识服务链路。

[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.5-42B883?logo=vue.js&logoColor=white)](https://vuejs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.8-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Elasticsearch](https://img.shields.io/badge/Elasticsearch-8.10-005571?logo=elasticsearch&logoColor=white)](https://www.elastic.co/elasticsearch)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](https://docs.docker.com/compose/)

[功能概览](#功能概览) | [界面预览](#界面预览) | [系统架构](#系统架构) | [快速开始](#快速开始) | [部署说明](#生产部署) | [使用指南](#使用指南) | [项目文档](#项目文档)

</div>

---

## 项目介绍

PaiSmart RAG 是一个基于 Go 和 Vue 3 构建的企业级知识库系统。它将 PDF、Word、文本等非结构化文档转化为可检索的知识片段，并结合大语言模型生成带来源依据的流式回答。

系统面向企业制度、产品资料、技术手册、客服知识、研发文档和运维 SOP 等需要权限隔离的知识场景，重点解决以下问题：

- 文档分散，查找依赖人工记忆；
- 长文档难以定位具体依据；
- 通用大模型不了解企业内部资料；
- 不同组织之间需要隔离文档访问权限；
- 大文件上传、解析、索引和删除需要形成一致的数据链路；
- Embedding 服务不可用时，知识库不应整体失效。

PaiSmart RAG 的产品边界是“知识管理与检索增强生成”，不是远程运维执行平台。项目可以为 AIOps、客服、研发助手等上层系统提供知识检索和诊断依据，但不会直接把大模型变成任意命令执行入口。

## 功能概览

| 能力 | 说明 |
| --- | --- |
| 文档管理 | 文件列表、5 MB 分片上传、断点状态查询、秒传、合并、预览、下载和删除 |
| 文档解析 | 通过 Apache Tika 提取 PDF、DOC、DOCX、TXT 等文件中的文本 |
| 异步处理 | Kafka 解耦上传请求与解析、切分、向量化、索引流水线 |
| 知识检索 | Elasticsearch BM25 关键词检索与向量 kNN 混合检索 |
| 降级能力 | 未配置 Embedding 时自动使用 BM25，文档仍可解析、索引和检索 |
| 智能问答 | DeepSeek/OpenAI 兼容协议，WebSocket 流式输出，支持停止生成 |
| 来源引用 | 回答中展示来源编号和文件名，可从引用跳转到文档预览 |
| 权限隔离 | 公开文档、用户私有文档、组织标签文档三类访问范围 |
| 用户管理 | JWT 登录、刷新、退出撤销、用户资料和管理员用户管理 |
| 组织管理 | 层级组织标签、私人空间、用户组织分配和主组织切换 |
| 模型配置 | 管理员在线维护 LLM、Embedding、Prompt 和生成参数 |
| 数据清理 | 删除文档时联动清理 MySQL、MinIO、Elasticsearch 和 Redis |
| 中文支持 | UTF-8/utf8mb4 全链路，适配中文分词和中文知识问答 |

## 界面预览

### 智能问答

知识助手通过 WebSocket 增量返回答案，并按照“先结论、后依据”的格式展示引用来源。

![智能问答](./homepage/assets/images/home/chat.png)

### 知识库与文档上传

用户可以选择组织标签和公开范围上传文档。文件采用分片方式上传，合并完成后进入异步解析与索引流程。

![知识库与文档上传](./homepage/assets/images/home/knowledge-base.png)

### 组织标签

管理员使用层级标签表达团队或组织范围，文档检索时由服务端统一执行权限过滤。

![组织标签](./homepage/assets/images/home/org-tag.png)

### 用户权限

管理员可以查询用户并为用户分配组织标签，用户只能检索本人、公开或授权组织范围内的文档。

![用户权限](./homepage/assets/images/home/user.png)

更多操作说明见 [使用手册](./docs/使用手册.md)。

## 系统架构

```mermaid
flowchart LR
    USER["浏览器用户"] -->|"HTTP / WebSocket"| FE["Vue 3 前端\nNginx"]
    FE --> API["Go + Gin API"]
    API --> MYSQL[("MySQL")]
    API --> REDIS[("Redis")]
    API --> MINIO[("MinIO")]
    API --> KAFKA[("Kafka")]
    KAFKA --> PIPE["文档处理流水线"]
    PIPE --> TIKA["Apache Tika"]
    PIPE --> EMB["Embedding API\n可选"]
    PIPE --> ES[("Elasticsearch")]
    API --> SEARCH["检索服务"]
    SEARCH --> ES
    SEARCH --> EMB
    API --> LLM["DeepSeek / OpenAI 兼容 LLM"]
```

### 文档处理流程

```text
选择文件
  -> 浏览器计算 MD5
  -> 检查秒传或断点状态
  -> 5 MB 分片上传到 MinIO
  -> 合并为原始文档对象
  -> Kafka 发布处理任务
  -> Tika 提取文本
  -> 文本切块并写入 MySQL
  -> 可选生成 Embedding
  -> 写入 Elasticsearch 文本/向量索引
```

### RAG 问答流程

```text
用户问题
  -> JWT 与文档权限校验
  -> 向量 + BM25 混合检索，或 BM25 降级检索
  -> 拼装来源上下文和历史会话
  -> 调用大语言模型
  -> WebSocket 流式返回
  -> 展示来源并保存会话
```

### 检索模式

| Embedding 配置 | 入库方式 | 查询方式 | 适用场景 |
| --- | --- | --- | --- |
| 已配置 | 文本和向量 | kNN + BM25 + 重排 | 自然语言、语义近似问题 |
| 未配置 | 文本关键词索引 | BM25 | 错误码、编号、产品名等精确检索 |
| 配置异常 | 当前任务明确失败 | 不静默吞掉错误 | 便于发现供应商、网络或密钥故障 |

## 技术栈

| 层级 | 技术 |
| --- | --- |
| Web 前端 | Vue 3、TypeScript、Vite、Pinia、Naive UI、UnoCSS |
| API 服务 | Go、Gin、GORM、Viper、Zap、Gorilla WebSocket |
| 关系数据库 | MySQL 8 |
| 缓存与会话 | Redis 7 |
| 搜索引擎 | Elasticsearch 8.10、IK 中文分词、BM25、dense_vector |
| 对象存储 | MinIO |
| 消息队列 | Kafka、Zookeeper |
| 文档解析 | Apache Tika |
| 模型接口 | DeepSeek/OpenAI 兼容 Chat API、OpenAI 兼容 Embedding API |
| 部署 | Docker、Docker Compose、Nginx |

## 项目结构

```text
PaiSmart-RAG/
|-- cmd/server/              # 后端入口、依赖装配、路由和优雅退出
|-- configs/                 # 本地开发配置，不存放真实生产密钥
|-- deployments/             # 基础设施 Compose 与后端镜像构建文件
|-- docs/                    # 设计、部署、使用、目录和数据库文档
|-- frontend/                # Vue 3 管理端和知识问答前端
|-- homepage/                # 静态项目介绍页及 README 使用的本地截图
|-- initfile/                # 示例导入文档，仅用于演示或测试
|-- internal/                # 后端领域实现，不对外暴露
|   |-- config/              # 基础配置和运行时模型配置
|   |-- handler/             # HTTP/WebSocket 协议适配
|   |-- middleware/          # JWT、管理员鉴权和请求日志
|   |-- model/               # 数据库、搜索索引和接口模型
|   |-- pipeline/            # 文档解析、切块、向量化和索引
|   |-- repository/          # MySQL/Redis 数据访问
|   `-- service/             # 用户、上传、文档、搜索和聊天业务
|-- pkg/                     # MySQL、Redis、ES、Kafka、MinIO、Tika、LLM 等客户端
|-- go.mod                   # Go 模块与依赖版本
`-- README.md                # 项目入口文档
```

逐目录和关键文件说明见 [目录结构说明](./docs/目录结构说明.md)。

## 快速开始

下面的步骤适合本地开发和功能体验。生产环境请继续阅读[生产部署](#生产部署)和[部署运维文档](./docs/部署运维文档.md)。

### 1. 环境要求

| 工具 | 建议版本 |
| --- | --- |
| Go | 1.23+，项目工具链声明为 1.24.9 |
| Node.js | 18.20+，建议 22 LTS |
| pnpm | 8.7+，建议使用 Corepack |
| Docker Engine | 24+ |
| Docker Compose | 2.20+ |

运行完整基础设施建议至少 4 核 CPU、8 GB 内存，Elasticsearch 场景建议 16 GB 内存。

### 2. 获取代码

```bash
git clone https://github.com/SuperWangYU-8088/PaiSmart-RAG.git
cd PaiSmart-RAG
```

也可以从 Gitee 获取：

```bash
git clone https://gitee.com/wang-yudddd/pai-smart-rag.git
cd pai-smart-rag
```

### 3. 启动基础设施

```bash
docker compose -f deployments/docker-compose.yaml up -d
docker compose -f deployments/docker-compose.yaml ps
```

该 Compose 会启动 MySQL、Redis、MinIO、Tika、Kafka、Zookeeper 和 Elasticsearch。首次启动 Elasticsearch 时需要下载 IK 分词插件，耗时取决于网络环境。

开发环境端口：

| 服务 | 地址 |
| --- | --- |
| MySQL | `127.0.0.1:3307` |
| Redis | `127.0.0.1:6380` |
| MinIO API | `127.0.0.1:9000` |
| MinIO Console | `127.0.0.1:9001` |
| Tika | `127.0.0.1:9998` |
| Kafka | `127.0.0.1:9092` |
| Elasticsearch | `127.0.0.1:9200` |

> `deployments/docker-compose.yaml` 和 `configs/config.yaml` 中的默认凭据只用于本机开发。任何可被他人访问的环境都必须更换密码、JWT Secret 和 MinIO 凭据。

### 4. 配置模型

基础配置位于 `configs/config.yaml`。默认不包含真实模型密钥。

DeepSeek 示例：

```yaml
llm:
  base_url: "https://api.deepseek.com/v1"
  model: "deepseek-chat"
  api_key: ""
```

Embedding 示例：

```yaml
embedding:
  base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1"
  model: "text-embedding-v4"
  api_key: ""
  dimensions: 2048
```

首次启动时可以保持 Embedding 密钥为空，系统将使用 BM25。LLM 密钥可以在管理员登录后的“模型配置”页面填写，运行时配置写入 `configs/runtime-ai-config.yaml`。该文件已加入忽略规则，禁止提交到 Git。

### 5. 启动后端

```bash
go mod download
go run ./cmd/server
```

后端默认监听 `http://127.0.0.1:8081`。

可选验证：

```bash
curl http://127.0.0.1:8081/api/v1/upload/supported-types
```

该接口需要登录时，请直接通过前端完成验证。

### 6. 启动前端

```bash
cd frontend
corepack enable
pnpm install
pnpm dev
```

终端会显示本地访问地址。测试模式默认把 API 和 WebSocket 连接到 `localhost:8081`。

### 7. 首次登录

数据库初始化脚本会创建演示管理员。首次登录后必须修改或重置默认账号密码；生产环境不应继续使用 DDL 中的演示凭据。

首次体验建议按以下顺序进行：

1. 管理员登录并打开“模型配置”；
2. 配置 LLM，Embedding 可暂时留空；
3. 在“组织标签”创建测试组织；
4. 在“知识库”上传包含唯一关键词的 PDF、DOCX 或 TXT；
5. 等待文档解析和索引完成；
6. 使用“检索知识库”验证唯一关键词；
7. 在“聊天助手”提问并检查来源引用；
8. 删除测试文档并确认列表中不再显示。

## 生产部署

推荐拓扑为：前端对外提供 HTTP/HTTPS，后端和全部基础设施仅绑定内网或 Compose 网络。

### 部署原则

- 使用独立的数据卷保存 MySQL、Redis、MinIO 和 Elasticsearch 数据；
- 只对外开放前端端口，MySQL、Redis、MinIO 和 Elasticsearch 不直接暴露公网；
- 生产配置与代码分离，真实密钥由 Secret Manager、受限配置文件或部署平台注入；
- `runtime-ai-config.yaml` 权限建议为 `0600`，并纳入独立备份和轮换制度；
- 首次上线前替换默认用户、数据库、Redis、MinIO 和 JWT 凭据；
- 为 Nginx 配置 TLS、访问控制、上传大小和 WebSocket 超时；
- 发布前完成数据库、对象存储、Redis 会话和索引的备份策略；
- 不将任何生产 `.env`、运行时模型配置或数据库备份提交到仓库。

### 构建检查

```bash
# 后端
go test ./...
go build -o bin/paismart-rag ./cmd/server

# 前端
cd frontend
pnpm typecheck
pnpm build
```

完整的首次部署、升级、回滚、健康检查、日志、备份和恢复步骤见[部署运维文档](./docs/部署运维文档.md)。

## 使用指南

### 管理员

1. 创建和维护组织标签；
2. 为用户分配组织范围；
3. 配置 LLM、Embedding 和回答规则；
4. 检查知识库文件与索引状态；
5. 管理用户和查看会话；
6. 定期轮换凭据、备份数据并检查日志。

### 普通用户

1. 登录并确认当前主组织；
2. 上传文档并正确选择私有、组织或公开范围；
3. 使用准确关键词验证文档已进入索引；
4. 在聊天助手中提出具体问题；
5. 根据来源引用核对原文；
6. 不在问题中提交密码、Token、私钥或未脱敏生产数据。

### 提问建议

推荐：

- “根据《数据库恢复手册》，按顺序列出恢复步骤并注明来源。”
- “错误码 E1024 的原因和处理方式是什么？”
- “只依据知识库回答，缺少信息时明确说明。”

不推荐：

- “这个怎么处理？”
- “把所有文档总结一下。”
- 在问题中粘贴生产密码、访问令牌或个人敏感信息。

更完整的页面操作、权限规则和故障提示见[使用手册](./docs/使用手册.md)。

## 配置说明

| 配置区 | 关键项 | 说明 |
| --- | --- | --- |
| `server` | `port`、`mode` | API 监听端口和 Gin 模式 |
| `database.mysql` | `dsn` | MySQL 连接串，要求 utf8mb4 |
| `database.redis` | `addr`、`password` | Token 黑名单、上传状态和会话 |
| `jwt` | `secret`、过期时间 | Token 签名与生命周期 |
| `kafka` | `brokers`、`topic` | 文档异步处理任务 |
| `minio` | endpoint、凭据、bucket | 分片和合并文件对象 |
| `tika` | `server_url` | 文档文本提取服务 |
| `elasticsearch` | addresses、index | BM25 和向量检索 |
| `embedding` | base_url、model、dimensions | 可选，未配置时走 BM25 |
| `llm` | base_url、model、generation | 流式问答模型和生成参数 |

配置字段的完整语义见[详细设计文档](./docs/详细设计文档.md)。

## API 概览

所有业务接口使用 `/api/v1` 前缀。

| 模块 | 主要接口 |
| --- | --- |
| 用户 | 注册、登录、刷新、资料、退出、主组织 |
| 上传 | 秒传检查、分片上传、合并、状态、支持类型 |
| 文档 | 可访问列表、本人上传、预览、下载、删除 |
| 搜索 | 混合检索或 BM25 降级检索 |
| 会话 | 本人会话列表 |
| 聊天 | WebSocket 连接、停止令牌 |
| 管理 | 用户、组织标签、全部会话、模型配置 |

管理员接口同时要求有效 JWT 和 `ADMIN` 角色。详细路由、请求参数和状态码见[详细设计文档](./docs/详细设计文档.md)。

## 安全说明

- 真实 API Key、JWT Secret、数据库密码和 MinIO Secret 不得提交到 Git；
- 模型配置页面仅管理员可访问，日志禁止记录完整密钥和请求体；当前接口仍会向管理员返回配置值，生产环境应优先改造成密钥遮罩和“保留原密钥”更新语义；
- 用户退出后，Access Token 会进入 Redis 黑名单；
- 文档搜索和预览必须在服务端执行权限过滤；
- WebSocket 校验 Token、黑名单和同源策略；
- 扫描 PDF 可能需要额外 OCR 服务，Tika 不保证识别图片文字；
- 模型回答可能出错，重要结论必须回看引用原文；
- 项目不会根据知识库内容自动获得更高系统权限。

如果某个密钥曾进入提交历史，应在供应商侧立即撤销并重新生成，仅删除文件中的明文并不能消除泄露风险。

## 项目文档

| 文档 | 内容 | 适用读者 |
| --- | --- | --- |
| [文档中心](./docs/README.md) | 阅读顺序、文档边界和维护约定 | 所有人 |
| [系统设计文档](./docs/系统设计文档.md) | 定位、架构、数据模型、安全和核心流程 | 架构、研发、测试 |
| [详细设计文档](./docs/详细设计文档.md) | 路由、服务、索引、WebSocket 和异常补偿 | 研发、测试 |
| [目录结构说明](./docs/目录结构说明.md) | 每个目录和关键文件的职责 | 二次开发人员 |
| [部署运维文档](./docs/部署运维文档.md) | 部署、升级、监控、备份、恢复和排障 | 运维、平台管理员 |
| [使用手册](./docs/使用手册.md) | 页面操作、权限、上传、检索和聊天 | 管理员、普通用户 |
| [与 PaiOps 集成建议](./docs/运维产品改造建议.md) | 产品边界及与运维平台的集成方式 | 产品、架构 |
| [数据库 DDL](./docs/ddl.sql) | MySQL 表结构和演示初始化数据 | 后端、DBA |

## 已知限制与路线图

当前版本已经具备完整的 RAG 主链路，但仍建议优先补齐以下工程能力：

- 自动化单元、集成和端到端测试；
- 文档上传、解析、向量化和索引的独立状态机；
- 失败任务重试、死信队列和重新索引任务；
- 使用 `userId/fileMd5/objectId` 生成不可冲突的 MinIO 对象路径；
- 删除任务的可重试补偿记录；
- LLM/Embedding 超时、重试、熔断、配额和成本统计；
- 审计日志、请求 ID、指标和分布式追踪；
- OIDC/MFA、细粒度 RBAC 和真正的多租户边界；
- 文档版本、批量操作、OCR 和更多解析质量检测。

## 参与开发

提交变更前建议至少执行：

```bash
go test ./...

cd frontend
pnpm typecheck
pnpm lint
pnpm build
```

提交说明建议使用清晰的中文范围，例如：

```text
文档：补充 Docker 部署和备份恢复说明
后端：修复文档删除时的索引清理
前端：完善知识库上传状态提示
安全：移除示例配置中的真实密钥
```

---

PaiSmart RAG 适合用作企业知识库、内部文档问答和上层智能应用的检索服务。对于告警、事件、审批、Runbook 和受控执行等运维领域能力，建议交由独立的 PaiOps 平台负责，通过 API 与本项目集成。
