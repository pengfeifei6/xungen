import { defineUniPages } from '@uni-helper/vite-plugin-uni-pages'

export default defineUniPages({
  globalStyle: {
    navigationStyle: 'default',
    navigationBarTitleText: '祖先在哪里',
    navigationBarBackgroundColor: '#f8f3ea',
    navigationBarTextStyle: 'black',
    backgroundColor: '#f8f3ea',
  },
  easycom: {
    autoscan: true,
    custom: {
      '^ancestor-compass$': '@/components/ancestor-compass/ancestor-compass.vue',
      '^ar-compare-layer$': '@/components/ar-compare-layer/ar-compare-layer.vue',
    },
  },
  tabBar: {
    color: '#8d8175',
    selectedColor: '#7a5635',
    backgroundColor: '#fffaf2',
    borderStyle: 'black',
    height: '52px',
    fontSize: '11px',
    iconWidth: '24px',
    spacing: '3px',
    list: [
      {
        iconPath: 'static/tabbar/ancestral.png',
        selectedIconPath: 'static/tabbar/ancestralHL.png',
        pagePath: 'pages/index/index',
        text: '祠堂',
      },
      {
        iconPath: 'static/tabbar/family.png',
        selectedIconPath: 'static/tabbar/familyHL.png',
        pagePath: 'pages/family/manager',
        text: '家族',
      },
      {
        iconPath: 'static/tabbar/graveAdd.png',
        selectedIconPath: 'static/tabbar/graveAddHL.png',
        pagePath: 'pages/grave/add',
        text: '录入',
      },
      {
        iconPath: 'static/tabbar/radar.png',
        selectedIconPath: 'static/tabbar/radarHL.png',
        pagePath: 'pages/grave/radar',
        text: '雷达',
      },
      {
        iconPath: 'static/tabbar/family.png',
        selectedIconPath: 'static/tabbar/familyHL.png',
        pagePath: 'pages/user/profile',
        text: '我的',
      },
    ],
  },
  pages: [
    {
      path: 'pages/index/index',
      type: 'home',
      style: {
        navigationBarTitleText: '数字祠堂',
      },
    },
    {
      path: 'pages/auth/login',
      type: 'page',
      style: {
        navigationStyle: 'custom',
        navigationBarTitleText: '微信登录',
      },
    },
    {
      path: 'pages/family/manager',
      type: 'page',
      needLogin: true,
      style: {
        navigationBarTitleText: '家族圈共建',
      },
    },
    {
      path: 'pages/grave/add',
      type: 'page',
      needLogin: true,
      style: {
        navigationBarTitleText: '高精度墓地录入',
      },
    },
    {
      path: 'pages/grave/radar',
      type: 'page',
      needLogin: true,
      style: {
        navigationStyle: 'custom',
        navigationBarTitleText: '寻墓雷达',
        disableScroll: true,
      },
    },
    {
      path: 'pages/user/profile',
      type: 'page',
      needLogin: true,
      style: {
        navigationBarTitleText: '我的',
      },
    },
  ],
  subPackages: [],
})
