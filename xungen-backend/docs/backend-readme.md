# 祖先在哪里后端

这是根据项目 `readme.md` 实现的 Go 后端 MVP，面向当前 uni-app 小程序前端。

## 技术栈

- Go 1.22+
- Gin
- GORM
- JWT
- zap
- `.env` + viper
- PostgreSQL/MySQL/SQLite GORM 驱动，默认 SQLite 使用纯 Go 驱动，无需 CGO
- 本地预签名上传，接口形状兼容 OSS/COS/S3 直传流程

## 已实现接口

- `POST /api/v1/auth/login`
- `POST /api/v1/auth/password-login`
- `GET /api/v1/family/list`
- `POST /api/v1/family/create`
- `POST /api/v1/family/join`
- `GET /api/v1/family/{family_id}/ancestors`
- `GET /api/v1/family/ancestors?family_id=...`
- `POST /api/v1/grave/create`
- `POST /api/v1/grave`
- `GET /api/v1/offline/family/{family_id}`
- `GET /api/v1/family/offline-packet?family_id=...`
- `POST /api/v1/oss/sign`
- `POST /api/v1/user/profile`

同时兼容 `/api/api/v1/...`，用于前端默认 `VITE_SERVER_BASEURL=http://127.0.0.1:8000/api` 且请求路径又传 `/api/v1/...` 的情况。

## 启动

```bash
cd pdd-detection-backend
cp .env.example .env
go mod tidy
go run ./cmd/api
```

默认使用 SQLite，数据库文件在 `data/app.db`。需要 PostgreSQL 或 MySQL 时修改 `.env` 中的 `DB_DRIVER` 和 `DB_DSN`。

## 微信登录

本地开发默认：

```env
WX_LOGIN_MOCK=true
```

后端会用登录 code 生成稳定 mock openid。部署到微信小程序环境时设置：

```env
WX_LOGIN_MOCK=false
WX_APPID=你的appid
WX_SECRET=你的secret
```

## 管理员账号登录

本地联调默认账号：

```text
admin / admin123456
```

后端启动时会根据 `.env` 自动创建或更新管理员用户：

```env
ADMIN_USERNAME=admin
ADMIN_PASSWORD=admin123456
ADMIN_NICKNAME=管理员
```

接口：

```http
POST /api/v1/auth/password-login
```

## 上传

小程序先调用：

```http
POST /api/v1/oss/sign
```

后端返回 `uploadUrl`、`fileUrl`、`resourceUrl`。当前实现会生成带 HMAC 令牌的本地上传地址，`uni.uploadFile` 上传成功后，文件可通过 `/uploads/...` 访问。

支持 scene：

- `avatar`
- `grave-image`
- `grave-voice`
- `grave-media`

## 数据迁移

SQL 文件位于：

- `migrations/001_init_postgres.sql`
- `migrations/001_init_mysql.sql`

本地开发也可保持 `AUTO_MIGRATE=true`，由 GORM 自动建表。

## 接口示例

见 `docs/http-examples.md`。
