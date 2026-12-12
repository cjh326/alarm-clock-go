<template>
  <div class="cw-root">
    <div class="cw-close" title="关闭挂件（倒计时继续）" @click="close">×</div>
    <!-- 单个倒计时：沙漏主视觉 -->
    <template v-if="items.length === 1">
      <svg class="cw-hg" viewBox="0 0 48 64" aria-hidden="true">
        <polygon class="cw-hg-frame" points="14,6 34,6 25.5,29 25.5,35 34,58 14,58 22.5,35 22.5,29" />
        <polygon class="cw-hg-sand-top" points="17.5,10 30.5,10 24,27.5" />
        <line class="cw-hg-stream" x1="24" y1="30.5" x2="24" y2="51" />
        <polygon class="cw-hg-sand-btm" points="24,39 30.5,54 17.5,54" />
      </svg>
      <div class="cw-time" :class="{ 'cw-done': rem(items[0]) <= 0 }">{{ fmtCd(rem(items[0])) }}</div>
      <div class="cw-bar"><i :style="{ width: pct(items[0]) + '%' }"></i></div>
      <div class="cw-tip">{{ rem(items[0]) <= 0 ? '倒计时结束' : '倒计时进行中 · 可拖动' }}</div>
      <button v-if="rem(items[0]) <= 0" class="cw-more" @click="more(items[0])">⏳ 再来 5 分钟</button>
    </template>
    <!-- 多个倒计时：紧凑列表 -->
    <template v-else>
      <div class="cw-head">{{ allDone ? '全部结束' : activeCount + ' 个倒计时进行中' }}</div>
      <div class="cw-list">
        <div v-for="it in items" :key="it.id" class="cw-row" :class="{ 'cw-row-done': rem(it) <= 0 }">
          <div class="cw-row-top">
            <span class="cw-row-name">{{ it.title || '倒计时' }}</span>
            <span class="cw-row-del" title="取消此倒计时" @click="cancel(it)">×</span>
          </div>
          <span class="cw-row-time">{{ fmtCd(rem(it)) }}</span>
          <div class="cw-row-bar"><i :style="{ width: pct(it) + '%' }"></i></div>
        </div>
      </div>
      <div v-if="allDone" class="cw-more" @click="more(null)">⏳ 再来 5 分钟</div>
      <div v-else class="cw-tip">可拖动 · 点 × 可取消单项</div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { Info, Close, CancelItem, More } from '../wailsjs/go/main/CdWidgetController'

const items = ref([]) // [{id, title, end(Unix秒), total}]
const now = ref(Date.now() / 1000)
let timer = null
let closeTimer = null

const activeCount = computed(() => items.value.filter(it => rem(it) > 0).length)
const allDone = computed(() => items.value.length > 0 && activeCount.value === 0)

function rem(it) { return Math.max(0, (it.end || 0) - now.value) }
function pct(it) {
  const total = it.total || 0
  if (total <= 0) return rem(it) <= 0 ? 0 : 100
  return Math.max(0, Math.min(100, (rem(it) / total) * 100))
}

function fmtCd(sec) {
  const s = Math.max(0, Math.floor(sec))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const ss = s % 60
  return h > 0
    ? `${h}:${String(m).padStart(2, '0')}:${String(ss).padStart(2, '0')}`
    : `${String(m).padStart(2, '0')}:${String(ss).padStart(2, '0')}`
}

function tick() {
  now.value = Date.now() / 1000
  if (items.value.length && allDone.value && !closeTimer) {
    closeTimer = setTimeout(close, 8000) // 全部归零后停留 8 秒（留足时间点「再来5分钟」）自动退场
  }
}

async function close() {
  try { await Close() } catch (e) { /* 进程退出中断桥连接属正常 */ }
}

async function cancel(it) {
  // 本地乐观移除；主进程秒级处理命令文件
  items.value = items.value.filter(x => x.id !== it.id)
  try { await CancelItem(it.id) } catch (e) { /* 忽略 */ }
  if (!items.value.length) close()
}

async function more(it) {
  const title = it ? (it.title || '') : ''
  try { await More(5, title) } catch (e) { /* 忽略 */ }
  close()
}

onMounted(async () => {
  try {
    const info = await Info()
    items.value = Array.isArray(info.items) ? info.items : []
    const accent = info.accent || ''
    if (/^#[0-9a-fA-F]{6}$/.test(accent)) {
      document.documentElement.style.setProperty('--cw-accent', accent)
    }
  } catch (e) { /* 用默认色 */ }
  tick()
  timer = setInterval(tick, 1000)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
  if (closeTimer) clearTimeout(closeTimer)
})
</script>

<style>
:root { --cw-accent: #c0524a; }
* { margin: 0; padding: 0; box-sizing: border-box; }
html, body, #app { height: 100%; overflow: hidden; }
.cw-root {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  background: #fbfaf8;
  --wails-draggable: drag;
  user-select: none;
  font-family: "PingFang SC", "Microsoft YaHei", sans-serif;
}
.cw-close {
  position: absolute;
  top: 4px;
  right: 6px;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  line-height: 1;
  color: #999;
  cursor: pointer;
  border-radius: 50%;
  --wails-draggable: no-drag;
}
.cw-close:hover { color: #333; background: rgba(0, 0, 0, 0.07); }
.cw-hg { width: 52px; height: 68px; --wails-draggable: no-drag; }
.cw-hg-frame { fill: rgba(0,0,0,0.04); stroke: var(--cw-accent); stroke-width: 2.5; stroke-linejoin: round; }
.cw-hg-sand-top {
  fill: var(--cw-accent);
  transform-origin: 24px 27.5px;
  animation: cw-sand-top 4s linear infinite;
}
.cw-hg-stream {
  stroke: var(--cw-accent);
  stroke-width: 2;
  stroke-linecap: round;
  stroke-dasharray: 3 4;
  animation: cw-stream 0.6s linear infinite, cw-fade 4s linear infinite;
}
.cw-hg-sand-btm {
  fill: var(--cw-accent);
  transform-origin: 24px 54px;
  transform: scaleY(0);
  animation: cw-sand-btm 4s linear infinite;
}
@keyframes cw-sand-top {
  0% { transform: scaleY(1); }
  88% { transform: scaleY(0.06); }
  100% { transform: scaleY(0.06); }
}
@keyframes cw-sand-btm {
  0% { transform: scaleY(0); }
  12% { transform: scaleY(0); }
  88% { transform: scaleY(1); }
  100% { transform: scaleY(1); }
}
@keyframes cw-stream { to { stroke-dashoffset: -7; } }
@keyframes cw-fade {
  0%, 84% { opacity: 1; }
  92%, 100% { opacity: 0; }
}
.cw-time {
  font-size: 42px;
  font-weight: 800;
  color: var(--cw-accent);
  font-variant-numeric: tabular-nums;
  letter-spacing: 2px;
  line-height: 1;
  --wails-draggable: no-drag;
}
.cw-time.cw-done { color: #bbb; }
.cw-bar {
  width: 180px;
  height: 6px;
  border-radius: 999px;
  background: rgba(0, 0, 0, 0.08);
  overflow: hidden;
  --wails-draggable: no-drag;
}
.cw-bar i {
  display: block;
  height: 100%;
  border-radius: 999px;
  background: var(--cw-accent);
  transition: width 1s linear;
}
.cw-tip { font-size: 12px; color: #999; --wails-draggable: no-drag; }
.cw-more {
  padding: 7px 18px;
  border: none;
  border-radius: 999px;
  background: var(--cw-accent);
  color: #fff;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  --wails-draggable: no-drag;
}
.cw-more:hover { opacity: 0.88; }
/* 多倒计时列表 */
.cw-head { font-size: 15px; font-weight: 700; color: #333; --wails-draggable: no-drag; }
.cw-list {
  width: 200px;
  max-height: 210px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  --wails-draggable: no-drag;
}
.cw-row {
  padding: 7px 10px;
  border-radius: 12px;
  background: rgba(0, 0, 0, 0.045);
}
.cw-row-done { opacity: 0.55; }
.cw-row-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}
.cw-row-name {
  font-size: 12px;
  color: #666;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
  min-width: 0;
}
.cw-row-del {
  font-size: 14px;
  line-height: 1;
  color: #bbb;
  cursor: pointer;
  padding: 0 2px;
}
.cw-row-del:hover { color: #d9534f; }
.cw-row-time {
  font-size: 22px;
  font-weight: 800;
  color: var(--cw-accent);
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
}
.cw-row-bar {
  margin-top: 5px;
  height: 4px;
  border-radius: 999px;
  background: rgba(0, 0, 0, 0.08);
  overflow: hidden;
}
.cw-row-bar i {
  display: block;
  height: 100%;
  border-radius: 999px;
  background: var(--cw-accent);
  transition: width 1s linear;
}
</style>
