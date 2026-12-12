import { createApp } from 'vue'
import AlertView from './AlertView.vue'
import './style.css'

// 弹框背景预取：与窗口启动并行，第一毫秒就拉文件进内存，
// 等组件渲染 <img>/<video> 时图已就绪，消除"背景慢半拍"。
// 主窗口没有 /alertbg 路由，404 秒回，零开销
fetch('/alertbg').then((r) => {
  if (!r.ok) return
  const len = Number(r.headers.get('Content-Length') || 0)
  if (len > 32 * 1024 * 1024) return // 超大视频不整取，交给 video 流式加载
  return r.blob().then((b) => { window.__alertBgUrl = URL.createObjectURL(b) })
}).catch(() => {})

// 弹框子进程只注入了 AlertController 绑定，主进程只注入 App 绑定，据此区分窗口
// wails 在页面脚本执行前就注入 window.go，首轮判断即可命中；保留短暂重试兜底
function detectAlertMode() {
  return new Promise((resolve) => {
    const t0 = Date.now()
    const check = () => {
      const g = window.go && window.go.main
      if (g && g.AlertController && !g.App) return resolve(true)
      if (g && g.CdWidgetController && !g.App) return resolve('cdwidget')
      if (g && g.App) return resolve(false)
      if (Date.now() - t0 > 800) return resolve(false)
      setTimeout(check, 20)
    }
    check()
  })
}

detectAlertMode().then((mode) => {
  if (mode === true) {
    createApp(AlertView).mount('#app') // 弹框：零依赖直挂，最快渲染
  } else if (mode === 'cdwidget') {
    import('./CdWidget.vue').then(({ default: CdWidget }) => {
      createApp(CdWidget).mount('#app') // 桌面倒计时挂件
    })
  } else {
    import('./main-window.js').then((m) => m.bootMain()) // 主窗口：Element Plus 在异步 chunk 里
  }
})
