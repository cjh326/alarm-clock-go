<template>
  <div class="page">
    <!-- 顶部 -->
    <header class="header">
      <div class="brand">
        <span class="brand-mark">钟</span>
        <div>
          <h1 class="brand-title">定时闹钟GO</h1>
          <div class="brand-sub">批量管理 · 到点全屏提醒</div>
        </div>
      </div>
      <div class="header-actions">
        <el-button plain @click="openSettings">设 置</el-button>
        <el-button plain @click="openBatchGen">批量生成</el-button>
        <el-button type="primary" @click="openEditor()">＋ 新建闹钟</el-button>
      </div>
    </header>

    <!-- 批量操作条 -->
    <transition name="fade">
      <div v-if="selected.length" class="bulk-bar">
        <span class="bulk-tip">已选 {{ selected.length }} 项：</span>
        <el-button size="small" type="success" plain @click="bulkEnable(true)">批量启用</el-button>
        <el-button size="small" warning plain @click="bulkEnable(false)">批量停用</el-button>
        <el-button size="small" type="danger" plain @click="bulkDelete">批量删除</el-button>
        <el-button size="small" link @click="clearSelection">取消选择</el-button>
      </div>
    </transition>

    <!-- 列表 -->
    <main class="list-wrap">
      <el-table
        ref="tableRef"
        :data="alarms"
        height="100%"
        stripe
        @selection-change="onSelectionChange"
        empty-text="还没有闹钟，点右上角「新建闹钟」或「批量生成」"
      >
        <el-table-column type="selection" width="46" />
        <el-table-column label="时间" width="110">
          <template #default="{ row }">
            <span class="time-text">{{ row.time }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" min-width="160" show-overflow-tooltip />
        <el-table-column prop="note" label="备注" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="note-text">{{ row.note || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="重复" width="170">
          <template #default="{ row }">{{ repeatText(row) }}</template>
        </el-table-column>
        <el-table-column label="启用" width="90" align="center">
          <template #default="{ row }">
            <el-switch
              :model-value="row.enabled"
              @change="v => toggleOne(row, v)"
            />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140" align="center">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEditor(row)">编辑</el-button>
            <el-button link type="danger" @click="delOne(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </main>

    <!-- 编辑弹窗 -->
    <el-dialog v-model="editorVisible" :title="form.id ? '编辑闹钟' : '新建闹钟'" width="480px" destroy-on-close>
      <el-form :model="form" label-width="72px" label-position="left">
        <el-form-item label="时间" required>
          <el-time-picker v-model="form.timeDate" format="HH:mm" placeholder="选择时间" style="width: 100%" />
        </el-form-item>
        <el-form-item label="标题">
          <el-input v-model="form.title" placeholder="如：午休结束" maxlength="30" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.note" type="textarea" :rows="2" placeholder="全屏弹框会显示这段话" maxlength="100" />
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
        <el-button @click="editorVisible = false">取 消</el-button>
        <el-button type="primary" @click="saveEditor">保 存</el-button>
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
        <el-button @click="genVisible = false">取 消</el-button>
        <el-button type="primary" :loading="genLoading" @click="doBatchGen">生成</el-button>
      </template>
    </el-dialog>

    <!-- 设置弹窗 -->
    <el-dialog v-model="settingsVisible" title="设置" width="460px" destroy-on-close>
      <el-form label-width="86px" label-position="left">
        <el-form-item label="提醒音乐">
          <div class="music-row">
            <span class="music-path">{{ settings.musicPath || '内置默认提示音' }}</span>
            <el-button size="small" @click="pickMusic">选择文件</el-button>
            <el-button size="small" link type="danger" v-if="settings.musicPath" @click="settings.musicPath = ''">恢复默认</el-button>
          </div>
        </el-form-item>
        <el-form-item label="音量">
          <el-slider v-model="volumePct" :min="0" :max="100" style="width: 220px" />
          <span class="vol-text">{{ volumePct }}%</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="testAlert">试弹框</el-button>
        <el-button type="primary" @click="saveSettings">保 存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  GetAlarms, SaveAlarm, SetAlarmsEnabled, DeleteAlarms,
  BatchGenerate, GetSettings, SaveSettings, ChooseMusic, TestAlert,
} from '../wailsjs/go/main/App'
import { EventsOn } from '../wailsjs/runtime/runtime'

const weekdayOptions = [
  { value: 1, label: '一' }, { value: 2, label: '二' }, { value: 3, label: '三' },
  { value: 4, label: '四' }, { value: 5, label: '五' }, { value: 6, label: '六' },
  { value: 0, label: '日' },
]

const alarms = ref([])
const selected = ref([])
const tableRef = ref()
const editorVisible = ref(false)
const genVisible = ref(false)
const genLoading = ref(false)
const settingsVisible = ref(false)
const settings = reactive({ musicPath: '', volume: 0.8 })
const volumePct = ref(80)

const form = reactive({
  id: '', title: '', note: '', repeat: 'once', enabled: true,
  timeDate: new Date(2020, 0, 1, 8, 0), dateDate: '', weekdays: [1, 2, 3, 4, 5],
})

const gen = reactive({
  title: '', note: '', repeat: 'once', dateRange: null,
  weekdays: [1, 2, 3, 4, 5], timeMode: 'list',
  timeListText: '', rangeStartD: new Date(2020, 0, 1, 8, 0), rangeEndD: new Date(2020, 0, 1, 18, 0),
  intervalMin: 30,
})

const genCount = computed(() => {
  let n = 0
  const times = gen.timeMode === 'list'
    ? parseTimeList(gen.timeListText)
    : spreadRange(gen.rangeStartD, gen.rangeEndD, gen.intervalMin).length
  const dates = gen.repeat === 'once'
    ? (gen.dateRange && gen.dateRange.length === 2 ? daysBetween(gen.dateRange[0], gen.dateRange[1]) : 0)
    : 1
  n = times * Math.max(dates, gen.repeat === 'once' ? 0 : 1)
  return n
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

async function refresh() {
  alarms.value = await GetAlarms()
}

onMounted(async () => {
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
  if (row) {
    form.id = row.id
    form.title = row.title
    form.note = row.note
    form.repeat = row.repeat
    form.enabled = row.enabled
    form.dateDate = row.date || ''
    form.weekdays = [...(row.weekdays || [1, 2, 3, 4, 5])]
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
  }
  editorVisible.value = true
}

async function saveEditor() {
  if (!form.timeDate) { ElMessage.warning('请选择时间'); return }
  if (form.repeat === 'once' && !form.dateDate) { ElMessage.warning('请选择日期'); return }
  if (form.repeat === 'weekly' && !form.weekdays.length) { ElMessage.warning('请选择星期'); return }
  await SaveAlarm({
    id: form.id,
    title: form.title,
    note: form.note,
    repeat: form.repeat,
    enabled: form.enabled,
    date: form.repeat === 'once' ? form.dateDate : '',
    time: fmtHM(form.timeDate),
    weekdays: form.repeat === 'weekly' ? [...form.weekdays] : [],
  })
  editorVisible.value = false
  ElMessage.success('已保存')
  refresh()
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
  settings.musicPath = s.musicPath || ''
  settings.volume = typeof s.volume === 'number' ? s.volume : 0.8
  volumePct.value = Math.round(settings.volume * 100)
  settingsVisible.value = true
}

async function pickMusic() {
  const p = await ChooseMusic()
  if (p) settings.musicPath = p
}

async function saveSettings() {
  settings.volume = volumePct.value / 100
  await SaveSettings({ musicPath: settings.musicPath, volume: settings.volume })
  settingsVisible.value = false
  ElMessage.success('已保存')
}

function testAlert() {
  TestAlert()
  settingsVisible.value = false
  ElMessage.info('已弹出测试提醒')
}
</script>

<style scoped>
.page {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background:
    radial-gradient(1200px 400px at 110% -10%, rgba(166, 63, 54, 0.05), transparent),
    var(--c-bg);
}

.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18px 26px 14px;
  border-bottom: 1px solid var(--c-border);
  background: var(--c-panel);
}
.brand { display: flex; align-items: center; gap: 14px; }
.brand-mark {
  width: 46px; height: 46px;
  display: flex; align-items: center; justify-content: center;
  background: var(--c-cinnabar);
  color: #fff8ef;
  border-radius: 10px;
  font-size: var(--fs-xl);
  font-weight: 700;
  box-shadow: 0 4px 12px rgba(166, 63, 54, 0.3);
}
.brand-title {
  margin: 0; font-size: var(--fs-title); letter-spacing: 2px; color: var(--c-ink);
}
.brand-sub { font-size: var(--fs-xs); color: var(--c-ink-light); letter-spacing: 1px; }
.header-actions .el-button--primary { background: var(--c-cinnabar); border-color: var(--c-cinnabar); }
.header-actions .el-button--primary:hover { background: var(--c-cinnabar-hover); border-color: var(--c-cinnabar-hover); }

.bulk-bar {
  display: flex; align-items: center; gap: 6px;
  padding: 8px 26px;
  background: #fdf6ec;
  border-bottom: 1px solid var(--c-border);
}
.bulk-tip { font-size: var(--fs-sm); color: var(--c-gold); margin-right: 8px; }

.list-wrap { flex: 1; padding: 14px 26px 20px; min-height: 0; }
.time-text { font-size: var(--fs-lg); font-weight: 600; color: var(--c-cinnabar); font-variant-numeric: tabular-nums; }
.note-text { color: var(--c-ink-light); }

.gen-preview { text-align: right; color: var(--c-ink-light); font-size: var(--fs-sm); padding: 4px 8px; }
.range-row { display: flex; align-items: center; }
.range-sep { margin: 0 8px; color: var(--c-ink-light); }
.range-label { margin-right: 8px; color: var(--c-ink-light); }
.music-row { display: flex; align-items: center; gap: 8px; width: 100%; }
.music-path {
  flex: 1; font-size: var(--fs-xs); color: var(--c-ink-light);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}
.vol-text { margin-left: 10px; color: var(--c-ink-light); font-size: var(--fs-sm); }

.fade-enter-active, .fade-leave-active { transition: opacity 0.2s; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
