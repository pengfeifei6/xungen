import { defineUniPages } from '@uni-helper/vite-plugin-uni-pages'

export default defineUniPages({
  globalStyle: {
    navigationStyle: 'default',
    navigationBarTitleText: '寻根',
    navigationBarBackgroundColor: '#F6F3EC',
    navigationBarTextStyle: 'black',
    backgroundColor: '#F6F3EC',
  },
  easycom: {
    autoscan: true,
    custom: {
      '^ancestor-compass$': '@/components/ancestor-compass/ancestor-compass.vue',
      '^ar-compare-layer$': '@/components/ar-compare-layer/ar-compare-layer.vue',
    },
  },
  tabBar: {
    color: '#8C847A',
    selectedColor: '#2D5244',
    backgroundColor: '#FFFDF9',
    borderStyle: 'black',
    height: '56px',
    fontSize: '12px',
    iconWidth: '24px',
    spacing: '3px',
    list: [
      {
        iconPath: 'static/tabbar/ancestral.png',
        selectedIconPath: 'static/tabbar/ancestralHL.png',
        pagePath: 'pages/index/index',
        text: '寻根',
      },
      {
        iconPath: 'static/tabbar/graveAdd.png',
        selectedIconPath: 'static/tabbar/graveAddHL.png',
        pagePath: 'pages/grave/add',
        text: '录入',
      },
      {
        iconPath: 'static/tabbar/family.png',
        selectedIconPath: 'static/tabbar/familyHL.png',
        pagePath: 'pages/family/manager',
        text: '家族',
      },
      {
        iconPath: 'static/tabbar/mine.png',
        selectedIconPath: 'static/tabbar/mineHL.png',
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
        navigationBarTitleText: '寻根',
      },
    },
    {
      path: 'pages/auth/login',
      type: 'page',
      style: {
        navigationStyle: 'custom',
        navigationBarTitleText: '登录 · 寻根',
      },
    },
    {
      path: 'pages/family/manager',
      type: 'page',
      needLogin: true,
      style: {
        navigationBarTitleText: '家族圈',
      },
    },
    {
      path: 'pages/grave/add',
      type: 'page',
      needLogin: true,
      style: {
        navigationBarTitleText: '录入先辈档案',
      },
    },
    {
      path: 'pages/grave/detail',
      type: 'page',
      needLogin: true,
      style: {
        navigationBarTitleText: '先辈档案',
      },
    },
    {
      path: 'pages/grave/radar',
      type: 'page',
      needLogin: true,
      style: {
        navigationStyle: 'custom',
        navigationBarTitleText: '寻路向导',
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
