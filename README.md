# Gin 用户管理 API

一个完整的 Gin Web 应用程序，具有用户管理功能，包含前后端 API 和 JWT 认证。

## 功能特性

- **用户注册与认证**，使用 JWT 令牌
- **前端 API** 用于用户操作（公开路由）
- **后端 API** 用于管理员操作（受保护路由）
- **基于角色的访问控制**（用户/管理员）
- 使用 bcrypt 进行**密码哈希**
- 使用 GORM 和 MySQL 进行**数据库集成**
- 支持**跨域请求 (CORS)**
- 使用 .env 文件进行**环境配置**
- **清晰的架构**，包含仓库、服务和处理器层

## 项目结构

```
gin_me/
├── config/          # 配置管理
├── dto/             # 数据传输对象
├── handlers/        # HTTP 处理器（控制器）
├── middleware/      # 自定义中间件（认证、跨域等）
├── models/          # 数据库模型
├── repository/      # 数据访问层
├── service/         # 业务逻辑层
├── utils/           # 工具函数（数据库、JWT等）
├── .env             # 环境变量
├── go.mod           # Go 模块依赖
├── main.go          # 应用入口文件
└── README.md        # 本文档
```

## 先决条件

- Go 1.25 或更高版本
- MySQL 数据库
- Git

## 安装指南

1. **克隆仓库:**
   ```bash
   git clone <your-repo-url>
   cd my-service
   ```

2. **安装依赖:**
   ```bash
   go mod tidy
   ```

3. **设置 MySQL 数据库:**
   - 为不同环境创建 MySQL 数据库:
     - `gin_me_dev` (开发环境)
     - `gin_me_test` (测试环境)
     - `gin_me_production` (生产环境)
   - 确保 MySQL 服务正在运行

4. **配置环境变量:**
   
   **开发环境:**
   ```bash
   cp .env.example .env.development
   # 编辑 .env.development 文件，填写开发环境数据库凭据
   ```
   
   **测试环境:**
   ```bash
   cp .env.example .env.testing
   # 编辑 .env.testing 文件，填写测试环境数据库凭据
   ```
   
   **生产环境:**
   ```bash
   cp .env.example .env.production
   # 编辑 .env.production 文件，填写生产环境数据库凭据
   ```

5. **运行应用:**
   
   **开发模式 (默认):**
   ```bash
   export APP_ENV=development
   go run main.go
   ```
   
   **测试模式:**
   ```bash
   export APP_ENV=testing
   go run main.go
   ```
   
   **生产模式:**
   ```bash
   export APP_ENV=production
   go run main.go
   ```

服务将启动在 `http://localhost:8080`

## API 接口

### 健康检查
- `GET /health` - 检查服务是否运行

### 前端 API (公开及用户路由)

#### 公开路由
- `POST /api/register` - 注册新用户
- `POST /api/login` - 用户登录

#### 受保护路由 (需要 JWT 令牌)
- `GET /api/profile` - 获取当前用户资料
- `PUT /api/profile` - 更新当前用户资料
- `POST /api/change-password` - 修改当前用户密码

### 后端 API (管理员路由 - 需要 JWT + 管理员角色)

#### 用户管理
- `GET /admin/users` - 获取所有用户（支持分页和筛选）
  - 查询参数:
    - `page` (int): 页码 (默认: 1)
    - `limit` (int): 每页数量 (默认: 10, 最大: 100)
    - `search` (string): 按用户名或邮箱搜索
    - `role` (string): 按角色筛选
    - `active` (bool): 按激活状态筛选
- `GET /admin/users/:id` - 根据ID获取用户
- `POST /admin/users` - 创建新用户
- `PUT /admin/users/:id` - 更新用户
- `DELETE /admin/users/:id` - 删除用户

#### 仪表盘
- `GET /admin/dashboard/stats` - 获取仪表盘统计信息

## API 使用示例

### 1. 注册新用户
```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### 2. 用户登录
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### 3. 获取用户资料 (需要 JWT 令牌)
```bash
curl -X GET http://localhost:8080/api/profile \
  -H "Authorization: Bearer 你的JWT令牌"
```

### 4. 管理员: 获取所有用户 (带分页和筛选，需要管理员 JWT 令牌)
```bash
# 基本分页
curl -X GET "http://localhost:8080/admin/users?page=1&limit=10" \
  -H "Authorization: Bearer 你的管理员JWT令牌"

# 按用户名或邮箱搜索
curl -X GET "http://localhost:8080/admin/users?page=1&limit=10&search=john" \
  -H "Authorization: Bearer 你的管理员JWT令牌"

# 按角色筛选
curl -X GET "http://localhost:8080/admin/users?page=1&limit=10&role=admin" \
  -H "Authorization: Bearer 你的管理员JWT令牌"

# 按激活状态筛选
curl -X GET "http://localhost:8080/admin/users?page=1&limit=10&active=true" \
  -H "Authorization: Bearer 你的管理员JWT令牌"

# 组合筛选条件
curl -X GET "http://localhost:8080/admin/users?page=1&limit=5&search=john&role=user&active=true" \
  -H "Authorization: Bearer 你的管理员JWT令牌"
```

## 请求/响应示例

### 注册请求
```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "password123"
}
```

### 注册响应
```json
{
  "code": 201,
  "success": true,
  "message": "User registered successfully",
  "data": {
    "id": 1,
    "username": "john_doe",
    "email": "john@example.com",
    "role": "user",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

### Login Response
```json
{
  "code": 201,
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "john_doe",
      "email": "john@example.com",
      "role": "user",
      "is_active": true,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  }
}
```

### Paginated Users Response
```json
{
  "code": 201,
  "success": true,
  "message": "Users retrieved successfully",
  "data": {
    "data": [
      {
        "id": 1,
        "username": "john_doe",
        "email": "john@example.com",
        "role": "user",
        "is_active": true,
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 25,
      "total_pages": 3,
      "has_next": true,
      "has_previous": false,
      "next_page": 2
    }
  }
}
```

## Authentication

The API uses JWT (JSON Web Tokens) for authentication. After successful login, include the token in the Authorization header:

```
Authorization: Bearer YOUR_JWT_TOKEN
```

## User Roles

- **user**: Regular user with access to frontend API routes
- **admin**: Administrator with access to both frontend and backend API routes

## Error Responses

All error responses follow this format:
```json
{
  "code": 1001,
  "success": false,
  "message": "Error description",
  "error": "error_code"
}
```

### Common Response Codes

#### Success Codes
- `201` - General success (default for all successful operations)

#### Error Codes
- `1001` - Input validation failed
- `1002` - Authentication failed
- `1003` - Authorization failed
- `1004` - Resource not found
- `1005` - Resource already exists
- `1006` - Internal server error
- `1007` - Database operation failed

### Error Response Examples

#### Validation Error
```json
{
  "code": 1001,
  "success": false,
  "message": "Invalid request data",
  "error": "Username is required"
}
```

#### Authentication Error
```json
{
  "code": 1002,
  "success": false,
  "message": "Authentication failed",
  "error": "Invalid email or password"
}
```

#### Authorization Error
```json
{
  "code": 1003,
  "success": false,
  "message": "Admin access required",
  "error": "insufficient_permissions"
}
```

## Environment Configuration

The application supports multiple environments with separate configuration files:

- **Development**: `.env.development` - For local development
- **Testing**: `.env.testing` - For running tests
- **Production**: `.env.production` - For production deployment

### Environment Variables

| Variable | Description | Default | Development | Testing | Production |
|----------|-------------|---------|-------------|---------|------------|
| `APP_ENV` | Application environment | `development` | `development` | `testing` | `production` |
| `DB_HOST` | Database host | `localhost` | `localhost` | `localhost` | `your-prod-host` |
| `DB_PORT` | Database port | `3306` | `3306` | `3306` | `3306` |
| `DB_USER` | Database username | `root` | `root` | `test_user` | `prod_user` |
| `DB_PASSWORD` | Database password | `password` | `password` | `test_password` | `secure_password` |
| `DB_NAME` | Database name | `gin_me_db` | `gin_me_dev` | `gin_me_test` | `gin_me_production` |
| `JWT_SECRET` | JWT signing secret | `your-secret-key` | `dev-secret` | `test-secret` | `secure-prod-secret` |
| `JWT_EXPIRES_IN` | JWT expiration time | `24h` | `24h` | `1h` | `24h` |
| `PORT` | Server port | `8080` | `8080` | `8081` | `8080` |
| `GIN_MODE` | Gin mode | `debug` | `debug` | `test` | `release` |
| `ALLOWED_ORIGINS` | CORS allowed origins | `http://localhost:3000` | `localhost:*` | `localhost:*` | `yourdomain.com` |
| `LOG_LEVEL` | Logging level | `debug` | `debug` | `debug` | `info` |
| `LOG_FORMAT` | Log format | `text` | `text` | `text` | `json` |
| `RATE_LIMIT_ENABLED` | Enable rate limiting | `false` | `false` | `false` | `true` |
| `RATE_LIMIT_REQUESTS_PER_MINUTE` | Rate limit | `100` | `1000` | `1000` | `100` |
| `SSL_ENABLED` | Enable SSL | `false` | `false` | `false` | `true` |
| `SSL_CERT_PATH` | SSL certificate path | `` | `` | `` | `/path/to/cert.pem` |
| `SSL_KEY_PATH` | SSL key path | `` | `` | `` | `/path/to/key.pem` |

### Environment-Specific Features

#### Development Environment
- Debug logging enabled
- Hot reload support
- SQL query debugging
- No rate limiting
- CORS allows all localhost origins

#### Testing Environment
- Shorter JWT expiration (1h)
- Test database with cleanup
- Seed data loading
- Different port (8081) to avoid conflicts
- No rate limiting for faster tests

#### Production Environment
- Release mode (optimized performance)
- JSON logging for better parsing
- Rate limiting enabled
- SSL support
- Restricted CORS origins
- Secure JWT secrets

## Development

### Running in Development Mode
```bash
go run main.go
```

### Building for Production
```bash
go build -o my-service main.go
./my-service
```

### Creating an Admin User

After starting the application, you can create an admin user by:

1. Register a regular user via `/api/register`
2. Manually update the user's role to "admin" in the database:
   ```sql
   UPDATE users SET role = 'admin' WHERE email = 'admin@example.com';
   ```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

This project is licensed under the MIT License.
