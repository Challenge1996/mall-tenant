# 多商户电商SaaS管理平台

一个功能完整的多商户电商SaaS管理平台，采用前后端分离架构开发。

## 项目概述

本项目是一个多商户电商SaaS管理平台，支持多租户管理、商品管理、订单管理、数据分析等功能。当前已完成平台端登录模块的开发。

## 技术栈

### 后端
- **框架**: go-zero (Go语言微服务框架)
- **数据库**: MySQL 8.0+
- **认证**: JWT (JSON Web Token)
- **密码加密**: bcrypt

### 前端
- **框架**: Vue 3 (Composition API)
- **构建工具**: Vite 5
- **UI组件库**: Element Plus
- **状态管理**: Pinia
- **路由**: Vue Router 4
- **HTTP客户端**: Axios

### 开发环境
- **Go**: 1.21+
- **Node.js**: 18+
- **npm**: 9+

## 项目结构

```
mall-tenant/
├── assets/                    # 资源文件目录
│   └── init.sql               # 数据库初始化脚本
├── backend/                   # 后端服务目录
│   ├── api/                   # API定义文件
│   │   └── platform.api       # 平台端API定义
│   ├── etc/                   # 配置文件目录
│   │   └── platform.yaml      # 服务配置文件
│   ├── internal/              # 内部代码目录
│   │   ├── config/            # 配置结构体
│   │   ├── handler/           # HTTP处理器
│   │   ├── logic/             # 业务逻辑层
│   │   ├── middleware/        # 中间件
│   │   ├── model/             # 数据模型
│   │   ├── svc/               # 服务上下文
│   │   └── utils/             # 工具函数
│   ├── main.go                # 程序入口
│   └── go.mod                 # Go模块依赖
├── frontend/                  # 前端项目目录
│   ├── src/                   # 源码目录
│   │   ├── api/               # API接口封装
│   │   ├── router/            # 路由配置
│   │   ├── store/             # 状态管理
│   │   ├── utils/             # 工具函数
│   │   └── views/             # 页面组件
│   ├── index.html             # HTML入口
│   ├── package.json           # npm依赖配置
│   └── vite.config.js         # Vite配置
├── scripts/                   # 脚本目录
│   ├── start.sh               # 一键启动脚本
│   └── stop.sh                # 一键关闭脚本
└── README.md                  # 项目说明文档
```

## 已完成功能

### 平台端登录模块

#### 后端API接口

| 接口路径 | 方法 | 说明 | 是否需要认证 |
|---------|------|------|-------------|
| `/api/platform/login` | POST | 管理员登录 | 否 |
| `/api/platform/logout` | POST | 退出登录 | 是 |
| `/api/platform/admin/info` | GET | 获取个人信息 | 是 |
| `/api/platform/admin/info` | PUT | 修改个人信息 | 是 |
| `/api/platform/admin/password` | PUT | 修改密码 | 是 |

#### 前端功能

1. **登录页面**
   - 用户名/密码登录表单
   - 表单验证
   - 登录成功后存储JWT令牌
   - 记住登录状态

2. **路由拦截**
   - 未登录用户自动跳转登录页
   - 已登录用户访问登录页自动跳转首页
   - 路由守卫检查JWT有效性

3. **JWT管理**
   - Token本地存储
   - 请求自动携带Authorization头
   - Token过期自动清理并重定向

4. **个人信息管理**
   - 查看个人信息（用户名、昵称、手机号、邮箱）
   - 修改个人基本信息
   - 修改密码（需要验证原密码）

5. **退出登录**
   - 清除本地Token
   - 清除用户状态
   - 跳转到登录页

## 快速开始

### 环境准备

1. **安装MySQL** (版本8.0+)
2. **安装Go** (版本1.21+)
3. **安装Node.js** (版本18+)

### 数据库初始化

1. 登录MySQL:
```bash
mysql -u root -p
```

2. 执行初始化脚本:
```sql
source /path/to/mall-tenant/assets/init.sql
```

3. 修改后端配置文件 `backend/etc/platform.yaml` 中的数据库连接信息:
```yaml
MySQL:
  DataSource: root:your_password@tcp(127.0.0.1:3306)/mall_tenant?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai
```

### 一键启动

```bash
# 进入项目根目录
cd /path/to/mall-tenant

# 执行启动脚本
./scripts/start.sh
```

启动脚本会自动:
1. 检查开发环境
2. 安装后端依赖
3. 安装前端依赖
4. 启动后端服务 (端口: 8080)
5. 启动前端服务 (端口: 3000)

### 访问系统

- **前端页面**: http://127.0.0.1:3000
- **后端API**: http://127.0.0.1:8080

### 默认账号

- 用户名: `admin`
- 密码: `admin123`

### 一键关闭

```bash
./scripts/stop.sh
```

## 手动启动

如果需要手动启动，可以按以下步骤操作:

### 启动后端服务

```bash
cd backend
go mod tidy
go run main.go -f etc/platform.yaml
```

### 启动前端服务

```bash
cd frontend
npm install
npm run dev
```

## API接口详情

### 1. 登录接口

**请求**: `POST /api/platform/login`

**请求体**:
```json
{
  "username": "admin",
  "password": "admin123"
}
```

**响应**:
```json
{
  "code": 200,
  "message": "登录成功",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expiresIn": 86400
  }
}
```

### 2. 获取个人信息

**请求**: `GET /api/platform/admin/info`

**请求头**:
```
Authorization: Bearer {token}
```

**响应**:
```json
{
  "code": 200,
  "message": "获取成功",
  "data": {
    "id": 1,
    "username": "admin",
    "nickname": "超级管理员",
    "avatar": "",
    "phone": "13800138000",
    "email": "admin@mall-tenant.com"
  }
}
```

### 3. 修改个人信息

**请求**: `PUT /api/platform/admin/info`

**请求头**:
```
Authorization: Bearer {token}
```

**请求体**:
```json
{
  "nickname": "新昵称",
  "phone": "13900139000",
  "email": "new@example.com"
}
```

### 4. 修改密码

**请求**: `PUT /api/platform/admin/password`

**请求头**:
```
Authorization: Bearer {token}
```

**请求体**:
```json
{
  "oldPassword": "admin123",
  "newPassword": "newpassword123"
}
```

### 5. 退出登录

**请求**: `POST /api/platform/logout`

**请求头**:
```
Authorization: Bearer {token}
```

## 安全特性

1. **JWT认证**: 所有需要认证的接口都需要携带有效的JWT令牌
2. **登录拦截**: JWT中间件自动验证请求头中的令牌
3. **密码加密**: 使用bcrypt算法加密存储密码
4. **密码强度**: 新密码长度至少6位
5. **跨域配置**: 后端已配置CORS，支持前端跨域访问

## 端口说明

| 服务 | 端口 | 说明 |
|------|------|------|
| 后端API | 8080 | Go-Zero HTTP服务 |
| 前端Web | 3000 | Vite开发服务器 |

## 商户管理API接口详情

### 1. 新增商户

**请求**: `POST /api/platform/tenant`

**请求头**:
```
Authorization: Bearer {token}
Content-Type: application/json
```

**请求体**:
```json
{
  "shopName": "测试店铺",
  "validFrom": "2024-01-01",
  "validTo": "2024-12-31",
  "contactName": "张三",
  "contactPhone": "13800138000",
  "contactEmail": "test@example.com",
  "shopAddress": "北京市朝阳区xxx街道xxx号",
  "businessLicense": "91110000MA00xxxxxx",
  "shopLogo": "https://example.com/logo.png",
  "description": "这是一家测试店铺"
}
```

**响应**:
```json
{
  "code": 200,
  "message": "创建成功",
  "data": {
    "tenantId": "MT00000001"
  }
}
```

### 2. 编辑商户

**请求**: `PUT /api/platform/tenant`

**请求头**:
```
Authorization: Bearer {token}
Content-Type: application/json
```

**请求体**:
```json
{
  "id": 1,
  "shopName": "更新后的店铺名称",
  "contactPhone": "13900139000"
}
```

**响应**:
```json
{
  "code": 200,
  "message": "更新成功"
}
```

### 3. 商户列表查询

**请求**: `GET /api/platform/tenant/list?page=1&pageSize=10&shopName=测试&shopStatus=1`

**请求头**:
```
Authorization: Bearer {token}
```

**查询参数**:
| 参数名 | 类型 | 必填 | 说明 |
|-------|------|------|------|
| page | int | 否 | 页码，默认1 |
| pageSize | int | 否 | 每页数量，默认10 |
| shopName | string | 否 | 店铺名称（模糊搜索） |
| contactPhone | string | 否 | 联系电话（模糊搜索） |
| shopStatus | int | 否 | 店铺状态：0-禁用，1-启用 |

**响应**:
```json
{
  "code": 200,
  "message": "查询成功",
  "data": {
    "list": [
      {
        "id": 1,
        "tenantId": "MT00000001",
        "shopName": "测试店铺",
        "shopStatus": 1,
        "validFrom": "2024-01-01",
        "validTo": "2024-12-31",
        "contactName": "张三",
        "contactPhone": "13800138000",
        "contactEmail": "test@example.com",
        "shopAddress": "北京市朝阳区xxx街道xxx号",
        "businessLicense": "91110000MA00xxxxxx",
        "shopLogo": "https://example.com/logo.png",
        "description": "这是一家测试店铺",
        "createdAt": "2024-01-01 10:00:00",
        "updatedAt": "2024-01-01 10:00:00"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```

### 4. 商户详情查询

**请求**: `GET /api/platform/tenant/1`

**请求头**:
```
Authorization: Bearer {token}
```

**响应**:
```json
{
  "code": 200,
  "message": "查询成功",
  "data": {
    "id": 1,
    "tenantId": "MT00000001",
    "shopName": "测试店铺",
    "shopStatus": 1,
    "validFrom": "2024-01-01",
    "validTo": "2024-12-31",
    "contactName": "张三",
    "contactPhone": "13800138000",
    "contactEmail": "test@example.com",
    "shopAddress": "北京市朝阳区xxx街道xxx号",
    "businessLicense": "91110000MA00xxxxxx",
    "shopLogo": "https://example.com/logo.png",
    "description": "这是一家测试店铺",
    "createdAt": "2024-01-01 10:00:00",
    "updatedAt": "2024-01-01 10:00:00"
  }
}
```

### 5. 启用/禁用商户

**请求**: `PUT /api/platform/tenant/status`

**请求头**:
```
Authorization: Bearer {token}
Content-Type: application/json
```

**请求体**:
```json
{
  "id": 1,
  "shopStatus": 0
}
```

**响应**:
```json
{
  "code": 200,
  "message": "商户已禁用"
}
```

### 6. 删除商户

**请求**: `DELETE /api/platform/tenant/1`

**请求头**:
```
Authorization: Bearer {token}
```

**响应**:
```json
{
  "code": 200,
  "message": "删除成功"
}
```

## 后续开发计划

- [x] 商户管理模块
- [ ] 商品管理模块
- [ ] 订单管理模块
- [ ] 数据分析模块
- [ ] 权限管理模块
- [ ] 系统配置模块

## 许可证

MIT License
