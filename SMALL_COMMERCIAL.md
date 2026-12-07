# 小规模商用版说明

本版本在内测稳定版基础上补充了小规模运营需要的基础能力：接口就绪检查、请求追踪、家族成员管理、关键操作审计、墓地档案幂等提交，以及可关闭但默认保留的 admin 测试登录。

## 已落地能力

- `/readyz`：检查数据库和上传目录状态。
- `X-Request-ID`：每个请求都有 request id，后端日志会记录，便于排查问题。
- admin 测试登录保留：`ADMIN_PASSWORD_LOGIN_ENABLED=true`。
- CORS 白名单配置：`CORS_ALLOWED_ORIGINS=*`，部署正式域名后建议改为固定域名。
- 家族成员管理：
  - `GET /api/v1/family/members?family_id=...`
  - `POST /api/v1/family/member/remove`
- 家族审计日志：
  - `GET /api/v1/family/audit-logs?family_id=...`
- 墓地档案幂等创建：
  - 前端提交 `clientRequestId`
  - 后端按“用户 + 家族 + clientRequestId”返回同一份档案，避免重复保存

## admin 测试登录

小规模商用试运行阶段可以继续保留：

```env
ADMIN_PASSWORD_LOGIN_ENABLED=true
ADMIN_USERNAME=admin
ADMIN_PASSWORD=请改成强密码
```

不建议继续使用默认密码 `admin123456`。正式对外收费前建议关闭：

```env
ADMIN_PASSWORD_LOGIN_ENABLED=false
```

## 推荐环境配置

```env
APP_ENV=prod
AUTO_MIGRATE=false
SERVER_HOST=0.0.0.0
SERVER_PORT=8000
PUBLIC_BASE_URL=https://你的后端域名

DB_DRIVER=postgres
DB_DSN=host=... port=5432 user=... password=... dbname=... sslmode=require TimeZone=Asia/Shanghai

JWT_SECRET=至少32位强随机字符串
STORAGE_TOKEN_SECRET=至少32位强随机字符串
CORS_ALLOWED_ORIGINS=https://你的管理端域名

WX_LOGIN_MOCK=false
WX_APPID=你的小程序appid
WX_SECRET=你的小程序secret
```

## 仍建议后续继续完善

- 将本地上传替换为腾讯云 COS / 阿里 OSS。
- 增加内容审核，覆盖图片、录音和文本。
- 增加用户注销、数据导出、删除家族/档案能力。
- 增加后台管理端，用于查看审计日志、处理用户反馈和运营数据。
- 增加正式数据库迁移工具，不依赖生产环境自动迁移。
- 增加自动化接口测试和备份恢复演练。
