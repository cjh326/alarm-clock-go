import { createApp } from 'vue'
import AlertView from './AlertView.vue'
import './style.css'

// 弹框子进程只注入了 AlertController 绑定，主进程只注入 App 绑定，据此区分窗口
// wails 在页面脚本执行前就注入 window.go，首轮判断即可命中；保留短暂重试兜底
function detectAlertMode() {
  return new Promise((resolve) => {
    const t0 = Date.now()
    const check = () => {
      const g = window.go && window.go.main
      if (g && g.AlertController && !g.App) return resolve(true)
      if (g && g.App) return resolve(false)
      if (Date.now() - t0 > 800) return resolve(false)
      setTimeout(check, 20)
    }
    check()
  })
}

detectAlertMode().then((isAlert) => {
  if (isAlert) {
    createApp(AlertView).mount('#app') // 弹框：零依赖直挂，最快渲染
  } else {
    import('./main-window.js').then((m) => m.bootMain()) // 主窗口：Element Plus 在异步 chunk 里
  }
})
