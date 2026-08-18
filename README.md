# 在线教育平台（online-education）

一个纯 Go 标准库实现的在线教育平台后端，零第三方依赖，采用标准工程分层（`cmd` / `internal` / `pkg`），开箱即跑。

## 功能概览

- **7 个领域实体**：讲师（instructor）、学生（student）、课程（course）、章节（chapter）、报名（enrollment）、学习记录（progress）、评价（review）。
- **课程状态机**：`draft → published → archived`。
- **报名状态机**：`active → completed / cancelled`。
- **自动完成判定**：当某报名下所有章节的学习记录都标记为 `completed` 时，报名自动流转为 `completed`。
- **跨实体校验**：报名校验学生/课程存在且课程已发布；学习记录校验报名/章节存在；评价校验已报名且报名状态为 active/completed。
- **多报表**：课程报表（报名人数/平均评分/完成率）、讲师报表、全局统计、数据导出汇总。
- **中间件**：鉴权（Bearer token + 角色）、令牌桶限流、请求日志、panic 恢复。

## 运行方式

```bash
cd origin
go run ./cmd/server
# 或
go build -o /tmp/onlineedu ./cmd/server && /tmp/onlineedu
```

服务默认监听 `:8080`，可通过环境变量配置：

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `PORT` | `8080` | 监听端口 |
| `ADDR` | 空 | 覆盖完整监听地址（如 `127.0.0.1:9090`） |
| `MAX_PAGE_SIZE` | `100` | 分页最大页大小 |
| `LOG_LEVEL` | `info` | 日志级别：debug/info/warn/error |

## 金额单位

所有金额字段（课程 `price`）均为 **int64「分」**。例如 `price: 9900` 表示 ¥99.00。

## 鉴权说明

写操作通过 `Authorization: Bearer role:<角色>` 传递身份，角色取值：`student`、`instructor`、`admin`。

- 未携带或非法 token 返回 `401`。
- 角色不满足接口要求返回 `403`。
- 无 token 的请求仅能访问公开的读取接口。

示例：

```bash
curl -H "Authorization: Bearer role:admin" -X POST http://localhost:8080/api/instructors \
  -d '{"name":"王讲师","title":"高级讲师","bio":"十年经验"}'
```

## 统一响应结构

```json
{"code": 0, "message": "ok", "data": { ... }}
```

错误码：`400` 校验失败、`401` 未授权、`403` 权限不足、`404` 记录不存在、`409` 冲突、`429` 请求过于频繁、`500` 服务器错误。

## API 一览

| 方法 | 路径 | 角色要求 | 说明 |
|---|---|---|---|
| POST | `/api/instructors` | admin | 创建讲师 |
| GET | `/api/instructors` | - | 讲师列表（分页 + 关键字筛选） |
| GET | `/api/instructors/{id}` | - | 讲师详情 |
| PUT | `/api/instructors/{id}` | admin/instructor | 更新讲师 |
| DELETE | `/api/instructors/{id}` | admin | 删除讲师 |
| POST | `/api/students` | - | 创建学生 |
| GET | `/api/students` | - | 学生列表（分页 + 关键字筛选） |
| GET | `/api/students/{id}` | - | 学生详情 |
| PUT | `/api/students/{id}` | admin/student | 更新学生 |
| DELETE | `/api/students/{id}` | admin | 删除学生 |
| POST | `/api/courses` | admin/instructor | 创建课程 |
| GET | `/api/courses` | - | 课程列表（分类/状态/讲师/价格区间/关键字筛选） |
| GET | `/api/courses/{id}` | - | 课程详情 |
| PUT | `/api/courses/{id}` | admin/instructor | 更新课程（含状态流转） |
| DELETE | `/api/courses/{id}` | admin/instructor | 删除课程（存在进行中报名时拒绝） |
| POST | `/api/chapters` | admin/instructor | 创建章节 |
| GET | `/api/chapters` | - | 章节列表（按课程/关键字筛选） |
| GET | `/api/chapters/{id}` | - | 章节详情 |
| PUT | `/api/chapters/{id}` | admin/instructor | 更新章节 |
| DELETE | `/api/chapters/{id}` | admin/instructor | 删除章节 |
| POST | `/api/enrollments` | student/admin | 报名（课程须已发布） |
| GET | `/api/enrollments` | - | 报名列表（学生/课程/状态筛选） |
| GET | `/api/enrollments/{id}` | - | 报名详情 |
| PUT | `/api/enrollments/{id}` | admin | 更新报名状态（状态机流转） |
| DELETE | `/api/enrollments/{id}` | admin | 删除报名 |
| POST | `/api/progress` | student/admin | 创建学习记录 |
| GET | `/api/progress` | - | 学习记录列表 |
| GET | `/api/progress/{id}` | - | 学习记录详情 |
| PUT | `/api/progress/{id}` | student/admin | 更新学习进度（可触发自动完成） |
| DELETE | `/api/progress/{id}` | admin | 删除学习记录 |
| POST | `/api/reviews` | student/admin | 创建评价（须已报名且状态允许） |
| GET | `/api/reviews` | - | 评价列表（课程/评分区间筛选） |
| GET | `/api/reviews/{id}` | - | 评价详情 |
| PUT | `/api/reviews/{id}` | admin | 更新评价 |
| DELETE | `/api/reviews/{id}` | admin | 删除评价 |
| GET | `/api/export/summary` | admin | 导出全局汇总 JSON |

分页参数：`?page=1&size=20`（`size` 受 `MAX_PAGE_SIZE` 上限约束）。

## 项目结构

```
origin/
├── cmd/server/main.go        # 入口：配置加载、依赖装配、优雅关闭
├── internal/
│   ├── app/                  # 依赖装配 store -> service -> handler
│   ├── config/               # 环境变量配置
│   ├── model/                # 领域模型 + 校验 + 状态机
│   ├── store/                # Store 接口 + 内存实现
│   ├── service/              # 业务逻辑 + 报表
│   └── handler/              # 路由 + 中间件 + DTO
└── pkg/
    ├── httpx/                # 统一响应、分页、JSON 解析
    ├── idgen/                # Hex ID 生成
    └── logger/               # 分级日志
```

## 测试

```bash
cd origin
go test ./...
```

覆盖 store（CRUD + 冲突 + 并发）、service（状态机全路径、跨实体校验、报表、自动完成、边界）、handler（接口 + 中间件）与 model（校验 + 状态机）。
