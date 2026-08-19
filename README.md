# 题库考试（exam）

在线题库与考试系统：管理题库、题目、试卷与考试，支持按题库自动组卷、提交作答与自动判分，并提供题库统计。

纯 Go 标准库实现（`net/http` + 标准库），零第三方依赖，内存存储。

## 运行

```bash
go run ./cmd/server
# 或
go build -o server ./cmd/server && ./server
```

环境变量：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `ADDR` | `:8080` | 完整监听地址（覆盖 PORT） |
| `MAX_PAGE_SIZE` | `100` | 分页最大条数 |
| `LOG_LEVEL` | `info` | 日志级别（debug/info/warn/error） |


## API 一览

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/banks` | 创建题库 |
| `GET /api/banks` | 分页查询题库列表 |
| `GET /api/banks/{id}` | 查询单个题库 |
| `PUT /api/banks/{id}` | 更新题库 |
| `DELETE /api/banks/{id}` | 删除题库 |
| `POST /api/questions` | 创建题目 |
| `GET /api/questions` | 分页查询题目列表 |
| `GET /api/questions/{id}` | 查询单个题目 |
| `PUT /api/questions/{id}` | 更新题目 |
| `DELETE /api/questions/{id}` | 删除题目 |
| `POST /api/papers` | 创建试卷 |
| `GET /api/papers` | 分页查询试卷列表 |
| `GET /api/papers/{id}` | 查询单个试卷 |
| `PUT /api/papers/{id}` | 更新试卷 |
| `DELETE /api/papers/{id}` | 删除试卷 |
| `POST /api/exams` | 创建考试 |
| `GET /api/exams` | 分页查询考试列表 |
| `GET /api/exams/{id}` | 查询单个考试 |
| `PUT /api/exams/{id}` | 更新考试 |
| `DELETE /api/exams/{id}` | 删除考试 |
| `POST /api/records` | 创建答题记录 |
| `GET /api/records` | 分页查询答题记录列表 |
| `GET /api/records/{id}` | 查询单个答题记录 |
| `PUT /api/records/{id}` | 更新答题记录 |
| `DELETE /api/records/{id}` | 删除答题记录 |
| `POST /api/papers/compose` | 按题库自动组卷 |
| `POST /api/exams/{id}/answers` | 提交作答 |
| `POST /api/exams/{id}/grade` | 自动判分 |
| `GET /api/banks/{id}/stats` | 题库统计 |

统一响应结构：`{"code":0,"message":"ok","data":...}`；错误时 `code` 非 0 且 `message` 说明原因。

## 目录结构

```
origin/
├── cmd/server/        # 入口
├── internal/
│   ├── app/           # 依赖装配
│   ├── config/        # 环境变量配置
│   ├── model/         # 领域模型
│   ├── store/         # 数据访问（内存实现）
│   ├── service/       # 业务逻辑
│   └── handler/       # HTTP 处理器
└── pkg/
    ├── httpx/         # 统一响应与分页
    ├── idgen/         # ID 生成
    └── logger/        # 分级日志
```
