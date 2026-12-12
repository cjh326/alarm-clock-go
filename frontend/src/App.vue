<template>
  <div class="page">
    <!-- 顶部：iOS 毛玻璃导航栏 -->
    <header class="header">
      <div class="brand">
        <div class="brand-icon">
          <!-- 白色时钟 SVG -->
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
               stroke-linecap="round" stroke-linejoin="round" class="svg-ic">
            <circle cx="12" cy="12" r="9"/>
            <polyline points="12 7 12 12 15.5 14"/>
          </svg>
        </div>
        <div>
          <h1 class="brand-title">定时闹钟</h1>
          <div class="brand-sub">{{ enabledCount }} 个提醒进行中</div>
        </div>
      </div>
      <div class="header-actions">
        <button class="icon-btn no-drag" title="最小化到托盘" @click="WindowMinimise()">
          <!-- 最小化 SVG -->
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
               stroke-linecap="round" stroke-linejoin="round" class="svg-ic">
            <line x1="5" y1="12" x2="19" y2="12"/>
          </svg>
        </button>
        <button class="icon-btn no-drag" title="设置" @click="openSettings">
          <!-- 齿轮 SVG -->
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
               stroke-linecap="round" stroke-linejoin="round" class="svg-ic">
            <circle cx="12" cy="12" r="3"/>
            <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/>
          </svg>
        </button>
        <button class="icon-btn" title="批量生成" @click="openBatchGen">
          <!-- 四宫格 SVG -->
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
               stroke-linecap="round" stroke-linejoin="round" class="svg-ic">
            <rect x="3" y="3" width="7" height="7" rx="1.5"/>
            <rect x="14" y="3" width="7" height="7" rx="1.5"/>
            <rect x="14" y="14" width="7" height="7" rx="1.5"/>
            <rect x="3" y="14" width="7" height="7" rx="1.5"/>
          </svg>
        </button>
        <button class="primary-btn" @click="openEditor()">＋ 新建</button>
        <button class="icon-btn danger" title="退出程序" @click="confirmQuit">
          <!-- 电源 SVG -->
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
               stroke-linecap="round" stroke-linejoin="round" class="svg-ic">
            <path d="M18.36 6.64a9 9 0 1 1-12.73 0"/>
            <line x1="12" y1="2" x2="12" y2="11"/>
          </svg>
        </button>
      </div>
    </header>

    <!-- 批量操作条 -->
    <transition name="fade">
      <div v-if="selected.length" class="bulk-bar">
        <span class="bulk-tip">已选 {{ selected.length }} 项</span>
        <button class="pill-btn green" @click="bulkEnable(true)">启用</button>
        <button class="pill-btn orange" @click="bulkEnable(false)">停用</button>
        <button class="pill-btn red" @click="bulkDelete">删除</button>
        <button class="pill-btn ghost" @click="clearSelection">取消</button>
      </div>
    </transition>

    <!-- 列表：iOS 卡片式 -->
    <main class="list-wrap">
      <div class="list-toolbar">
        <input v-model="searchText" class="search-input" type="text" placeholder="搜索标题 / 备注 / 时间，如 08:00" />
        <div class="seg">
          <button v-for="f in filterOptions" :key="f.key" class="seg-item" :class="{ active: filterMode === f.key }" @click="filterMode = f.key">{{ f.label }}</button>
        </div>
        <span class="count-hint">{{ filteredAlarms.length }} / {{ alarms.length }} 条</span>
      </div>
      <div class="table-card">
        <el-table
          ref="tableRef"
          :data="filteredAlarms"
          height="100%"
          @selection-change="onSelectionChange"
          empty-text="还没有闹钟，点右上角「＋ 新建」或「批量生成」"
          class="ios-table"
        >
          <el-table-column type="selection" width="46" />
          <el-table-column label="时间" width="120">
            <template #default="{ row }">
              <span class="time-text">{{ row.time }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="title" label="标题" min-width="150" show-overflow-tooltip />
          <el-table-column prop="note" label="备注" min-width="170" show-overflow-tooltip>
            <template #default="{ row }">
              <span class="note-text">{{ row.note || '—' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="重复" width="160">
            <template #default="{ row }">
              <span class="repeat-tag">{{ repeatText(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="启用" width="80" align="center">
            <template #default="{ row }">
              <el-switch :model-value="row.enabled" @change="v => toggleOne(row, v)" />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="130" align="center">
            <template #default="{ row }">
              <button class="link-btn" @click="openEditor(row)">编辑</button>
              <button class="link-btn red" @click="delOne(row)">删除</button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </main>

    <!-- 编辑弹窗 -->
    <el-dialog v-model="editorVisible" :title="form.id ? '编辑闹钟' : '新建闹钟'" width="480px" destroy-on-close>
      <el-form :model="form" label-width="72px" label-position="left">
        <el-form-item label="时间" required>
          <div class="time-multi">
            <el-time-picker v-model="form.timeDate" format="HH:mm" placeholder="选择时间" style="flex: 1" />
            <button v-if="!form.id" class="pill-btn ghost" @click="addTimeToBatch">＋ 加入列表</button>
          </div>
          <div v-if="form.timeList.length" class="time-chips">
            <span v-for="(t, i) in form.timeList" :key="t" class="chip">
              {{ t }}<a class="chip-x" @click="form.timeList.splice(i, 1)">×</a>
            </span>
            <a class="chip-clear" @click="form.timeList = []">清空</a>
            <span class="chip-hint">保存时将创建 {{ form.timeList.length }} 个闹钟</span>
          </div>
        </el-form-item>
        <el-form-item label="标题">
          <el-input v-model="form.title" placeholder="如：午休结束" maxlength="30" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.note" type="textarea" :rows="2" placeholder="全屏弹框会显示这段话" maxlength="100" />
        </el-form-item>
        <el-form-item label="铃声">
          <div class="music-block">
            <div class="tone-row">
              <button v-for="t in builtinTones" :key="t.key" class="pill-btn tone-btn"
                :class="{ 'tone-active': form.musicPath === t.key }"
                @click="form.musicPath = t.key">{{ t.label }}</button>
            </div>
            <div class="music-row">
              <span class="music-path">{{ isBuiltin(form.musicPath) ? (toneLabel(form.musicPath) + (form.musicPath ? '' : '（跟随全局默认）')) : form.musicPath }}</span>
              <button class="pill-btn ghost" @click="pickAlarmMusic">选择文件</button>
              <button class="pill-btn ghost" v-if="form.musicPath && !isBuiltin(form.musicPath)" @click="form.musicPath = ''">清除文件</button>
              <button class="pill-btn ghost" :class="{ 'pill-playing': previewing }" @click="togglePreview(form.musicPath || '')">
                {{ previewing ? '停止' : '试听' }}
              </button>
            </div>
          </div>
        </el-form-item>
        <el-form-item label="重复">
          <el-radio-group v-model="form.repeat">
            <el-radio-button value="once">一次</el-radio-button>
            <el-radio-button value="daily">每天</el-radio-button>
            <el-radio-button value="weekly">每周</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="form.repeat === 'once'" label="日期" required>
          <el-date-picker v-model="form.dateDate" type="date" format="YYYY-MM-DD" value-format="YYYY-MM-DD" placeholder="选择日期" style="width: 100%" />
        </el-form-item>
        <el-form-item v-if="form.repeat === 'weekly'" label="星期" required>
          <el-checkbox-group v-model="form.weekdays">
            <el-checkbox v-for="d in weekdayOptions" :key="d.value" :value="d.value">{{ d.label }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button round @click="editorVisible = false">取消</el-button>
        <el-button round type="primary" @click="saveEditor">保存</el-button>
      </template>
    </el-dialog>

    <!-- 批量生成弹窗 -->
    <el-dialog v-model="genVisible" title="批量生成闹钟" width="560px" destroy-on-close>
      <el-form :model="gen" label-width="86px" label-position="left">
        <el-form-item label="标题模板">
          <el-input v-model="gen.title" placeholder="支持占位符 {time} {date}，如：第 {time} 节下课" maxlength="30" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="gen.note" type="textarea" :rows="2" maxlength="100" />
        </el-form-item>
        <el-form-item label="重复">
          <el-radio-group v-model="gen.repeat">
            <el-radio-button value="once">指定日期</el-radio-button>
            <el-radio-button value="daily">每天</el-radio-button>
            <el-radio-button value="weekly">每周</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="gen.repeat === 'once'" label="日期范围" required>
          <el-date-picker
            v-model="gen.dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始"
            end-placeholder="结束"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item v-if="gen.repeat === 'weekly'" label="星期" required>
          <el-checkbox-group v-model="gen.weekdays">
            <el-checkbox v-for="d in weekdayOptions" :key="d.value" :value="d.value">{{ d.label }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="时间模式">
          <el-radio-group v-model="gen.timeMode">
            <el-radio value="list">手动列时间</el-radio>
            <el-radio value="range">按间隔铺开</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="gen.timeMode === 'list'" label="时间列表" required>
          <el-input v-model="gen.timeListText" type="textarea" :rows="3"
            placeholder="每行一个时间，如：&#10;08:00&#10;09:30&#10;14:00" />
        </el-form-item>
        <el-form-item v-if="gen.timeMode === 'range'" label="时间范围" required>
          <div class="range-row">
            <el-time-picker v-model="gen.rangeStartD" format="HH:mm" placeholder="开始" style="width: 46%" />
            <span class="range-sep">至</span>
            <el-time-picker v-model="gen.rangeEndD" format="HH:mm" placeholder="结束" style="width: 46%" />
          </div>
          <div class="range-row" style="margin-top: 8px">
            <span class="range-label">间隔</span>
            <el-input-number v-model="gen.intervalMin" :min="1" :max="720" />
            <span class="range-label">分钟</span>
          </div>
        </el-form-item>
      </el-form>
      <div class="gen-preview" v-if="genCount > 0">将生成 <b>{{ genCount }}</b> 个闹钟</div>
      <template #footer>
        <el-button round @click="genVisible = false">取消</el-button>
        <el-button round type="primary" :loading="genLoading" @click="doBatchGen">生成</el-button>
      </template>
    </el-dialog>

    <!-- 设置弹窗 -->
    <el-dialog v-model="settingsVisible" title="设置" width="480px" destroy-on-close>
      <div class="settings-group">
        <div class="group-title">外观</div>
        <div class="row-card">
          <span class="row-label">皮肤</span>
          <div class="skin-row">
            <button
              v-for="t in themes" :key="t.key"
              class="skin-dot" :class="{ active: settings.theme === t.key }"
              :style="{ background: t.swatch }"
              :title="t.name"
              @click="applyTheme(t.key)"
            >
              <span v-if="settings.theme === t.key" class="skin-check">✓</span>
            </button>
          </div>
        </div>
        <div class="row-card">
          <span class="row-label">开机自动启动</span>
          <el-switch :model-value="autoStart" @change="toggleAutoStart" />
        </div>
        <div class="row-card">
          <span class="row-label">弹框背景</span>
          <div class="music-row">
            <span class="music-path">{{ alertBgLabel }}</span>
            <button class="pill-btn ghost" @click="pickAlertBg">选择</button>
            <button class="pill-btn ghost" v-if="settings.alertBg" @click="settings.alertBg = ''">清除</button>
          </div>
        </div>
        <div class="row-card">
          <span class="row-label">窗口行为</span>
          <span class="row-note">无系统标题栏；拖动顶部空白可移动窗口，按钮区旁的「—」为最小化，仅头部红色 ⏻ 才真正退出</span>
        </div>
      </div>

      <div class="settings-group">
        <div class="group-title">提醒音乐</div>
        <div class="row-card">
          <span class="row-label">内置音色</span>
          <div class="tone-row">
            <button v-for="t in builtinTones" :key="t.key" class="pill-btn tone-btn"
              :class="{ 'tone-active': settings.musicPath === t.key }"
              @click="settings.musicPath = t.key">{{ t.label }}</button>
            <button class="pill-btn ghost" :class="{ 'pill-playing': previewing }" @click="togglePreview(settings.musicPath || '')">
              {{ previewing ? '停止' : '试听' }}
            </button>
          </div>
        </div>
        <div class="row-card">
          <span class="row-label">自定义文件</span>
          <div class="music-row">
            <span class="music-path">{{ isBuiltin(settings.musicPath) ? '未选择（使用内置音色）' : settings.musicPath }}</span>
            <button class="pill-btn ghost" @click="pickMusic">选择</button>
            <button class="pill-btn ghost" v-if="settings.musicPath && !isBuiltin(settings.musicPath)" @click="settings.musicPath = ''">清除</button>
          </div>
        </div>
        <div class="row-card">
          <span class="row-label">音量</span>
          <div class="vol-row">
            <el-slider v-model="volumePct" :min="0" :max="100" style="width: 170px" />
            <span class="vol-text">{{ volumePct }}%</span>
          </div>
        </div>
        <div class="row-card">
          <span class="row-label">试听效果</span>
          <button class="pill-btn ghost" @click="testAlert">试弹框</button>
        </div>
      </div>

      <div class="settings-group">
        <div class="group-title">关于</div>
        <div class="row-card">
          <span class="row-label">定时闹钟 GO</span>
          <span class="row-note">v1.6 · Wails + Vue</span>
        </div>
      </div>

      <template #footer>
        <el-button round @click="settingsVisible = false">取消</el-button>
        <el-button round type="primary" @click="saveSettings">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  GetAlarms, SaveAlarm, SetAlarmsEnabled, DeleteAlarms,
  BatchGenerate, GetSettings, SaveSettings, ChooseMusic, ChooseAlertBg, TestAlert,
  GetAutoStart, SetAutoStart, QuitApp, PreviewMusic, StopPreview,
} from '../wailsjs/go/main/App'
import { EventsOn, WindowMinimise } from '../wailsjs/runtime/runtime'

const weekdayOptions = [
  { value: 1, label: '一' }, { value: 2, label: '二' }, { value: 3, label: '三' },
  { value: 4, label: '四' }, { value: 5, label: '五' }, { value: 6, label: '六' },
  { value: 0, label: '日' },
]

const themes = [
  { key: 'light', name: 'iOS 浅色', swatch: 'linear-gradient(135deg,#ffffff,#d8dce4)' },
  { key: 'dark', name: 'iOS 深色', swatch: 'linear-gradient(135deg,#3a3a3c,#0f0f10)' },
  { key: 'vermilion', name: '朱砂', swatch: 'linear-gradient(135deg,#e08a7e,#c2453a)' },
  { key: 'mint', name: '青瓷', swatch: 'linear-gradient(135deg,#7fd8b0,#0e9f6e)' },
]

const alarms = ref([])
const selected = ref([])
const tableRef = ref()
const editorVisible = ref(false)
const genVisible = ref(false)
const genLoading = ref(false)
const settingsVisible = ref(false)
const settings = reactive({ theme: 'light', musicPath: '', volume: 0.8, alertBg: '' })
const autoStart = ref(false)
const volumePct = ref(80)
const enabledCount = computed(() => alarms.value.filter(a => a.enabled).length)

// 弹框背景显示文案：文件名 + 类型标注
const alertBgLabel = computed(() => {
  if (!settings.alertBg) return '未设置（跟随主题）'
  const name = settings.alertBg.split(/[\\/]/).pop()
  const kind = /\.(mp4|webm)$/i.test(name) ? '视频' : '图片'
  return `${name}（${kind}）`
})

// 搜索/筛选
const searchText = ref('')
const filterMode = ref('all')
const filterOptions = [
  { key: 'all', label: '全部' },
  { key: 'on', label: '启用中' },
  { key: 'off', label: '已停用' },
]
const filteredAlarms = computed(() => {
  let arr = alarms.value
  if (filterMode.value === 'on') arr = arr.filter(a => a.enabled)
  else if (filterMode.value === 'off') arr = arr.filter(a => !a.enabled)
  const q = searchText.value.trim().toLowerCase()
  if (q) {
    arr = arr.filter(a =>
      (a.title || '').toLowerCase().includes(q) ||
      (a.note || '').toLowerCase().includes(q) ||
      (a.time || '').includes(q) ||
      (a.date || '').includes(q))
  }
  return arr
})

// 铃声试听（设置与编辑弹窗共用一个播放状态）
// 状态用乐观更新：点击立即翻转，即使后端调用挂起也不会卡死按钮
const previewing = ref(false)

// 内置音色库（与后端 builtin: 协议值对应；空值 = 默认钢琴）
const builtinTones = [
  { key: '', label: '钢琴' },          // 默认，存空值
  { key: 'builtin:water', label: '流水' },
  { key: 'builtin:bird', label: '小鸟' },
  { key: 'builtin:chime', label: '风铃' },
  { key: 'builtin:rain', label: '雨声' },
  { key: 'builtin:wave', label: '海浪' },
  { key: 'builtin:marimba', label: '木琴' },
  { key: 'builtin:musicbox', label: '八音盒' },
]
function toneLabel(path) {
  const t = builtinTones.find(t => t.key === (path || ''))
  return t ? t.label : path
}
function isBuiltin(path) {
  return !path || path.startsWith('builtin:')
}
async function togglePreview(path) {
  if (previewing.value) {
    previewing.value = false
    try { await StopPreview() } catch (e) { /* 忽略，下次点击可重试 */ }
    return
  }
  previewing.value = true
  try {
    await PreviewMusic(path || '')
  } catch (e) {
    previewing.value = false
  }
}
async function stopPreviewIfPlaying() {
  if (!previewing.value) return
  previewing.value = false
  try { await StopPreview() } catch (e) { /* 忽略 */ }
}

const form = reactive({
  id: '', title: '', note: '', repeat: 'once', enabled: true,
  timeDate: new Date(2020, 0, 1, 8, 0), dateDate: '', weekdays: [1, 2, 3, 4, 5],
  timeList: [],  // 新建时可攒多个时间点，保存时批量创建
  musicPath: '', // 独立铃声；空=跟随全局设置
})

const gen = reactive({
  title: '', note: '', repeat: 'once', dateRange: null,
  weekdays: [1, 2, 3, 4, 5], timeMode: 'list',
  timeListText: '', rangeStartD: new Date(2020, 0, 1, 8, 0), rangeEndD: new Date(2020, 0, 1, 18, 0),
  intervalMin: 30,
})

const genCount = computed(() => {
  const times = gen.timeMode === 'list'
    ? parseTimeList(gen.timeListText).length
    : spreadRange(gen.rangeStartD, gen.rangeEndD, gen.intervalMin).length
  const dates = gen.repeat === 'once'
    ? (gen.dateRange && gen.dateRange.length === 2 ? daysBetween(gen.dateRange[0], gen.dateRange[1]) : 0)
    : 1
  return times * Math.max(dates, gen.repeat === 'once' ? 0 : 1)
})

function parseTimeList(text) {
  return String(text || '').split(/[\s,，;；]+/).map(s => s.trim()).filter(isValidTime)
}
function isValidTime(s) {
  return /^([01]?\d|2[0-3]):[0-5]\d$/.test(s)
}
function fmtHM(d) {
  if (!(d instanceof Date)) return ''
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}
function spreadRange(startD, endD, interval) {
  if (!(startD instanceof Date) || !(endD instanceof Date) || !interval) return []
  const s = startD.getHours() * 60 + startD.getMinutes()
  const e = endD.getHours() * 60 + endD.getMinutes()
  if (e < s) return []
  const out = []
  for (let t = s; t <= e; t += interval) {
    out.push(`${String(Math.floor(t / 60)).padStart(2, '0')}:${String(t % 60).padStart(2, '0')}`)
  }
  return out
}
function daysBetween(a, b) {
  const d1 = new Date(a), d2 = new Date(b)
  if (isNaN(d1) || isNaN(d2) || d2 < d1) return 0
  return Math.round((d2 - d1) / 86400000) + 1
}

function applyTheme(key) {
  settings.theme = key
  document.documentElement.dataset.theme = key
  document.documentElement.classList.toggle('dark', key === 'dark')
}

async function refresh() {
  alarms.value = await GetAlarms()
}

onMounted(async () => {
  // 先取设置应用皮肤，避免闪默认色
  try {
    const s = await GetSettings()
    settings.theme = s.theme || 'light'
    settings.musicPath = s.musicPath || ''
    settings.volume = typeof s.volume === 'number' ? s.volume : 0.8
    settings.alertBg = s.alertBg || ''
    volumePct.value = Math.round(settings.volume * 100)
  } catch (e) { /* 用默认皮肤 */ }
  applyTheme(settings.theme)
  autoStart.value = await GetAutoStart().catch(() => false)
  await refresh()
  EventsOn('alarms:changed', refresh)
})

function repeatText(row) {
  if (row.repeat === 'once') return row.date || '一次'
  if (row.repeat === 'daily') return '每天'
  if (row.repeat === 'weekly') {
    const map = { 0: '日', 1: '一', 2: '二', 3: '三', 4: '四', 5: '五', 6: '六' }
    const ws = [...(row.weekdays || [])].sort().map(d => '周' + map[d]).join(' ')
    return ws || '每周（未选）'
  }
  return row.repeat
}

function onSelectionChange(rows) {
  selected.value = rows.map(r => r.id)
}
function clearSelection() {
  tableRef.value && tableRef.value.clearSelection()
}

function openEditor(row) {
  form.timeList = []
  if (row) {
    form.id = row.id
    form.title = row.title
    form.note = row.note
    form.repeat = row.repeat
    form.enabled = row.enabled
    form.dateDate = row.date || ''
    form.weekdays = [...(row.weekdays || [1, 2, 3, 4, 5])]
    form.musicPath = row.musicPath || ''
    const [h, m] = (row.time || '08:00').split(':').map(Number)
    form.timeDate = new Date(2020, 0, 1, h, m)
  } else {
    form.id = ''
    form.title = ''
    form.note = ''
    form.repeat = 'once'
    form.enabled = true
    form.dateDate = new Date().toISOString().slice(0, 10)
    form.weekdays = [1, 2, 3, 4, 5]
    form.timeDate = new Date(2020, 0, 1, 8, 0)
    form.musicPath = ''
  }
  editorVisible.value = true
}

function addTimeToBatch() {
  if (!form.timeDate) { ElMessage.warning('请先选择时间'); return }
  const t = fmtHM(form.timeDate)
  if (form.timeList.includes(t)) { ElMessage.info(t + ' 已在列表里'); return }
  form.timeList.push(t)
  form.timeList.sort()
}

async function saveEditor() {
  if (!form.timeDate) { ElMessage.warning('请选择时间'); return }
  if (form.repeat === 'once' && !form.dateDate) { ElMessage.warning('请选择日期'); return }
  if (form.repeat === 'weekly' && !form.weekdays.length) { ElMessage.warning('请选择星期'); return }
  // 编辑模式或未攒列表 → 单个；新建且攒了多个 → 批量创建
  const times = (!form.id && form.timeList.length > 1) ? [...form.timeList] : [fmtHM(form.timeDate)]
  let n = 0
  for (const t of times) {
    await SaveAlarm({
      id: times.length === 1 ? form.id : '',
      title: (form.title || '').replace('{time}', t).replace('{date}', form.dateDate || ''),
      note: form.note,
      repeat: form.repeat,
      enabled: form.enabled,
      date: form.repeat === 'once' ? form.dateDate : '',
      time: t,
      weekdays: form.repeat === 'weekly' ? [...form.weekdays] : [],
      musicPath: form.musicPath || '',
    })
    n++
  }
  editorVisible.value = false
  ElMessage.success(n > 1 ? `已创建 ${n} 个闹钟` : '已保存')
  refresh()
}

async function pickAlarmMusic() {
  const p = await ChooseMusic()
  if (p) form.musicPath = p
}

async function toggleOne(row, v) {
  await SetAlarmsEnabled([row.id], !!v)
  refresh()
}

async function bulkEnable(enabled) {
  await SetAlarmsEnabled(selected.value, enabled)
  ElMessage.success(enabled ? '已批量启用' : '已批量停用')
  clearSelection()
  refresh()
}

async function bulkDelete() {
  await ElMessageBox.confirm(`确定删除选中的 ${selected.value.length} 个闹钟吗？`, '批量删除', { type: 'warning' })
  await DeleteAlarms(selected.value)
  ElMessage.success('已删除')
  clearSelection()
  refresh()
}

async function delOne(row) {
  await ElMessageBox.confirm(`确定删除「${row.title}」(${row.time}) 吗？`, '删除', { type: 'warning' })
  await DeleteAlarms([row.id])
  refresh()
}

function openBatchGen() {
  gen.title = ''
  gen.note = ''
  gen.repeat = 'once'
  gen.dateRange = null
  gen.weekdays = [1, 2, 3, 4, 5]
  gen.timeMode = 'list'
  gen.timeListText = ''
  genVisible.value = true
}

async function doBatchGen() {
  const req = {
    title: gen.title,
    note: gen.note,
    repeat: gen.repeat,
    weekdays: gen.weekdays,
    timeList: gen.timeMode === 'list' ? parseTimeList(gen.timeListText) : [],
    rangeStart: gen.timeMode === 'range' ? fmtHM(gen.rangeStartD) : '',
    rangeEnd: gen.timeMode === 'range' ? fmtHM(gen.rangeEndD) : '',
    intervalMin: gen.intervalMin || 0,
    startDate: gen.repeat === 'once' && gen.dateRange ? gen.dateRange[0] : '',
    endDate: gen.repeat === 'once' && gen.dateRange && gen.dateRange.length === 2 ? gen.dateRange[1] : gen.dateRange ? gen.dateRange[0] : '',
  }
  if (!req.timeList.length && !req.rangeStart) { ElMessage.warning('请填写时间'); return }
  if (req.repeat === 'once' && !req.startDate) { ElMessage.warning('请选择日期'); return }
  if (req.repeat === 'weekly' && !req.weekdays.length) { ElMessage.warning('请选择星期'); return }
  genLoading.value = true
  try {
    const created = await BatchGenerate(req)
    ElMessage.success(`已生成 ${created.length} 个闹钟`)
    genVisible.value = false
    refresh()
  } catch (e) {
    ElMessage.error(String(e))
  } finally {
    genLoading.value = false
  }
}

async function openSettings() {
  const s = await GetSettings()
  settings.theme = s.theme || 'light'
  settings.musicPath = s.musicPath || ''
  settings.volume = typeof s.volume === 'number' ? s.volume : 0.8
  settings.alertBg = s.alertBg || ''
  volumePct.value = Math.round(settings.volume * 100)
  autoStart.value = await GetAutoStart().catch(() => false)
  settingsVisible.value = true
}

async function toggleAutoStart(v) {
  try {
    await SetAutoStart(!!v)
    autoStart.value = !!v
    ElMessage.success(v ? '已开启开机启动' : '已取消开机启动')
  } catch (e) {
    ElMessage.error('设置失败：' + e)
  }
}

async function pickMusic() {
  const p = await ChooseMusic()
  if (p) settings.musicPath = p
}

async function pickAlertBg() {
  const p = await ChooseAlertBg()
  if (p) settings.alertBg = p
}

async function saveSettings() {
  settings.volume = volumePct.value / 100
  await SaveSettings({ theme: settings.theme, musicPath: settings.musicPath, volume: settings.volume, alertBg: settings.alertBg })
  settingsVisible.value = false
  ElMessage.success('已保存')
}

// 关闭任一弹窗时停掉试听，避免音乐在后台一直响
watch([editorVisible, settingsVisible], ([a, b]) => {
  if (!a && !b) stopPreviewIfPlaying()
})

function testAlert() {
  stopPreviewIfPlaying() // 先停试听，避免两个声音同时响
  TestAlert()
  settingsVisible.value = false
  ElMessage.info('已弹出测试提醒')
}

async function confirmQuit() {
  await ElMessageBox.confirm('确定退出定时闹钟吗？退出后将不再提醒。', '退出程序', {
    type: 'warning',
    confirmButtonText: '退出',
    cancelButtonText: '先不退',
  })
  QuitApp()
}
</script>

<style scoped>
.page {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--bg);
}

/* ---- 毛玻璃导航栏 ---- */
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 24px;
  background: var(--panel);
  backdrop-filter: blur(24px);
  --wails-draggable: drag;
  -webkit-backdrop-filter: blur(24px);
  border-bottom: 1px solid var(--border);
}
.brand { display: flex; align-items: center; gap: 12px; }
.brand-icon {
  width: 44px; height: 44px;
  display: flex; align-items: center; justify-content: center;
  background: var(--accent);
  border-radius: var(--r-md);
  color: #fff;
  box-shadow: var(--shadow);
}
.svg-ic { width: 20px; height: 20px; display: block; }
.icon-btn .svg-ic { width: 18px; height: 18px; }
.brand-title { margin: 0; font-size: 20px; font-weight: 700; letter-spacing: 0.5px; color: var(--ink); }
.brand-sub { font-size: var(--fs-xs); color: var(--ink-2); margin-top: 2px; }

.header-actions { display: flex; align-items: center; gap: 10px; --wails-draggable: no-drag; }
.icon-btn {
  width: 38px; height: 38px;
  border: none; border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent);
  font-size: 17px;
  cursor: pointer;
  transition: transform 0.15s, background 0.15s;
}
.icon-btn:hover { transform: scale(1.08); }
.icon-btn.danger { background: rgba(255, 59, 48, 0.12); color: var(--danger); }
.primary-btn {
  height: 38px; padding: 0 18px;
  border: none; border-radius: 19px;
  background: var(--accent); color: #fff;
  font-size: var(--fs-md); font-weight: 600;
  cursor: pointer;
  transition: transform 0.15s, filter 0.15s;
}
.primary-btn:hover { filter: brightness(1.1); transform: scale(1.03); }
.primary-btn:active { transform: scale(0.97); }

/* ---- 批量操作条 ---- */
.bulk-bar {
  display: flex; align-items: center; gap: 8px;
  padding: 10px 24px;
  background: var(--panel);
  backdrop-filter: blur(20px);
  border-bottom: 1px solid var(--border);
}
.bulk-tip { font-size: var(--fs-sm); color: var(--accent); font-weight: 600; margin-right: 6px; }
.pill-btn {
  height: 30px; padding: 0 16px;
  border: none; border-radius: 15px;
  font-size: var(--fs-sm); font-weight: 500;
  cursor: pointer;
  transition: filter 0.15s, transform 0.1s;
}
.pill-btn:hover { filter: brightness(1.08); }
.pill-btn:active { transform: scale(0.96); }
.pill-btn.green { background: var(--success); color: #fff; }
.pill-btn.orange { background: var(--warning); color: #fff; }
.pill-btn.red { background: var(--danger); color: #fff; }
.pill-btn.ghost { background: var(--accent-soft); color: var(--accent); }

/* ---- 列表 ---- */
.list-wrap { flex: 1; padding: 16px 24px 20px; min-height: 0; display: flex; flex-direction: column; }

/* 搜索/筛选工具条 */
.list-toolbar {
  display: flex; align-items: center; gap: 12px;
  margin-bottom: 12px; flex: none;
}
.search-input {
  flex: 1; max-width: 320px; height: 34px;
  padding: 0 14px;
  font-size: var(--fs-sm);
  color: var(--ink);
  background: var(--panel-solid);
  border: 1px solid var(--border);
  border-radius: 999px;
  outline: none;
  transition: border-color 0.15s, box-shadow 0.15s;
}
.search-input:focus { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft, rgba(192, 82, 74, 0.15)); }
.seg {
  display: flex; background: var(--panel-solid);
  border: 1px solid var(--border); border-radius: 999px; padding: 2px;
}
.seg-item {
  padding: 5px 14px; font-size: var(--fs-xs);
  color: var(--ink-2); background: transparent;
  border: none; border-radius: 999px; cursor: pointer;
  transition: background 0.15s, color 0.15s;
}
.seg-item.active { background: var(--accent); color: #fff; }
.count-hint { margin-left: auto; font-size: var(--fs-xs); color: var(--ink-2); }
.pill-playing { background: var(--accent) !important; color: #fff !important; border-color: var(--accent) !important; }

.table-card {
  flex: 1;
  min-height: 0;
  background: var(--panel-solid);
  border-radius: var(--r-lg);
  box-shadow: var(--shadow);
  overflow: hidden;
}
.time-text {
  font-size: 20px; font-weight: 700;
  color: var(--accent);
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.5px;
}
.note-text { color: var(--ink-2); font-size: var(--fs-sm); }
.repeat-tag {
  font-size: var(--fs-xs);
  color: var(--accent);
  background: var(--accent-soft);
  padding: 3px 10px;
  border-radius: 10px;
}
.link-btn {
  border: none; background: none;
  color: var(--accent); font-size: var(--fs-sm);
  cursor: pointer; padding: 4px 8px; border-radius: var(--r-sm);
}
.link-btn:hover { background: var(--accent-soft); }
.link-btn.red { color: var(--danger); }
.link-btn.red:hover { background: rgba(255, 59, 48, 0.1); }

/* ---- 设置面板：iOS 分组列表 ---- */
.settings-group { margin-bottom: 18px; }
.group-title {
  font-size: var(--fs-xs); color: var(--ink-2);
  text-transform: uppercase; letter-spacing: 1px;
  margin: 0 4px 8px;
}
.row-card {
  display: flex; align-items: center; justify-content: space-between;
  padding: 12px 16px;
  background: var(--panel-solid);
  border-bottom: 1px solid var(--border);
}
.settings-group .row-card:first-of-type { border-radius: var(--r-md) var(--r-md) 0 0; }
.settings-group .row-card:last-of-type { border-radius: 0 0 var(--r-md) var(--r-md); border-bottom: none; }
.settings-group .row-card:only-of-type { border-radius: var(--r-md); border-bottom: none; }
.row-label { font-size: var(--fs-md); color: var(--ink); }
.row-note { font-size: var(--fs-xs); color: var(--ink-2); }

.skin-row { display: flex; gap: 10px; }
.skin-dot {
  width: 34px; height: 34px;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
  display: flex; align-items: center; justify-content: center;
  transition: transform 0.15s, border-color 0.15s;
}
.skin-dot:hover { transform: scale(1.12); }
.skin-dot.active { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }
.skin-check { color: #fff; font-size: 14px; font-weight: 700; text-shadow: 0 1px 3px rgba(0,0,0,0.4); }

.music-row { display: flex; align-items: center; gap: 8px; }
.music-block { display: flex; flex-direction: column; gap: 8px; width: 100%; }
.tone-row { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.tone-btn { min-width: 56px; }
.tone-btn.tone-active {
  background: var(--accent); color: #fff; border-color: var(--accent);
}
.music-path {
  max-width: 180px; font-size: var(--fs-xs); color: var(--ink-2);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.vol-row { display: flex; align-items: center; }
.vol-text { margin-left: 10px; color: var(--ink-2); font-size: var(--fs-sm); width: 40px; }

.gen-preview { text-align: right; color: var(--ink-2); font-size: var(--fs-sm); padding: 4px 8px; }
.time-multi { display: flex; align-items: center; gap: 8px; width: 100%; }
.time-chips {
  display: flex; flex-wrap: wrap; align-items: center; gap: 6px;
  margin-top: 10px; width: 100%;
}
.chip {
  display: inline-flex; align-items: center; gap: 4px;
  padding: 4px 10px;
  background: var(--accent-soft);
  color: var(--accent);
  border-radius: 12px;
  font-size: var(--fs-sm);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.chip-x { cursor: pointer; color: var(--ink-2); font-size: 13px; line-height: 1; }
.chip-x:hover { color: var(--danger); }
.chip-clear { cursor: pointer; color: var(--danger); font-size: var(--fs-xs); }
.chip-hint { color: var(--ink-2); font-size: var(--fs-xs); margin-left: auto; }
.range-row { display: flex; align-items: center; }
.range-sep { margin: 0 8px; color: var(--ink-2); }
.range-label { margin-right: 8px; color: var(--ink-2); }

.fade-enter-active, .fade-leave-active { transition: opacity 0.2s; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
