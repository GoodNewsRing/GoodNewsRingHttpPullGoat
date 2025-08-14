# GoodNewsRingHttpPullGoat

HTTP拉取指标数据提供器 - 为GoodNewsRingApiServer提供可拉取的指标数据

## 项目概述

GoodNewsRingHttpPullGoat是一个HTTP API服务器，用于模拟各种指标数据源，供GoodNewsRingApiServer通过HTTP拉取模式获取数据。与HttpPushGoat相反，这是一个被动的数据提供服务。

## 功能特性

- 🌐 **HTTP API服务器**: 提供RESTful API供外部系统拉取数据
- 📊 **多指标支持**: 支持配置多种不同类型的指标数据
- 🔄 **实时数据生成**: 动态生成模拟指标数据
- 🔐 **认证支持**: 支持API Token认证
- 📈 **数据格式**: 支持JSON、XML等多种数据格式
- 🎛️ **Web管理界面**: 提供图形化界面管理指标配置
- 📝 **日志记录**: 详细记录API访问日志

## 架构设计

### 技术栈
- **后端**: Go 1.21+
- **Web框架**: Gin
- **前端**: HTML + CSS + JavaScript
- **端口**: 62571

### 项目结构
```
GoodNewsRingHttpPullGoat/
├── main.go                 # 主程序入口
├── go.mod                  # Go模块文件
├── go.sum                  # Go依赖锁定文件
├── README.md               # 项目说明
├── models/                 # 数据模型
│   └── metric.go          # 指标数据模型
├── handlers/               # HTTP处理器
│   ├── api.go             # API处理器
│   └── web.go             # Web界面处理器
├── services/               # 业务逻辑
│   └── generator.go       # 数据生成器
├── static/                 # 静态文件
│   ├── index.html         # 主页面
│   ├── css/
│   │   └── style.css      # 样式文件
│   └── js/
│       └── app.js         # 前端逻辑
└── config/                 # 配置文件
    └── config.go          # 配置管理
```

### API设计

#### 1. 获取指标数据
```
GET /api/metrics/{metric_id}
```
- 返回指定指标的当前数值
- 支持认证头部验证

#### 2. 获取所有指标列表
```
GET /api/metrics
```
- 返回所有可用指标的列表

#### 3. 管理API
```
POST /api/metrics          # 创建新指标
PUT /api/metrics/{id}      # 更新指标配置
DELETE /api/metrics/{id}   # 删除指标
```

### 数据模型

```go
type Metric struct {
    ID          int     `json:"id"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Value       float64 `json:"value"`
    Unit        string  `json:"unit"`
    DataType    string  `json:"data_type"`    // number, percentage, count
    MinValue    float64 `json:"min_value"`
    MaxValue    float64 `json:"max_value"`
    ChangeRate  float64 `json:"change_rate"`  // 变化率
    AuthToken   string  `json:"auth_token"`   // 认证令牌
    Format      string  `json:"format"`       // json, xml
    Active      bool    `json:"active"`
    CreatedAt   string  `json:"created_at"`
    UpdatedAt   string  `json:"updated_at"`
}
```

## 与GoodNewsRingApiServer集成

1. **拉取模式配置**: 在捷音坊中创建HTTP API类型指标，选择"拉取模式"
2. **API端点配置**: 配置HttpPullGoat的API端点URL
3. **认证配置**: 配置API Token进行身份验证
4. **数据格式**: 指定数据格式和字段映射
5. **拉取频率**: 设置数据拉取的时间间隔

## 运行方式

```bash
# 启动服务
go run main.go

# 访问Web界面
http://localhost:62571

# API端点示例
http://localhost:62571/api/metrics/1
```

## 开发计划

1. ✅ 项目初始化和架构设计
2. ⏳ 创建Go项目结构
3. ⏳ 实现核心API功能
4. ⏳ 创建Web管理界面
5. ⏳ 集成测试
6. ⏳ 与GoodNewsRingApiServer集成测试
