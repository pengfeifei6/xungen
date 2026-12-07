# HTTP Examples

默认服务地址为 `http://127.0.0.1:8000`。

## 登录

```bash
curl -X POST http://127.0.0.1:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"code":"dev-code"}'
```

## 管理员账号密码登录

```bash
curl -X POST http://127.0.0.1:8000/api/v1/auth/password-login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123456"}'
```

## 创建家族圈

```bash
curl -X POST http://127.0.0.1:8000/api/v1/family/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <USER_TOKEN>" \
  -d '{"name":"湘潭沈氏家族"}'
```

## 加入家族圈

```bash
curl -X POST http://127.0.0.1:8000/api/v1/family/join \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <USER_TOKEN>" \
  -d '{"inviteCode":"A8F3D2"}'
```

兼容前端当前的 snake_case：

```bash
curl -X POST http://127.0.0.1:8000/api/v1/family/join \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <USER_TOKEN>" \
  -d '{"invite_code":"A8F3D2"}'
```

## 获取先辈列表

```bash
curl http://127.0.0.1:8000/api/v1/family/family_xxx/ancestors \
  -H "Authorization: Bearer <USER_TOKEN>"
```

兼容前端当前路径：

```bash
curl "http://127.0.0.1:8000/api/v1/family/ancestors?family_id=family_xxx" \
  -H "Authorization: Bearer <USER_TOKEN>"
```

## 保存墓地档案

```bash
curl -X POST http://127.0.0.1:8000/api/v1/grave/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <USER_TOKEN>" \
  -d '{
    "familyId": "family_xxx",
    "ancestorName": "沈某某",
    "birthYear": "1930",
    "deathYear": "1998",
    "lifeSummary": "生平摘要",
    "grave": {
      "latitude": 27.1234567,
      "longitude": 112.1234567,
      "altitude": 120.5,
      "accuracy": 5,
      "lockedAt": "2026-06-08T10:00:00.000Z"
    },
    "media": {
      "images": ["http://127.0.0.1:8000/uploads/grave-image/demo.jpg"],
      "voice": "http://127.0.0.1:8000/uploads/grave-voice/demo.mp3"
    }
  }'
```

前端当前也可调用 `POST /api/v1/grave`。

## 获取离线寻根包

```bash
curl http://127.0.0.1:8000/api/v1/offline/family/family_xxx \
  -H "Authorization: Bearer <USER_TOKEN>"
```

兼容前端当前路径：

```bash
curl "http://127.0.0.1:8000/api/v1/family/offline-packet?family_id=family_xxx" \
  -H "Authorization: Bearer <USER_TOKEN>"
```

## 获取上传签名

```bash
curl -X POST http://127.0.0.1:8000/api/v1/oss/sign \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <USER_TOKEN>" \
  -d '{"scene":"grave-image","filename":"grave.jpg"}'
```

## 更新昵称

```bash
curl -X POST http://127.0.0.1:8000/api/v1/user/profile \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <USER_TOKEN>" \
  -d '{"nickname":"张三"}'
```
