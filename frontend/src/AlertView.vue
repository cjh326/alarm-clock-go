<template>
  <div class="alert-page">
    <div class="alert-inner">
      <div class="alert-ring">钟</div>
      <h1 class="alert-title">{{ info.title }}</h1>
      <p v-if="info.note" class="alert-note">{{ info.note }}</p>
      <div class="alert-clock">{{ clock }}</div>
      <div class="alert-date">{{ date }}</div>
      <button class="alert-close" @click="quit">我知道了，关闭提醒</button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

// 直接走 window.go 桥（wails 绑定生成器只为 App 生成文件，AlertController 手动调）
const ctl = () => window.go.main.AlertController
const Info = () => ctl().Info()
const Quit = () => ctl().Quit()

const info = ref({ title: '闹钟提醒', note: '' })
const clock = ref('')
const date = ref('')
let timer = null

function tick() {
  const now = new Date()
  clock.value = `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}:${String(now.getSeconds()).padStart(2, '0')}`
  const week = ['日', '一', '二', '三', '四', '五', '六'][now.getDay()]
  date.value = `${now.getFullYear()}年${now.getMonth() + 1}月${now.getDate()}日 · 星期${week}`
}

onMounted(async () => {
  try {
    info.value = await Info()
  } catch (e) { /* 保底显示默认标题 */ }
  tick()
  timer = setInterval(tick, 1000)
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
  background:
    radial-gradient(900px 500px at 50% 20%, rgba(166, 63, 54, 0.28), transparent),
    linear-gradient(160deg, #241f1a 0%, #1a1613 60%, #0f0d0b 100%);
  color: #f3e9d9;
  user-select: none;
}
.alert-inner { text-align: center; padding: 40px; }
.alert-ring {
  width: 110px; height: 110px;
  margin: 0 auto 30px;
  display: flex; align-items: center; justify-content: center;
  border: 3px solid rgba(192, 82, 74, 0.85);
  border-radius: 50%;
  color: #e8b4ad;
  font-size: 46px;
  font-weight: 700;
  animation: pulse 1.2s ease-in-out infinite;
  box-shadow: 0 0 0 0 rgba(192, 82, 74, 0.45);
}
@keyframes pulse {
  0%   { box-shadow: 0 0 0 0 rgba(192, 82, 74, 0.45); transform: scale(1); }
  50%  { box-shadow: 0 0 0 26px rgba(192, 82, 74, 0); transform: scale(1.04); }
  100% { box-shadow: 0 0 0 0 rgba(192, 82, 74, 0); transform: scale(1); }
}
.alert-title {
  margin: 0 0 14px;
  font-size: 52px;
  letter-spacing: 6px;
  color: #f8f1e4;
}
.alert-note {
  margin: 0 auto 30px;
  max-width: 720px;
  font-size: 22px;
  line-height: 1.7;
  color: #cdbfa8;
}
.alert-clock {
  font-size: var(--fs-clock, 120px);
  font-weight: 700;
  line-height: 1.1;
  color: #f3e9d9;
  font-variant-numeric: tabular-nums;
  letter-spacing: 4px;
}
.alert-date {
  margin-top: 10px;
  font-size: 18px;
  color: #9d9284;
  letter-spacing: 3px;
}
.alert-close {
  margin-top: 56px;
  padding: 16px 64px;
  font-size: 22px;
  letter-spacing: 4px;
  color: #fff8ef;
  background: linear-gradient(180deg, #b5544b, #96382f);
  border: none;
  border-radius: 999px;
  cursor: pointer;
  box-shadow: 0 8px 24px rgba(166, 63, 54, 0.5);
  transition: transform 0.15s, box-shadow 0.15s;
}
.alert-close:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 30px rgba(166, 63, 54, 0.65);
}
</style>
