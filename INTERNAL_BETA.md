# 内测稳定版说明

本项目当前定位为内测稳定版：保留本地/局域网联调便利性，同时补齐基础健康检查、测试账号、接口检测和墓地录入草稿保护。

## 后端启动前检查

1. 复制配置：

```bash
cd pdd-detection-backend
copy .env.example .env
```

2. 内测推荐配置：

```env
APP_ENV=dev
AUTO_MIGRATE=true
SERVER_HOST=0.0.0.0
SERVER_PORT=8000
PUBLIC_BASE_URL=http://你的电脑局域网IP:8000

DB_DRIVER=sqlite
DB_DSN=data/app.db

WX_LOGIN_MOCK=true
ADMIN_PASSWORD_LOGIN_ENABLED=true
ADMIN_USERNAME=admin
ADMIN_PASSWORD=admin123456
```

3. 启动后访问：

```text
http://127.0.0.1:8000/healthz
http://127.0.0.1:8000/readyz
```

`/healthz` 只表示进程存活；`/readyz` 会检查数据库和上传目录是否可用。

## 小程序联调地址

微信开发者工具模拟器可以使用：

```text
http://127.0.0.1:8000
```

真机预览必须使用电脑局域网 IP，例如：

```text
http://192.168.1.53:8000
```

登录页和“我的”页都提供“检测接口”按钮，会调用 `/readyz` 检查后端状态。

## 内测保留的 admin 登录

当前保留账号密码登录用于测试：

```text
admin / admin123456
```

后续准备正式上线时，至少要完成以下操作：

- 修改 `ADMIN_PASSWORD`
- 将 `ADMIN_PASSWORD_LOGIN_ENABLED=false`
- 将 `WX_LOGIN_MOCK=false`
- 配置真实 `WX_APPID` 和 `WX_SECRET`
- 替换强随机 `JWT_SECRET` 和 `STORAGE_TOKEN_SECRET`

## 已增强的稳定性

- 后端新增请求 ID，日志会记录 `request_id`，便于定位内测问题。
- 后端新增 `/readyz`，检查数据库和上传目录。
- admin 密码登录新增显式开关，默认内测开启。
- 前端登录页/我的页新增接口检测。
- 墓地录入页自动保存文字和坐标草稿，保存成功后自动清理。
- 真机预览误用 `127.0.0.1` 时会提示改成电脑局域网 IP。

## 内测阶段建议

- 每次测试前先点“检测接口”。
- 真机和电脑必须在同一局域网。
- 墓地录入测试优先按“文字 + 坐标”保存，再测试照片和录音上传。
- 后端日志中出现错误时，优先查同一次请求的 `request_id`。
