# 实验样本污染判定 API 服务

实验平台后端 API 服务，用于判定多个实验之间是否存在样本污染，并给出结论可信度。

## 项目结构

```
.
├── src/
│   ├── cmd/
│   │   └── main.go                 # 应用入口
│   ├── internal/
│   │   ├── config/                 # 配置加载
│   │   ├── controllers/            # HTTP 请求处理
│   │   ├── db/                    # 数据库连接和 Schema
│   │   ├── dto/                   # 请求响应结构
│   │   ├── models/                # 数据模型
│   │   ├── repositories/          # 数据访问层
│   │   ├── routes/                # 路由配置
│   │   ├── services/              # 业务逻辑层
│   │   ├── seed/                  # 种子数据
│   │   └── utils/                 # 工具函数
│   └── tests/
│       ├── http/                   # HTTP 接口测试
│       ├── integration/            # 集成测试
│       └── unit/                  # 单元测试
│           ├── dto/                # DTO 单元测试
│           ├── models/             # 模型单元测试
│           └── utils/              # 工具函数单元测试
├── scripts/
│   └── test_api.sh               # curl 测试脚本
├── config.yaml                    # 配置文件
├── docker-compose.yml             # PostgreSQL 数据库容器
├── go.mod                        # Go 依赖
└── README.md                     # 项目说明
```

## 核心模块

- **实验方案 API** - 增删改查实验
- **实验层 API** - 管理实验流量分层
- **人群规则 API** - 定义用户分群规则
- **样本分组 API** - 管理实验变体分组
- **曝光日志导入** - 批量导入用户曝光记录
- **样本重叠计算** - 计算用户重叠情况
- **污染风险评分** - 评估实验污染风险等级
- **结论可信度计算** - 评估实验结论可信度
- **风险报告查询** - 查询污染案例报告

## 核心 API

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/experiments | 创建实验 |
| GET | /api/v1/experiments | 获取所有实验 |
| GET | /api/v1/experiments/:id | 获取实验详情 |
| PUT | /api/v1/experiments/:id | 更新实验 |
| DELETE | /api/v1/experiments/:id | 删除实验 |
| POST | /api/v1/layers | 创建实验层 |
| GET | /api/v1/layers | 获取所有实验层 |
| POST | /api/v1/audience-rules | 创建人群规则 |
| GET | /api/v1/audience-rules | 获取所有人群规则 |
| POST | /api/v1/variant-groups | 创建样本分组 |
| GET | /api/v1/variant-groups | 获取所有样本分组 |
| POST | /api/v1/exposure-logs/import | 导入曝光日志 |
| GET | /api/v1/exposure-logs | 获取曝光日志 |
| POST | /api/v1/analysis/pollution-check | **污染检测** |
| POST | /api/v1/analysis/confidence-score | **可信度计算** |
| GET | /api/v1/analysis/risk-reports | 查询风险报告 |
| GET | /health | 健康检查 |

## 安装依赖

```bash
go mod tidy
```

## 启动数据库

```bash
docker-compose up -d
```

## 初始化数据库

应用启动时自动创建 Schema，无需手动执行。

## 初始化种子数据

如需初始化种子数据（40+ 条记录），需要修改 main.go 添加 seed 调用：

```go
// 在 db.InitSchema(database) 之后添加
seeder := seed.NewSeeder(database)
if err := seeder.Seed(); err != nil {
    log.Printf("Warning: Failed to seed data: %v", err)
}
```

## 启动服务

```bash
go run src/cmd/main.go
```

服务将在 http://localhost:8080 启动。

## 测试命令

### 单元测试

```bash
go test ./src/tests/unit/... -v
```

### HTTP 接口测试

```bash
go test ./src/tests/http/... -v
```

### 集成测试（需要数据库）

```bash
go test ./src/tests/integration/... -v
```

### 运行所有测试

```bash
go test ./src/... -v
```

## curl 测试示例

### 健康检查

```bash
curl http://localhost:8080/health
```

### 创建实验

```bash
curl -X POST http://localhost:8080/api/v1/experiments \
  -H "Content-Type: application/json" \
  -d '{"name": "Test_Experiment", "owner": "alice", "status": "draft"}'
```

### 获取所有实验

```bash
curl http://localhost:8080/api/v1/experiments
```

### 创建实验层

```bash
curl -X POST http://localhost:8080/api/v1/layers \
  -H "Content-Type: application/json" \
  -d '{"name": "Layer_A", "traffic_cap": 100}'
```

### 获取所有实验层

```bash
curl http://localhost:8080/api/v1/layers
```

### 创建人群规则

```bash
curl -X POST http://localhost:8080/api/v1/audience-rules \
  -H "Content-Type: application/json" \
  -d '{"tag": "all_users", "expression": "true"}'
```

### 获取所有人群规则

```bash
curl http://localhost:8080/api/v1/audience-rules
```

### 导入曝光日志

```bash
curl -X POST http://localhost:8080/api/v1/exposure-logs/import \
  -H "Content-Type: application/json" \
  -d '{
    "logs": [
      {"user_key": "user001", "experiment_id": 1, "exposed_at": "2024-01-15T10:00:00Z"},
      {"user_key": "user001", "experiment_id": 2, "exposed_at": "2024-01-15T11:00:00Z"},
      {"user_key": "user002", "experiment_id": 1, "exposed_at": "2024-01-15T10:30:00Z"}
    ]
  }'
```

### 污染检测 (核心 API)

```bash
curl -X POST http://localhost:8080/api/v1/analysis/pollution-check \
  -H "Content-Type: application/json" \
  -d '{"experiment_ids": [1, 2, 4, 5]}'
```

响应示例：

```json
{
  "total_cases": 3,
  "high_risk_cases": 1,
  "medium_risk_cases": 2,
  "low_risk_cases": 0,
  "pollution_cases": [
    {
      "experiment_id": 4,
      "related_experiment_id": 5,
      "severity": "high",
      "reason": "实验层相同且人群规则完全相同，高风险污染",
      "overlap_percentage": 85.5,
      "affected_users_count": 2
    }
  ]
}
```

### 可信度计算 (核心 API)

```bash
curl -X POST http://localhost:8080/api/v1/analysis/confidence-score \
  -H "Content-Type: application/json" \
  -d '{"experiment_id": 1}'
```

响应示例：

```json
{
  "experiment_id": 1,
  "score": 85,
  "summary": "实验结论可信度较高，样本量充足，观测窗口足够",
  "metrics_evaluated": ["样本量", "观测窗口", "曝光分布"],
  "observation_days": 30,
  "issues": []
}
```

### 查询风险报告

```bash
curl "http://localhost:8080/api/v1/analysis/risk-reports?page=1&page_size=10"
```

## 领域规则

1. **同一用户在互斥实验内重复曝光判为污染** - 检测用户在不同实验中的曝光时间重叠
2. **实验窗口重叠越长污染权重越高** - 重叠比例超过 50% 为高风险，20-50% 为中风险
3. **人群规则完全相同且实验层相同需要高风险提示** - 强制标记为高风险
4. **关键指标观测窗口不足时结论可信度降低** - 观测窗口 < 7 天扣 25 分，< 14 天扣 10 分

## 种子数据说明

种子数据包含 40+ 条记录，涵盖：

- 5 个实验层 (Layer_A ~ Layer_E)
- 10 个人群规则 (all_users, new_users, active_users 等)
- 10 个实验 (正常实验、重叠实验、污染案例、低可信结论)
- 21 个样本分组
- 5 个指标定义
- 45+ 条曝光日志
- 4 个污染案例
- 6 个可信度报告

### 重置种子数据

由于使用了 `ON CONFLICT DO NOTHING`，重新运行 seed 不会更新现有数据。
如需完全重置，可删除并重建数据库：

```bash
docker-compose down -v
docker-compose up -d
```

## 技术栈

- Go 1.21
- Gin (Web 框架)
- PostgreSQL (数据库)
- lib/pq (PostgreSQL 驱动)

## 目标用户

- 实验平台运营
- 数据分析师
- 后端工程师
