# 祖先在哪里微信小程序

这是一个面向寻根祭祖场景的微信小程序项目，包含 uni-app 用户端和 Go 后端服务。项目支持微信登录、家族圈共建、先辈档案录入、墓地 GPS 坐标锁定、墓碑照片/语音上传、离线寻根包同步和寻墓雷达等功能。

## 项目结构

```text
.
├── ppd-detection-uniapp/      # 微信小程序用户端，uni-app + Vue3 + Pinia
└── pdd-detection-backend/     # 后端服务，Go + Gin + GORM
```

## 核心功能

- 微信小程序登录，后端签发 JWT 登录态
- 管理员账号密码登录，方便本地联调和接口测试
- 创建家族圈、邀请码加入家族圈
- 查询当前用户加入的家族圈列表
- 录入先辈姓名、生卒年、生平摘要
- 锁定墓地 GPS 坐标，保存纬度、经度、海拔、精度和锁定时间
- 获取上传签名，直传墓碑照片、语音路引和头像
- 查询家族先辈列表
- 下载离线寻根包，用于弱网或离线场景
- “我的”页面展示用户资料、当前家族、离线包状态，并支持修改昵称、头像和退出登录
- 前端寻墓雷达页面基于离线/在线数据展示目标墓地信息

## 技术栈

前端：

- uni-app
- Vue 3
- Pinia
- TypeScript
- 微信小程序构建目标 `mp-weixin`

后端：

- Go 1.22+
- Gin
- GORM
- JWT
- zap
- viper + `.env`
- 默认 SQLite，本地使用纯 Go SQLite 驱动，无需 CGO
- 可切换 PostgreSQL 或 MySQL

## 后端启动

```powershell
cd .\pdd-detection-backend
copy .env.example .env
go mod tidy
go run .\cmd\api
```

默认监听：

```text
http://127.0.0.1:8000
```

默认使用 SQLite：

```text
pdd-detection-backend/data/app.db
```

如果 PowerShell 提示找不到 `go`，说明 Go 没有加入 PATH。可临时使用绝对路径：

```powershell
& 'D:\Softwares\go\bin\go.exe' run .\cmd\api
```

## 前端启动与构建

```powershell
cd .\ppd-detection-uniapp
npm install
npm run dev:mp-weixin
```

构建微信小程序产物：

```powershell
npm run build:mp-weixin
```

构建完成后，用微信开发者工具导入：

```text
ppd-detection-uniapp/dist/build/mp-weixin
```

## 前后端联调

前端默认接口基础地址：

```text
VITE_SERVER_BASEURL=http://127.0.0.1:8000
```

前端请求方法里传入的路径包含 `/api/v1/...`，因此最终请求会变成：

```text
http://127.0.0.1:8000/api/v1/...
```

后端仍然兼容以下两类路径，避免旧配置产生 404：

```text
/api/v1/...
/api/api/v1/...
```

所以当前前端无需改接口地址即可联调。

如果使用微信开发者工具“预览”到真机，手机上的 `127.0.0.1` 指的是手机自己，不是电脑，因此无法访问电脑上的本地后端。此时请在登录页的“接口地址”里改成电脑局域网 IP，例如：

```text
http://192.168.1.23:8000
```

电脑防火墙需要允许 8000 端口入站访问。

## 已实现后端接口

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

接口示例见：

```text
pdd-detection-backend/docs/http-examples.md
```

## 本地联调结果

已在本地完成以下验证：

- 后端 `go test ./...` 通过
- 前端 `npm run type-check` 通过
- 前端 `npm run build:mp-weixin` 通过
- 后端健康检查 `/healthz` 通过
- 使用前端实际路径 `/api/api/v1/...` 完成登录、创建家族圈、查询家族列表
- 完成墓地档案创建、先辈列表查询、离线包获取
- 完成上传签名获取和本地 multipart 上传

## 微信登录配置

本地开发默认启用 mock 登录：

```env
WX_LOGIN_MOCK=true
```

部署到真实微信小程序环境时，需要在 `pdd-detection-backend/.env` 中配置：

```env
WX_LOGIN_MOCK=false
WX_APPID=你的微信小程序 AppID
WX_SECRET=你的微信小程序 Secret
```

## 管理员测试登录

为了便于本地调试，后端启动时会自动创建或更新一个管理员账号：

```text
用户名：admin
密码：admin123456
```

可在 `pdd-detection-backend/.env` 中修改：

```env
ADMIN_USERNAME=admin
ADMIN_PASSWORD=admin123456
ADMIN_NICKNAME=管理员
```

前端登录页已增加“账号登录”入口，适合不方便反复调用微信登录时使用。

## 数据库

本地默认使用 SQLite，适合快速联调。如果要切换 PostgreSQL 或 MySQL，可修改：

```env
DB_DRIVER=postgres
DB_DSN=host=127.0.0.1 port=5432 user=postgres password=postgres dbname=ppd_detection sslmode=disable TimeZone=Asia/Shanghai
```

或：

```env
DB_DRIVER=mysql
DB_DSN=root:root@tcp(127.0.0.1:3306)/ppd_detection?charset=utf8mb4&parseTime=True&loc=Local
```

建表 SQL 位于：

```text
pdd-detection-backend/migrations/
```

## 上传说明

前端先调用：

```text
POST /api/v1/oss/sign
```

后端返回 `uploadUrl`、`fileUrl`、`resourceUrl`，前端再通过 `uni.uploadFile` 上传文件。当前 MVP 使用本地上传目录：

```text
pdd-detection-backend/storage/uploads
```

支持上传场景：

- `avatar`
- `grave-image`
- `grave-voice`
- `grave-media`
