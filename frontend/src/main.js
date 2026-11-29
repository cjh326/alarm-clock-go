import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import App from './App.vue'
import AlertView from './AlertView.vue'
import './style.css'

// 弹框子进程只注入了 AlertController 绑定，主进程只注入 App 绑定，据此区分窗口
function detectAlertMode() {
  return new Promise((resolve) => {
    const t0 = Date.now()
    const check = () => {
      const g = window.go && window.go.main
      if (g && g.AlertController && !g.App) return resolve(true)
      if (g && g.App) return resolve(false)
      if (Date.now() - t0 > 1500) return resolve(false)
      setTimeout(check, 50)
    }
    check()
  })
}

detectAlertMode().then((isAlert) => {
  createApp(isAlert ? AlertView : App).use(ElementPlus, { locale: zhCn }).mount('#app')
})
