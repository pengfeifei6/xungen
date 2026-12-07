# 祖先在哪里

“祖先在哪里”是一款面向微信小程序的寻根祭祖应用。项目目标是在深山、老林、墓区等弱网或完全断网环境中，帮助用户依靠本地离线数据、GPS 坐标、电子罗盘和 AR 墓碑照片叠加，精准寻找祖先墓地。

本项目已从原有业务改造为 Local-First 架构：有网时同步家族与离线寻根包，无网时依靠本地缓存、持久化媒体文件和前端地理算法继续运行。

## 技术栈

- uni-app
- Vue 3 Composition API
- Vite
- TypeScript
- Pinia
- SCSS
- 微信小程序原生能力：`camera`、`getLocation`、`onCompassChange`、`getRecorderManager`

## 核心功能

- 微信一键授权登录
- 家族圈创建、邀请码加入、微信分享邀请
- 数字祠堂：先辈档案列表、墓地信息、打卡记录
- 离线寻根包同步：下载 JSON 数据、图片、语音，并持久化到本地
- 高精度墓地录入：连续 GPS 采样、剔除漂移点、锁定经纬度
- 墓碑与环境照片上传：通过 OSS/COS 预签名 URL 直传
- 语音路引录制与上传
- 寻墓雷达：全屏相机、40% 历史墓碑照片叠加、罗盘箭头、距离提示、语音播放

## 微信开发者工具编译方式

开发调试时先在项目根目录执行：

```bash
npm install
npm run dev:mp-weixin
```

然后用微信开发者工具打开项目根目录。根目录的 `project.config.json` 已配置：

```json
{
  "miniprogramRoot": "dist/dev/mp-weixin/"
}
```

也可以直接导入开发产物目录：

```text
dist/dev/mp-weixin
```

如果要生成发布构建：

```bash
npm run build:mp-weixin
```

然后导入：

```text
dist/build/mp-weixin
```

## 环境配置

主要配置文件：

```text
env/.env
manifest.config.ts
src/manifest.json
project.config.json
```

关键变量：

```text
VITE_APP_TITLE=祖先在哪里
VITE_WX_APPID=微信小程序 appid
VITE_SERVER_BASEURL=后端接口基础地址
VITE_UPLOAD_BASEURL=上传相关基础地址
```

微信端定位能力已经在 manifest 中声明：

```json
{
  "permission": {
    "scope.userLocation": {
      "desc": "用于锁定墓地坐标和离线寻墓雷达距离计算"
    }
  },
  "requiredPrivateInfos": ["getLocation"]
}
```

## 项目结构

```text
ppd-detection-uniapp/
├─ env/                              # 环境变量
├─ dist/                             # uni-app 构建产物
├─ src/
│  ├─ components/
│  │  ├─ ancestor-compass/            # 雷达罗盘组件
│  │  └─ ar-compare-layer/            # AR 历史墓碑照片叠加层
│  ├─ pages/
│  │  ├─ auth/login.vue               # 微信授权登录
│  │  ├─ index/index.vue              # 数字祠堂首页
│  │  ├─ family/manager.vue           # 家族圈创建、加入、分享
│  │  └─ grave/
│  │     ├─ add.vue                   # 墓地高精度录入
│  │     └─ radar.vue                 # 寻墓雷达与 AR 对齐
│  ├─ store/
│  │  ├─ user.ts                      # 登录态与用户信息
│  │  ├─ family.ts                    # 家族、先辈、离线包状态机
│  │  └─ index.ts                     # Pinia 统一出口
│  ├─ types/
│  │  └─ ancestor.ts                  # 新业务核心类型定义
│  ├─ utils/
│  │  ├─ request.ts                   # 请求封装、401 拦截、预签名上传
│  │  ├─ storage.ts                   # 本地缓存键与缓存管理
│  │  └─ geo.ts                       # Haversine、Azimuth、GPS 稳定采样
│  ├─ App.vue                         # 全局网络状态监听
│  ├─ main.ts                         # Vue 应用入口
│  ├─ pages.json                      # 生成后的页面配置
│  └─ manifest.json                   # 生成后的小程序配置
├─ pages.config.ts                    # 页面、tabBar、窗口配置源文件
├─ manifest.config.ts                 # manifest 配置源文件
├─ vite.config.ts                     # Vite 与 uni-pages 配置
├─ project.config.json                # 微信开发者工具根目录配置
└─ package.json
```

当前有效页面只包括：

```text
pages/index/index
pages/auth/login
pages/family/manager
pages/grave/add
pages/grave/radar
```

旧项目的页面、服务层、状态模块、样式库和冗余组件已从 `src/` 中移除，当前小程序 `app.json` 不再引用旧页面。

## 本地缓存约定

| Key | 类型 | 说明 |
| --- | --- | --- |
| `USER_TOKEN` | string | 用户登录 token |
| `USER_INFO` | object | 用户基础信息 |
| `NETWORK_TYPE` | string | 当前网络类型 |
| `CURRENT_FAMILY_ID` | string | 当前家族圈 id |
| `CURRENT_ANCESTOR_ID` | string | 当前雷达目标先辈 id |
| `OFFLINE_FAMILY_DATA_<family_id>` | object | 完整离线寻根包 |

离线包写入逻辑在：

```text
src/store/family.ts
```

## 接口通用契约

所有普通接口建议统一返回：

```ts
type ApiResponse<T> = {
  code: number
  msg: string
  data: T
}
```

约定：

- `code === 0` 或 `code === 200`：成功
- `code === 401`：登录失效，前端清空缓存并跳转 `/pages/auth/login`
- 请求头自动携带：`Authorization: Bearer <USER_TOKEN>`
- 默认超时：`10000ms`

请求封装文件：

```text
src/utils/request.ts
```

## 后端接口清单

### 1. 微信登录

```http
POST /api/v1/auth/login
```

请求体：

```json
{
  "code": "wx_login_code"
}
```

响应：

```json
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
```

### 2. 获取家族圈列表

```http
GET /api/v1/family/list
```

响应：

```json
{
  "code": 0,
  "msg": "ok",
  "data": [
    {
      "id": "family_001",
      "name": "湘潭沈氏家族",
      "inviteCode": "A8F3D2",
      "role": "admin",
      "memberCount": 8,
      "updatedAt": "2026-06-08T10:00:00.000Z"
    }
  ]
}
```

### 3. 创建家族圈

```http
POST /api/v1/family/create
```

请求体：

```json
{
  "name": "湘潭沈氏家族"
}
```

响应数据同单个 `Family`。

### 4. 输入邀请码加入家族

```http
POST /api/v1/family/join
```

请求体：

```json
{
  "invite_code": "A8F3D2"
}
```

响应数据同单个 `Family`。

### 5. 获取先辈档案列表

```http
GET /api/v1/family/ancestors?family_id=family_001
```

响应：

```json
{
  "code": 0,
  "msg": "ok",
  "data": [
    {
      "id": "ancestor_001",
      "familyId": "family_001",
      "name": "沈公讳某某",
      "lifeSummary": "清末迁居湘潭，勤俭持家。",
      "birthYear": "1862",
      "deathYear": "1931",
      "grave": {
        "latitude": 27.8291234,
        "longitude": 112.9456789,
        "altitude": 82.3,
        "accuracy": 6.5,
        "lockedAt": "2026-06-08T10:00:00.000Z"
      },
      "media": {
        "images": ["https://cdn.example.com/grave/front.jpg"],
        "voice": "https://cdn.example.com/grave/guide.mp3"
      },
      "checkins": []
    }
  ]
}
```

### 6. 下载离线寻根包

```http
GET /api/v1/family/offline-packet?family_id=family_001
```

响应：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "family": {
      "id": "family_001",
      "name": "湘潭沈氏家族",
      "inviteCode": "A8F3D2",
      "role": "admin",
      "updatedAt": "2026-06-08T10:00:00.000Z"
    },
    "ancestors": [],
    "media": {
      "images": [],
      "voice": ""
    },
    "version": "20260608-001",
    "updatedAt": "2026-06-08T10:00:00.000Z"
  }
}
```

前端拿到离线包后会：

1. 遍历 `media.images`
2. 遍历 `media.voice`
3. 遍历每个先辈的 `ancestor.media.images` 和 `ancestor.media.voice`
4. 调用 `uni.downloadFile`
5. 调用 `uni.saveFile`
6. 将远程 HTTP URL 替换成本地 `wxfile://...` 或本地持久化路径
7. 写入 `OFFLINE_FAMILY_DATA_<family_id>`

### 7. 获取 OSS/COS 预签名上传地址

```http
POST /api/v1/oss/sign
```

请求体：

```json
{
  "scene": "grave-image",
  "filename": "front.jpg"
}
```

响应：

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "uploadUrl": "https://bucket.example.com/presigned-url",
    "fileUrl": "https://cdn.example.com/grave/front.jpg",
    "headers": {},
    "formData": {}
  }
}
```

上传场景建议：

| scene | 说明 |
| --- | --- |
| `avatar` | 用户头像 |
| `grave-image` | 墓碑和环境照片 |
| `grave-voice` | 语音路引 |
| `grave-media` | 通用墓地媒体 |

### 8. 保存墓地档案

```http
POST /api/v1/grave
```

请求体：

```json
{
  "familyId": "family_001",
  "ancestorName": "沈公讳某某",
  "birthYear": "1862",
  "deathYear": "1931",
  "lifeSummary": "清末迁居湘潭，勤俭持家。",
  "grave": {
    "latitude": 27.8291234,
    "longitude": 112.9456789,
    "altitude": 82.3,
    "accuracy": 6.5,
    "lockedAt": "2026-06-08T10:00:00.000Z"
  },
  "media": {
    "images": ["https://cdn.example.com/grave/front.jpg"],
    "voice": "https://cdn.example.com/grave/guide.mp3"
  }
}
```

响应数据建议返回完整 `Ancestor`。

## 核心前端算法

算法文件：

```text
src/utils/geo.ts
```

已实现：

- `calculateDistance`：Haversine 半正矢距离计算，返回整数米
- `calculateAzimuth`：目标方位角计算，范围 0-360 度
- `calculateRelativeRotation`：目标方位角减当前罗盘朝向，得到屏幕箭头旋转角
- `collectStableLocation`：连续采样 5 次 GPS，剔除异常漂移点后求平均坐标

雷达页面使用：

```text
src/pages/grave/radar.vue
```

墓地录入页面使用：

```text
src/pages/grave/add.vue
```

## 离线包状态

`src/store/family.ts` 中维护以下状态：

| 状态 | 说明 |
| --- | --- |
| `none` | 未同步 |
| `syncing` | 正在下载和本地化 |
| `localized` | 已完成本地化 |
| `stale` | 云端有更新或本地需重新同步 |
| `failed` | 同步失败 |

首页会展示同步状态，并触发“一键备战进山”离线包下载。

## 路由与 tabBar

当前 tabBar：

| tab | 页面 | 说明 |
| --- | --- | --- |
| 祠堂 | `pages/index/index` | 数字祠堂首页 |
| 家族 | `pages/family/manager` | 家族圈管理 |
| 录入 | `pages/grave/add` | 墓地录入 |
| 雷达 | `pages/grave/radar` | 寻墓雷达 |

登录页不在 tabBar 中：

```text
pages/auth/login
```

## 常见编译问题

### 1. 微信开发者工具仍然报旧页面文件不存在

这类错误通常来自旧构建产物或微信开发者工具缓存。当前项目有效页面只保留“祠堂、登录、家族、录入、雷达”五个页面。处理方式：

1. 关闭微信开发者工具。
2. 删除 `dist/dev/mp-weixin`。
3. 重新执行：

```bash
npm run dev:mp-weixin
```

4. 重新用微信开发者工具打开项目根目录，或导入：

```text
dist/dev/mp-weixin
```

如果仍然报旧页面路径，在微信开发者工具中执行“清缓存 / 清除全部缓存”后重新编译。

### 2. 微信开发者工具打开根目录后提示没有 app.json

请先执行 `npm run dev:mp-weixin`，再打开根目录。根目录 `project.config.json` 的 `miniprogramRoot` 指向 `dist/dev/mp-weixin/`。

### 3. 定位接口失败

请确认 `src/manifest.json` 和 `manifest.config.ts` 中包含：

```json
{
  "requiredPrivateInfos": ["getLocation"]
}
```

### 4. 调试时接口不通或出现 request timeout

检查：

- `env/.env` 中 `VITE_SERVER_BASEURL`
- 微信小程序后台 request 合法域名
- `Authorization: Bearer <token>` 是否存在
- 后端返回结构是否符合 `{ code, msg, data }`
- 本地后端是否已经启动；没有后端时，首页会静默降级，但登录、创建家族、上传等主动操作仍需要后端。

### 5. tabBar 页面不能携带 query

微信小程序 `switchTab` 不支持 query。项目通过 Pinia 和本地缓存保存当前家族、当前先辈目标：

```text
CURRENT_FAMILY_ID
CURRENT_ANCESTOR_ID
```

因此从首页进入雷达时，会先写入当前先辈 id，再切换到雷达 tab。

## 维护建议

- 新接口统一写入 `src/utils/request.ts` 或对应 store action，不建议在页面中直接散落请求细节。
- 需要跨页共享的数据放入 Pinia。
- 新增小程序页面后优先改 `pages.config.ts`，不要直接手改生成后的 `src/pages.json`。
- 涉及定位、摄像头、录音的功能，需要同时关注微信隐私协议与权限声明。
