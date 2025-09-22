# Gin User Management API

A complete Gin web application with user management, featuring frontend and backend APIs with JWT authentication.

## Features

- **User Registration & Authentication** with JWT tokens
- **Frontend API** for user operations (public routes)
- **Backend API** for admin operations (protected routes)
- **Role-based Access Control** (User/Admin)
- **Password Hashing** with bcrypt
- **Database Integration** with GORM and MySQL
- **CORS Support** for cross-origin requests
- **Environment Configuration** with .env files
- **Clean Architecture** with repository, service, and handler layers

## Project Structure

```
gin_me/
├── config/          # Configuration management
├── dto/             # Data Transfer Objects
├── handlers/        # HTTP handlers (controllers)
├── middleware/      # Custom middleware (auth, cors)
├── models/          # Database models
├── repository/      # Data access layer
├── service/         # Business logic layer
├── utils/           # Utility functions (database, jwt)
├── .env             # Environment variables
├── go.mod           # Go module dependencies
├── main.go          # Application entry point
└── README.md        # This file
```

## Prerequisites

- Go 1.25 or higher
- MySQL database
- Git

## Installation

1. **Clone the repository:**
   ```bash
   git clone <your-repo-url>
   cd my-service
   ```

2. **Install dependencies:**
   ```bash
   go mod tidy
   ```

3. **Set up MySQL database:**
   - Create MySQL databases for different environments:
     - `gin_me_dev` (development)
     - `gin_me_test` (testing)
     - `gin_me_production` (production)
   - Make sure MySQL is running on your system

4. **Configure environment variables:**
   
   **For Development:**
   ```bash
   cp .env.example .env.development
   # Edit .env.development with your development database credentials
   ```
   
   **For Testing:**
   ```bash
   cp .env.example .env.testing
   # Edit .env.testing with your test database credentials
   ```
   
   **For Production:**
   ```bash
   cp .env.example .env.production
   # Edit .env.production with your production database credentials
   ```

5. **Run the application:**
   
   **Development mode (default):**
   ```bash
   export APP_ENV=development
   go run main.go
   ```
   
   **Testing mode:**
   ```bash
   export APP_ENV=testing
   go run main.go
   ```
   
   **Production mode:**
   ```bash
   export APP_ENV=production
   go run main.go
   ```

The server will start on `http://localhost:8080`

## API Endpoints

### Health Check
- `GET /health` - Check if server is running

### Frontend API (Public & User Routes)

#### Public Routes
- `POST /api/register` - Register a new user
- `POST /api/login` - User login

#### Protected Routes (Require JWT Token)
- `GET /api/profile` - Get current user profile
- `PUT /api/profile` - Update current user profile
- `POST /api/change-password` - Change current user password

### Backend API (Admin Routes - Require JWT + Admin Role)

#### User Management
- `GET /admin/users` - Get all users (with pagination and filters)
  - Query parameters:
    - `page` (int): Page number (default: 1)
    - `limit` (int): Items per page (default: 10, max: 100)
    - `search` (string): Search by username or email
    - `role` (string): Filter by user role
    - `active` (bool): Filter by active status
- `GET /admin/users/:id` - Get user by ID
- `POST /admin/users` - Create new user
- `PUT /admin/users/:id` - Update user
- `DELETE /admin/users/:id` - Delete user

#### Dashboard
- `GET /admin/dashboard/stats` - Get dashboard statistics

## API Usage Examples

### 1. Register a new user
```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### 3. Get user profile (requires JWT token)
```bash
curl -X GET http://localhost:8080/api/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 4. Admin: Get all users with pagination and filters (requires admin JWT token)
```bash
# Basic pagination
curl -X GET "http://localhost:8080/admin/users?page=1&limit=10" \
  -H "Authorization: Bearer YOUR_ADMIN_JWT_TOKEN"

# Search users by username or email
curl -X GET "http://localhost:8080/admin/users?page=1&limit=10&search=john" \
  -H "Authorization: Bearer YOUR_ADMIN_JWT_TOKEN"

# Filter by role
curl -X GET "http://localhost:8080/admin/users?page=1&limit=10&role=admin" \
  -H "Authorization: Bearer YOUR_ADMIN_JWT_TOKEN"

# Filter by active status
curl -X GET "http://localhost:8080/admin/users?page=1&limit=10&active=true" \
  -H "Authorization: Bearer YOUR_ADMIN_JWT_TOKEN"

# Combined filters
curl -X GET "http://localhost:8080/admin/users?page=1&limit=5&search=john&role=user&active=true" \
  -H "Authorization: Bearer YOUR_ADMIN_JWT_TOKEN"
```

## Request/Response Examples

### Registration Request
```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "password123"
}
```

### Registration Response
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
