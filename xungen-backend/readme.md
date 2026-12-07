你是一个资深 Go 后端工程师。请为一个微信小程序项目“祖先在哪里”设计并实现后端服务。

项目背景：
“祖先在哪里”是一个寻根祭祖微信小程序。前端使用 uni-app + Vue3 + Pinia，核心功能包括：微信登录、家族圈创建/加入、先辈档案管理、墓地 GPS 坐标录入、墓碑照片/语音上传、离线寻根包同步、寻墓雷达。

前端已固定的请求约定：
1. 所有普通接口统一返回：
   {
     "code": 0,
     "msg": "ok",
     "data": {}
   }

2. 成功状态：
   code === 0 或 code === 200

3. 登录失效：
   code === 401
   前端会清空缓存并跳转 /pages/auth/login

4. 请求头：
   Authorization: Bearer <USER_TOKEN>

5. 前端接口基础地址：
   VITE_SERVER_BASEURL=http://127.0.0.1:8000/api

6. 上传接口：
   前端不会直接把文件上传到业务接口，而是先请求 OSS/COS/S3 预签名信息，然后调用 uni.uploadFile 直传。

后端技术架构要求：
请使用 Go 作为后端语言，采用清晰的分层架构：

- Go 1.22+
- Gin 或 Chi 作为 HTTP 框架，推荐 Gin
- GORM 作为 ORM
- MySQL 8 或 PostgreSQL 作为主数据库，推荐 PostgreSQL；如果为了部署简单也可以支持 MySQL
- Redis 用于缓存、邀请码、短期验证码、Token 黑名单或限流
- JWT 做登录态
- 微信小程序登录使用 wx.login code 换 openid/session_key
- 对象存储使用 S3 兼容接口，可适配阿里云 OSS、腾讯云 COS、MinIO
- 配置使用 .env + viper 或 envconfig
- 日志使用 zap
- 接口文档可使用 Swagger/OpenAPI
- 后端项目采用 Clean Architecture / 分层架构

推荐目录结构：
cmd/
  api/
    main.go
internal/
  config/
  router/
  middleware/
  controller/
  service/
  repository/
  model/
  dto/
  response/
  auth/
  wx/
  storage/
  cache/
  job/
pkg/
  crypto/
  geo/
  validator/
migrations/
docs/
go.mod
README.md

核心模块：
1. auth 模块
- 微信小程序登录
- JWT 签发
- 用户信息维护

2. family 模块
- 创建家族圈
- 加入家族圈
- 家族圈成员管理
- 邀请码生成和校验

3. ancestor 模块
- 先辈档案
- 生卒年
- 生平摘要
- 墓地信息
- 媒体信息

4. grave 模块
- 墓地 GPS 坐标保存
- latitude
- longitude
- altitude
- accuracy
- lockedAt

5. media/storage 模块
- 返回预签名上传 URL
- 保存文件访问 URL
- 支持 image、voice、avatar 等 scene

6. offline 模块
- 生成离线寻根包
- 返回某个家族圈完整数据
- 包括家族信息、先辈列表、墓地坐标、照片 URL、语音 URL
- 前端会把该数据持久化到本地，供弱网/离线环境使用

数据库设计建议：
users:
- id
- openid
- unionid nullable
- nickname
- avatar
- phone nullable
- created_at
- updated_at

families:
- id
- name
- invite_code unique
- creator_id
- member_count
- created_at
- updated_at

family_members:
- id
- family_id
- user_id
- role admin/member
- joined_at

ancestors:
- id
- family_id
- name
- birth_year
- death_year
- life_summary
- created_by
- created_at
- updated_at

graves:
- id
- ancestor_id
- latitude
- longitude
- altitude nullable
- accuracy nullable
- locked_at
- created_at
- updated_at

ancestor_media:
- id
- ancestor_id
- type image/voice/avatar
- url
- sort_order
- created_at

offline_packets:
- id
- family_id
- version
- data_hash
- generated_at

必须实现的接口：

1. 微信登录
POST /api/v1/auth/login

请求：
{
  "code": "wx_login_code"
}

响应：
{
  "code": 0,
  "msg": "ok",
  "data": {
    "token": "jwt-token",
    "user": {
      "id": 1,
      "nickname": "张三",
      "avatar": "https://example.com/avatar.png",
      "openid": "openid"
    }
  }
}

2. 获取家族圈列表
GET /api/v1/family/list

响应 data:
[
  {
    "id": "family_001",
    "name": "沈氏家族",
    "inviteCode": "A8F3D2",
    "role": "admin",
    "memberCount": 8,
    "updatedAt": "2026-06-08T10:00:00.000Z"
  }
]

3. 创建家族圈
POST /api/v1/family/create

请求：
{
  "name": "沈氏家族"
}

响应 data:
{
  "id": "family_001",
  "name": "沈氏家族",
  "inviteCode": "A8F3D2",
  "role": "admin",
  "memberCount": 1
}

4. 加入家族圈
POST /api/v1/family/join

请求：
{
  "inviteCode": "A8F3D2"
}

响应 data:
{
  "id": "family_001",
  "name": "沈氏家族",
  "inviteCode": "A8F3D2",
  "role": "member",
  "memberCount": 8
}

5. 获取先辈列表
GET /api/v1/family/{family_id}/ancestors

响应 data:
[
  {
    "id": "ancestor_001",
    "familyId": "family_001",
    "name": "沈某某",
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
      "images": ["https://example.com/grave.jpg"],
      "voice": "https://example.com/voice.mp3"
    }
  }
]

6. 保存墓地档案
POST /api/v1/grave/create

请求：
{
  "familyId": "family_001",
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
    "images": ["https://example.com/grave.jpg"],
    "voice": "https://example.com/voice.mp3"
  }
}

响应 data:
返回完整 ancestor 对象。

7. 获取离线寻根包
GET /api/v1/offline/family/{family_id}

响应 data:
{
  "family": {},
  "ancestors": [],
  "generatedAt": "2026-06-08T10:00:00.000Z",
  "version": "1.0.0",
  "hash": "sha256-hash"
}

8. 获取预签名上传 URL
POST /api/v1/oss/sign

请求：
{
  "scene": "grave-image",
  "filename": "xxx.jpg"
}

响应 data:
{
  "uploadUrl": "https://oss.example.com/presigned-url",
  "fileUrl": "https://cdn.example.com/path/xxx.jpg",
  "resourceUrl": "https://cdn.example.com/path/xxx.jpg",
  "headers": {},
  "formData": {}
}

9. 更新用户昵称
POST /api/v1/user/profile

请求：
{
  "nickname": "张三"
}

响应 data:
{
  "id": 1,
  "nickname": "张三",
  "avatar": "https://example.com/avatar.png"
}

权限要求：
- 所有 family、ancestor、grave、offline、oss、user 接口都需要 JWT。
- 用户只能访问自己加入的家族圈。
- 只有家族圈成员才能查看先辈和离线包。
- 管理员可以扩展删除/编辑权限，当前先实现创建和读取。

安全要求：
- JWT 设置过期时间。
- 微信 code 换 openid 时校验 appid 和 secret。
- 邀请码必须唯一。
- 文件上传 scene 必须白名单校验。
- 上传文件扩展名和 MIME 类型要校验。
- API 返回不要暴露 session_key。
- 对所有写接口做参数校验。
- 对登录和邀请码接口做限流。

响应封装：
请实现统一响应方法：
Success(data)
Fail(code, msg)
Unauthorized()

错误示例：
{
  "code": 401,
  "msg": "登录已失效",
  "data": null
}

开发目标：
第一阶段先实现可运行 MVP：
- 用户微信登录
- JWT 鉴权
- 创建家族圈
- 加入家族圈
- 获取家族圈列表
- 创建墓地档案
- 获取先辈列表
- 获取离线寻根包
- 获取预签名上传 URL

代码要求：
- 写出完整 Go 项目代码
- 使用清晰的 controller/service/repository 分层
- 提供数据库迁移 SQL
- 提供 .env.example
- 提供 README.md
- 提供接口示例
- 提供启动命令
- 所有接口路径必须与前端保持一致
- JSON 字段命名必须与前端字段一致，例如 familyId、ancestorName、birthYear、deathYear、lifeSummary、lockedAt、inviteCode、memberCount

请优先保证接口能被当前 uni-app 前端直接调用，不要自行改接口路径和字段名。
