import path from 'node:path'
import { defineManifestConfig } from '@uni-helper/vite-plugin-uni-manifest'
import { loadEnv } from 'vite'

const env = loadEnv(process.env.NODE_ENV || 'development', path.resolve(process.cwd(), 'env'))
const { VITE_APP_TITLE, VITE_UNI_APPID, VITE_WX_APPID } = env

export default defineManifestConfig({
  name: VITE_APP_TITLE || '寻根',
  appid: VITE_UNI_APPID || '__UNI__F9333D7',
  description: '寻根 · 家族数字祠堂与山林墓地离线寻路助手',
  versionName: '1.0.0',
  versionCode: '100',
  transformPx: false,
  locale: 'zh-Hans',
  'mp-weixin': {
    appid: VITE_WX_APPID || 'wx2fac3d97e10ca675',
    setting: {
      urlCheck: false,
    },
    permission: {
      'scope.userLocation': {
        desc: '用于记录先辈墓地位置与山林离线寻路',
      },
    },
    requiredPrivateInfos: ['getLocation', 'chooseLocation'],
    usingComponents: true,
  },
  uniStatistics: {
    enable: false,
  },
  vueVersion: '3',
})
