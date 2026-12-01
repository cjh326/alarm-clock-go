// 主窗口专用启动 chunk：Element Plus 全家桶只在主进程窗口加载
// 弹框进程走 main.js 的轻量路径，完全不碰这个文件
import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import App from './App.vue'

export function bootMain() {
  createApp(App).use(ElementPlus, { locale: zhCn }).mount('#app')
}
