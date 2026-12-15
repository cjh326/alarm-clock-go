<template>
  <div class="alert-page" :class="{ 'has-bg': bg && !bgFailed }">
    <!-- 自定义背景（图片 / 静音循环视频）；src 优先用 main.js 预取的内存 blob，加载完淡入 -->
    <img v-if="bg === 'image' && !bgFailed" class="bg-media" :class="{ visible: bgLoaded }" :src="bgSrc" alt="" @load="bgLoaded = true" @error="bgFailed = true">
    <video v-else-if="bg === 'video' && !bgFailed" class="bg-media" :class="{ visible: bgLoaded }" :src="bgSrc" autoplay muted loop playsinline preload="auto" @loadeddata="bgLoaded = true" @error="bgFailed = true"></video>
    <!-- 暗化遮罩：压住背景亮度，保证卡片文字可读 -->
    <div v-if="bg && !bgFailed" class="bg-veil"></div>

    <!-- 主题色光晕背景 -->
    <div class="glow glow-a"></div>
    <div class="glow glow-b"></div>

    <!-- iOS 风格毛玻璃卡片 -->
    <div class="alert-card">
      <div class="bell-badge">
        <svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M18 8a6 6 0 0 0-12 0c0 7-3 9-3 9h18s-3-2-3-9" />
          <path d="M13.7 21a2 2 0 0 1-3.4 0" />
        </svg>
      </div>

      <h1 class="alert-title" :class="{ 'cd-festive': isCountday }"><span v-if="isCountday" class="cd-emoji">📅</span>{{ titleText }}</h1>
      <p v-if="info.note" class="alert-note" :class="{ 'cd-marquee': isCountday }">
        <template v-if="isCountday"><span class="cd-track"><span>{{ marqueeText }}</span><span>{{ marqueeText }}</span></span></template>
        <template v-else>{{ info.note }}</template>
      </p>

      <div class="alert-clock">{{ clock }}</div>
      <div class="alert-date">{{ date }}</div>

      <div class="alert-actions">
        <button class="alert-close" @click="quit">我知道了</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'

// 直接走 window.go 桥（wails 绑定生成器只为 App 生成文件，AlertController 手动调）
const ctl = () => window.go.main.AlertController
const Info = () => ctl().Info()
const Quit = () => ctl().Quit()
const Ready = () => ctl().Ready()

const info = ref({ title: '闹钟提醒', note: '', theme: '', bg: '', accent: '' })
// 倒数日提醒（scheduler 用 📅 前缀标记）→ 标题/文案套节日特效
const isCountday = computed(() => (info.value.title || '').startsWith('📅'))
// emoji 单独渲染（不能参与渐变 clip，否则被填成色块）
const titleText = computed(() => (info.value.title || '').replace(/^📅\s*/, ''))
// 跑马灯文本：文案 + 分隔符（渲染两份无缝循环）
const marqueeText = computed(() => {
  const n = (info.value.note || '').trim()
  return n ? n + '　　✦　　' : ''
})
const bg = ref('')
const bgFailed = ref(false)
const bgLoaded = ref(false)
const bgSrc = ref('/alertbg')
const clock = ref('')
const date = ref('')
let timer = null

function tick() {
  const now = new Date()
  clock.value = `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`
  const week = ['日', '一', '二', '三', '四', '五', '六'][now.getDay()]
  date.value = `${now.getFullYear()}年${now.getMonth() + 1}月${now.getDate()}日 · 星期${week}`
}

onMounted(async () => {
  try {
    info.value = await Info()
  } catch (e) { /* 保底显示默认标题 */ }
  // 弹框 UI 跟随主界面皮肤（style.css 的 html[data-theme] 变量集）
  document.documentElement.dataset.theme = info.value.theme || 'light'
  // 自定义主题色覆盖（与主窗口 applyAccent 同逻辑）
  if (info.value.accent) {
    const hex = info.value.accent.replace('#', '')
    const n = parseInt(hex.length === 3 ? hex.split('').map(c => c + c).join('') : hex, 16)
    if (!isNaN(n)) {
      const root = document.documentElement
      root.style.setProperty('--accent', info.value.accent)
      root.style.setProperty('--accent-soft', `rgba(${(n >> 16) & 255}, ${(n >> 8) & 255}, ${n & 255}, 0.14)`)
      root.style.setProperty('--el-color-primary', info.value.accent)
    }
  }
  bg.value = info.value.bg || ''
  // 优先用 main.js 并行预取的内存 blob（图已就绪，渲染即显示）
  if (window.__alertBgUrl) bgSrc.value = window.__alertBgUrl
  tick()
  timer = setInterval(tick, 1000)
  // 内容就绪信号：改窗口标题供外部工具测量渲染耗时（不影响无边框 UI 显示）
  document.title = 'ALERT_READY'
  // 通知 Go 侧起播铃声（白板期保持安静，内容与声音同步出现）
  try { Ready() } catch (e) { /* 起播由 Go 侧超时兜底 */ }
})
onUnmounted(() => clearInterval(timer))

function quit() {
  Quit().finally(() => window.close())
}
</script>

<style scoped>
.alert-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(180deg, var(--bg, #f2f2f7) 0%, var(--bg-deep, #e8e9ee) 100%);
  color: var(--ink, #1c1c1e);
  user-select: none;
  overflow: hidden;
  position: relative;
}

/* 自定义背景：图片/视频铺满全屏，裁剪填充；就绪后淡入（加载期显示主题色过渡） */
.bg-media {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  z-index: 0;
  pointer-events: none;
  opacity: 0;
  transition: opacity 0.25s ease;
}
.bg-media.visible {
  opacity: 1;
}

/* 暗化遮罩：上下稍重中间稍轻，突出中间卡片并保证文字可读 */
.bg-veil {
  position: absolute;
  inset: 0;
  z-index: 0;
  background: linear-gradient(180deg, rgba(0, 0, 0, 0.32) 0%, rgba(0, 0, 0, 0.08) 42%, rgba(0, 0, 0, 0.36) 100%);
  pointer-events: none;
}

/* 有自定义背景时文字切换为白色系 + 阴影，保证任意明暗的图上可读 */
.alert-page.has-bg .alert-title,
.alert-page.has-bg .alert-clock {
  color: #ffffff;
  text-shadow: 0 2px 14px rgba(0, 0, 0, 0.5);
}
.alert-page.has-bg .alert-note,
.alert-page.has-bg .alert-date {
  color: rgba(255, 255, 255, 0.82);
  text-shadow: 0 1px 8px rgba(0, 0, 0, 0.5);
}
.alert-page.has-bg .bell-badge {
  color: #ffffff;
  background: rgba(255, 255, 255, 0.18);
}

/* 主题色柔光光晕：径向渐变 + 小面积（大 GPU 层会拖慢首帧，白板期变长） */
.glow {
  position: absolute;
  border-radius: 50%;
  pointer-events: none;
}
.glow-a {
  width: 520px; height: 520px;
  top: -180px; left: -120px;
  background: radial-gradient(circle, var(--accent-soft, rgba(0, 122, 255, 0.14)) 0%, rgba(0, 122, 255, 0) 58%);
}
.glow-b {
  width: 460px; height: 460px;
  bottom: -200px; right: -100px;
  background: radial-gradient(circle, var(--accent-soft, rgba(0, 122, 255, 0.12)) 0%, rgba(0, 122, 255, 0) 58%);
}

.alert-card {
  position: relative;
  z-index: 1;
  width: min(720px, 86vw);
  padding: 52px 56px 46px;
  text-align: center;
  /* 沉浸式：背景图/主题色就是整个界面背景，内容直接排在上面，不再套卡片底 */
  animation: cardIn 0.45s cubic-bezier(0.22, 1, 0.36, 1) both;
}
@keyframes cardIn {
  from { opacity: 0; transform: translateY(26px) scale(0.96); }
  to   { opacity: 1; transform: translateY(0) scale(1); }
}

.bell-badge {
  width: 76px; height: 76px;
  margin: 0 auto 22px;
  display: flex; align-items: center; justify-content: center;
  color: var(--accent, #007aff);
  background: var(--accent-soft, rgba(0, 122, 255, 0.12));
  border-radius: 26px;
  animation: bellPulse 1.6s ease-in-out infinite;
}
@keyframes bellPulse {
  0%, 100% { transform: scale(1); }
  50%      { transform: scale(1.07); }
}

.alert-title {
  margin: 0 0 10px;
  font-size: 40px;
  font-weight: 700;
  letter-spacing: 1px;
  color: var(--ink, #1c1c1e);
}
.alert-note {
  margin: 0 auto 8px;
  max-width: 560px;
  font-size: 19px;
  line-height: 1.6;
  font-weight: 400;
  color: var(--ink-2, #8e8e93);
}

/* ---- 倒数日节日特效：标题柔光呼吸 + 文案白色跑马灯 ---- */
.alert-title.cd-festive {
  font-size: 50px;
  font-weight: 800;
  animation: cdTitleGlow 2.6s ease-in-out infinite;
}
.cd-emoji { margin-right: 8px; }
@keyframes cdTitleGlow {
  0%, 100% { text-shadow: 0 2px 14px rgba(0, 0, 0, 0.45), 0 0 10px rgba(255, 214, 112, 0.2); }
  50%      { text-shadow: 0 2px 14px rgba(0, 0, 0, 0.45), 0 0 26px rgba(255, 214, 112, 0.7), 0 0 46px rgba(255, 178, 56, 0.32); }
}
/* 文案跑马灯：白字左右循环，两侧渐隐 */
.alert-note.cd-marquee {
  max-width: 660px;
  overflow: hidden;
  white-space: nowrap;
  font-size: 21px;
  font-weight: 600;
  color: var(--ink, #1c1c1e);
  -webkit-mask-image: linear-gradient(90deg, transparent, #000 12%, #000 88%, transparent);
  mask-image: linear-gradient(90deg, transparent, #000 12%, #000 88%, transparent);
}
.alert-page.has-bg .alert-note.cd-marquee {
  color: #ffffff;
  text-shadow: 0 1px 8px rgba(0, 0, 0, 0.55);
}
.cd-track {
  display: inline-block;
  white-space: nowrap;
  animation: cdMarquee 13s linear infinite;
}
@keyframes cdMarquee {
  from { transform: translateX(0); }
  to   { transform: translateX(-50%); }
}

.alert-clock {
  margin-top: 18px;
  font-size: 108px;
  font-weight: 200;
  line-height: 1.05;
  letter-spacing: 2px;
  color: var(--ink, #1c1c1e);
  font-variant-numeric: tabular-nums;
}
.alert-date {
  margin-top: 8px;
  font-size: 16px;
  font-weight: 500;
  letter-spacing: 1px;
  color: var(--ink-2, #8e8e93);
}

.alert-actions {
  margin-top: 40px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
}
.alert-close {
  margin-top: 0;
  padding: 16px 72px;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 2px;
  color: #ffffff;
  background: var(--accent, #007aff);
  border: none;
  border-radius: 999px;
  cursor: pointer;
  box-shadow: 0 10px 28px var(--accent-soft, rgba(0, 122, 255, 0.12));
  transition: transform 0.15s ease, filter 0.15s ease;
}
.alert-close:hover  { filter: brightness(1.08); }
.alert-close:active { transform: scale(0.96); }
</style>
