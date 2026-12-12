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
        <button class="icon-btn no-drag" title="下一个假期" @click="openHolidays">
          <!-- 日历 SVG -->
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
               stroke-linecap="round" stroke-linejoin="round" class="svg-ic">
            <rect x="3" y="5" width="18" height="16" rx="2.5"/>
            <line x1="8" y1="3" x2="8" y2="7"/>
            <line x1="16" y1="3" x2="16" y2="7"/>
            <line x1="3" y1="10" x2="21" y2="10"/>
            <path d="M9.5 15.5l2 2 3.5-3.5"/>
          </svg>
        </button>
        <button class="icon-btn no-drag" title="备忘录" @click="openMemo">
          <!-- 记事本 SVG -->
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
               stroke-linecap="round" stroke-linejoin="round" class="svg-ic">
            <rect x="4" y="3" width="16" height="18" rx="2.5"/>
            <line x1="8" y1="3" x2="8" y2="21"/>
            <line x1="12" y1="8" x2="17" y2="8"/>
            <line x1="12" y1="12" x2="17" y2="12"/>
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
              class="skin-dot" :class="{ active: settings.theme === t.key && !settings.accentColor }"
              :style="{ background: t.swatch }"
              :title="t.name"
              @click="applyTheme(t.key)"
            >
              <span v-if="settings.theme === t.key && !settings.accentColor" class="skin-check">✓</span>
            </button>
            <el-tooltip content="自定义主题色（清空 = 恢复皮肤默认）" placement="top">
              <el-color-picker
                v-model="settings.accentColor"
                class="accent-picker"
                :predefine="accentPresets"
                @change="onAccentPick"
              />
            </el-tooltip>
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

    <!-- 放假安排（月历） -->
    <el-dialog v-model="holidayVisible" width="620px" destroy-on-close>
      <template #header>
        <span class="holiday-dialog-title">放假安排 · 点日期可加闹钟</span>
      </template>
      <div class="cal-toolbar">
        <div class="seg">
          <button v-for="y in holidayYears" :key="y" class="seg-item"
            :class="{ active: calY === y }" @click="switchCalYear(y)">{{ y }}</button>
        </div>
        <div class="cal-nav">
          <button class="cal-nav-btn" title="上个月" @click="calStep(-1)">‹</button>
          <span class="cal-ym">{{ calY }} 年 {{ calM }} 月</span>
          <button class="cal-nav-btn" title="下个月" @click="calStep(1)">›</button>
        </div>
      </div>
      <div class="cal-next" v-if="nextHolidayBanner">
        <span class="cal-next-label">下一个假期</span>
        <b>{{ nextHolidayBanner.name }}</b>
        <span class="cal-next-date">{{ holidayRange(nextHolidayBanner) }} · 共 {{ nextHolidayBanner.days }} 天</span>
        <span class="cal-next-count" v-if="nextHolidayBanner.status === 'upcoming'">还有 {{ nextHolidayBanner.daysUntil }} 天</span>
        <span class="cal-next-count live" v-else-if="nextHolidayBanner.status === 'active'">假期中</span>
      </div>
      <div class="cal-grid">
        <div class="cal-wk" v-for="w in weekHeads" :key="w" :class="{ red: w === '六' || w === '日' }">{{ w }}</div>
        <div v-for="(cell, i) in calCells" :key="i" class="cal-cell" :class="cellClass(cell)"
             :title="cell.inMonth && cell.holName ? cell.holName : (cell.inMonth && cell.workName ? '调休上班（' + cell.workName + '）' : '')"
             @click="cellClick(cell)">
          <span class="cal-badge xiu" v-if="cell.holName">休</span>
          <span class="cal-badge ban" v-else-if="cell.workName">班</span>
          <div class="cal-day">{{ cell.d }}</div>
          <div class="cal-lunar">{{ cell.sub }}</div>
          <span class="cal-dot" v-if="cell.hasAlarm"></span>
        </div>
      </div>
      <div class="cal-legend">
        <span class="lg"><i class="lg-xiu">休</i>法定假期</span>
        <span class="lg"><i class="lg-ban">班</i>调休上班</span>
        <span class="lg"><i class="lg-dot"></i>有闹钟（点日期可管理）</span>
        <span class="lg"><i class="lg-today"></i>今天</span>
      </div>
    </el-dialog>

    <!-- 当天闹钟清单（点日历上有闹钟的日期弹出） -->
    <el-dialog v-model="dayDetailVisible" width="440px" append-to-body destroy-on-close>
      <template #header>
        <span class="holiday-dialog-title">{{ dayDetailKey }} · 当天闹钟</span>
      </template>
      <div class="day-detail-list">
        <div v-for="a in dayDetailAlarms" :key="a.id" class="day-detail-item" :class="{ off: !a.enabled }">
          <div class="dd-main">
            <div class="dd-title">{{ a.title || '未命名闹钟' }}</div>
            <div class="dd-meta">
              <b>{{ a.time }}</b>
              <span class="dd-badge">{{ a.repeat === 'once' ? '一次' : a.repeat === 'weekly' ? '每周' : '每天' }}</span>
              <span v-if="!a.enabled" class="dd-off-tag">已停用</span>
            </div>
          </div>
          <div class="dd-actions">
            <el-switch :model-value="a.enabled" size="small" @change="v => toggleDayAlarm(a, v)" />
            <button class="dd-btn" title="编辑" @click="editDayAlarm(a)">✎</button>
            <button class="dd-btn red" title="删除" @click="removeDayAlarm(a)">✕</button>
          </div>
        </div>
        <div v-if="!dayDetailAlarms.length" class="holiday-empty">这天没有闹钟</div>
      </div>
      <template #footer>
        <el-button round @click="dayDetailVisible = false">关闭</el-button>
        <el-button round type="primary" @click="addAlarmOnDay">＋ 添加这一天</el-button>
      </template>
    </el-dialog>

    <!-- 备忘录 -->
    <el-dialog v-model="memoVisible" width="840px" top="6vh" destroy-on-close>
      <template #header>
        <span class="memo-dialog-title">备忘录</span>
      </template>
      <div class="memo-wrap">
        <aside class="memo-side">
          <div class="memo-side-top">
            <input v-model="memoSearch" class="memo-search" type="text" placeholder="🔍 搜索备忘…" />
            <button class="memo-add" title="新建备忘" @click="newMemo">＋</button>
          </div>
          <div class="memo-list">
            <div v-for="n in filteredMemos" :key="n.id" class="memo-item"
                 :class="{ active: currentMemo.id === n.id }" @click="openMemoItem(n)">
              <div class="memo-item-title">{{ memoTitle(n) }}</div>
              <div class="memo-item-time">{{ fmtMemoTime(n.updatedAt) }}</div>
            </div>
            <div v-if="!filteredMemos.length" class="memo-list-empty">
              {{ memos.length ? '没有匹配的备忘' : '还没有备忘，随手记一条吧' }}
            </div>
          </div>
          <div class="memo-count" v-if="memos.length">
            {{ memoSearch.trim() ? `匹配 ${filteredMemos.length} / 共 ${memos.length} 条` : `共 ${memos.length} 条` }}
          </div>
        </aside>
        <section class="memo-main">
          <textarea
            v-model="currentMemo.content"
            class="memo-editor"
            placeholder="随手记点什么…（停止输入自动保存）"
            @input="scheduleMemoSave"
          ></textarea>
          <div class="memo-foot">
            <span class="memo-hint">{{ memoHint }}</span>
            <button class="pill-btn red" v-if="currentMemo.id" @click="delCurrentMemo">删除</button>
          </div>
        </section>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch, nextTick } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  GetAlarms, SaveAlarm, SetAlarmsEnabled, DeleteAlarms,
  BatchGenerate, GetSettings, SaveSettings, ChooseMusic, ChooseAlertBg, TestAlert,
  GetAutoStart, SetAutoStart, QuitApp, PreviewMusic, StopPreview,
  GetHolidayYears, GetHolidays, GetHolidayCalendar, GetNotes, SaveNote, DeleteNote,
} from '../wailsjs/go/main/App'
import cal, { solarToLunar } from './lunar'
import { EventsOn, WindowMinimise } from '../wailsjs/runtime/runtime'

// ---------- 放假安排（月历） ----------
const holidayVisible = ref(false)
const holidayYears = ref([])
const holidayList = ref([])
const nextHolidayBanner = ref(null)
const calY = ref(new Date().getFullYear())
const calM = ref(new Date().getMonth() + 1)
const calMarks = reactive({ year: 0, holidays: {}, workdays: {} })
const weekHeads = ['一', '二', '三', '四', '五', '六', '日']

// 节日表：公历节日直接按月-日；农历节日按农历月-日（清明等本身是节气，getTerm 会给出）
const solarFest = { '1-1': '元旦', '2-14': '情人节', '5-1': '劳动节', '6-1': '儿童节', '10-1': '国庆节', '12-25': '圣诞节' }
const lunarFest = { '1-1': '春节', '1-15': '元宵节', '5-5': '端午节', '7-7': '七夕节', '8-15': '中秋节', '9-9': '重阳节' }

function todayKeyStr() {
  const t = new Date()
  return `${t.getFullYear()}-${String(t.getMonth() + 1).padStart(2, '0')}-${String(t.getDate()).padStart(2, '0')}`
}

// 该格日历数据：42 格（6 行），周一开头；跨月日期灰显
const calCells = computed(() => {
  const today = todayKeyStr()
  const first = new Date(calY.value, calM.value - 1, 1)
  const offset = (first.getDay() + 6) % 7 // 周一为第一列
  const start = new Date(calY.value, calM.value - 1, 1 - offset)
  const cells = []
  for (let i = 0; i < 42; i++) {
    const d = new Date(start.getFullYear(), start.getMonth(), start.getDate() + i)
    const y = d.getFullYear(), m = d.getMonth() + 1, day = d.getDate()
    const key = `${y}-${String(m).padStart(2, '0')}-${String(day).padStart(2, '0')}`
    const inMonth = m === calM.value && y === calY.value
    const lu = solarToLunar(y, m, day)
    let sub = lu.IDayCn
    let fest = false // 节气/节日：文字用主题色突出
    if (lu.isTerm && lu.Term) { sub = lu.Term; fest = true }
    if (!lu.isLeap) {
      const lf = lunarFest[`${lu.lMonth}-${lu.lDay}`]
      if (lf) { sub = lf; fest = true }
      // 除夕 = 农历腊月最后一天
      else if (lu.lMonth === 12 && lu.lDay === cal.monthDays(lu.lYear, 12)) { sub = '除夕'; fest = true }
    }
    const sf = solarFest[`${m}-${day}`]
    if (sf) { sub = sf; fest = true }
    // 闹钟点：一次性（按日期）与每周（按星期）；每天的不画（糊满一屏）
    let hasAlarm = false
    if (inMonth) {
      for (const a of alarms.value) {
        if (!a.enabled) continue
        if (a.repeat === 'once' && a.date === key) { hasAlarm = true; break }
        if (a.repeat === 'weekly' && (a.weekdays || []).includes(d.getDay())) { hasAlarm = true; break }
      }
    }
    cells.push({
      y, m, d: day, key, inMonth, sub, fest,
      holName: calMarks.holidays[key] || '',
      workName: calMarks.workdays[key] || '',
      isToday: key === today,
      weekend: d.getDay() === 0 || d.getDay() === 6,
      hasAlarm,
    })
  }
  return cells
})

function cellClass(cell) {
  return {
    out: !cell.inMonth,
    weekend: cell.weekend && cell.inMonth,
    'is-today': cell.isToday,
    'is-hol': !!cell.holName,
    'is-work': !!cell.workName && !cell.holName,
    'sub-fest': cell.fest && cell.inMonth,
  }
}

// 某日期当天会生效的闹钟（含停用的，便于一键关闭/查看）
function alarmsOnDate(key) {
  const [, m, d] = key.split('-').map(Number)
  const dt = new Date(Number(key.slice(0, 4)), m - 1, d)
  const realDow = dt.getDay()
  return alarms.value.filter(a =>
    (a.repeat === 'once' && a.date === key) ||
    (a.repeat === 'weekly' && (a.weekdays || []).includes(realDow)) ||
    a.repeat === 'daily'
  )
}

// 当天闹钟清单（点带闹钟点的日期弹出）
const dayDetailVisible = ref(false)
const dayDetailKey = ref('')
const dayDetailAlarms = computed(() => alarmsOnDate(dayDetailKey.value))

function openDayDetail(cell) {
  dayDetailKey.value = cell.key
  dayDetailVisible.value = true
}

async function toggleDayAlarm(a, v) {
  await SetAlarmsEnabled([a.id], !!v)
  refresh()
}

async function removeDayAlarm(a) {
  try {
    await ElMessageBox.confirm(`删除闹钟「${a.title || a.time}」？`, '删除', { type: 'warning' })
  } catch (e) { return }
  await DeleteAlarms([a.id])
  refresh()
  ElMessage.success('已删除')
}

function editDayAlarm(a) {
  dayDetailVisible.value = false
  holidayVisible.value = false
  openEditor(a)
}

function addAlarmOnDay() {
  const key = dayDetailKey.value
  dayDetailVisible.value = false
  holidayVisible.value = false
  openEditor(null)
  form.repeat = 'once'
  form.dateDate = key
}

function cellClick(cell) {
  if (!cell.inMonth) return
  // 有闹钟的日期：先看当天清单（可一键关闭），空日期直接进新建
  if (alarmsOnDate(cell.key).length) {
    openDayDetail(cell)
    return
  }
  holidayVisible.value = false
  openEditor(null)
  form.repeat = 'once'
  form.dateDate = cell.key
}

// 当前月有官方数据年份的休/班标记；没有就跳过（如 2028 年未发布）
async function ensureCalMarks() {
  if (!holidayYears.value.includes(calY.value) || calMarks.year === calY.value) return
  try {
    const c = await GetHolidayCalendar(calY.value)
    calMarks.year = calY.value
    calMarks.holidays = c.holidays || {}
    calMarks.workdays = c.workdays || {}
  } catch (e) { /* 标记缺失不影响日历本体 */ }
}

function calStep(dir) {
  let y = calY.value, m = calM.value + dir
  if (m > 12) { m = 1; y++ }
  if (m < 1) { m = 12; y-- }
  calY.value = y
  calM.value = m
  ensureCalMarks()
}

function switchCalYear(y) {
  if (calY.value === y) return
  calY.value = y
  // 跳到该年有假期的第一个月（有数据的话）
  const list = holidayList.value.length && holidayList.value.some(h => h.start.startsWith(String(y)))
    ? holidayList.value
    : null
  if (list) {
    const nx = list.find(h => h.status !== 'past') || list[0]
    if (nx) calM.value = Number(nx.start.slice(5, 7))
  }
  ensureCalMarks()
}

async function openHolidays() {
  holidayVisible.value = true
  try {
    holidayYears.value = await GetHolidayYears()
    // 默认停在当前年月（不跳到假期月）；下一个假期信息只在顶部横幅提示
    const t = new Date()
    calY.value = t.getFullYear()
    calM.value = t.getMonth() + 1
    const sorted = [...holidayYears.value].sort((a, b) => a - b)
    let found = null
    for (const y of sorted) {
      const list = await GetHolidays(y)
      const nx = list.find(h => h.status !== 'past')
      if (nx) { found = nx; holidayList.value = list; break }
    }
    nextHolidayBanner.value = found
    await ensureCalMarks()
  } catch (e) {
    ElMessage.error('加载放假安排失败：' + e)
  }
}

// "1.1 - 1.3" 格式日期范围
function holidayRange(h) {
  const fmt = s => {
    const [, m, d] = s.split('-')
    return `${parseInt(m)}.${parseInt(d)}`
  }
  return h.start === h.end ? fmt(h.start) : `${fmt(h.start)} - ${fmt(h.end)}`
}

// ---------- 备忘录 ----------
const memoVisible = ref(false)
const memos = ref([])
const memoSearch = ref('')
const currentMemo = reactive({ id: '', content: '', createdAt: '', updatedAt: '' })
const memoHint = ref('')
let memoSaveTimer = null

const filteredMemos = computed(() => {
  const kw = memoSearch.value.trim().toLowerCase()
  if (!kw) return memos.value
  return memos.value.filter(n => (n.content || '').toLowerCase().includes(kw))
})

// 标题 = 内容首行（截 24 字）
function memoTitle(n) {
  const first = (n.content || '').split('\n')[0].trim()
  if (!first) return '(无标题)'
  return first.length > 24 ? first.slice(0, 24) + '…' : first
}

function fmtMemoTime(s) {
  if (!s) return ''
  // "2026-12-12 13:52:09" → "12-12 13:52"
  const m = s.match(/^\d{4}-(\d{2}-\d{2}) (\d{2}:\d{2})/)
  return m ? `${m[1]} ${m[2]}` : s
}

async function openMemo() {
  memoVisible.value = true
  await loadMemos()
  // 默认选中最近编辑的一条（没有则进入空白新建态）
  if (memos.value.length) openMemoItem(memos.value[0])
  else resetCurrentMemo()
}

async function loadMemos() {
  memos.value = (await GetNotes()) || []
}

function resetCurrentMemo() {
  currentMemo.id = ''
  currentMemo.content = ''
  currentMemo.createdAt = ''
  currentMemo.updatedAt = ''
  memoHint.value = ''
}

function openMemoItem(n) {
  flushMemoSave() // 切换前把未落盘的编辑保存掉
  currentMemo.id = n.id
  currentMemo.content = n.content
  currentMemo.createdAt = n.createdAt
  currentMemo.updatedAt = n.updatedAt
  memoHint.value = ''
}

function newMemo() {
  flushMemoSave()
  resetCurrentMemo()
  // 新建时清掉搜索过滤：新备忘还没有内容，必然不匹配关键词，不清就会被"藏"起来
  memoSearch.value = ''
}

// 停止输入 600ms 自动保存；空内容不落库（避免产生一堆空备忘）
function scheduleMemoSave() {
  memoHint.value = '编辑中…'
  clearTimeout(memoSaveTimer)
  memoSaveTimer = setTimeout(saveCurrentMemo, 600)
}

async function saveCurrentMemo() {
  clearTimeout(memoSaveTimer)
  if (!currentMemo.content.trim()) return
  try {
    const saved = await SaveNote({ id: currentMemo.id, content: currentMemo.content })
    currentMemo.id = saved.id
    currentMemo.createdAt = saved.createdAt
    currentMemo.updatedAt = saved.updatedAt
    await loadMemos()
    memoHint.value = '已自动保存 ' + (saved.updatedAt || '').slice(11, 19)
  } catch (e) {
    memoHint.value = '保存失败：' + e
  }
}

function flushMemoSave() {
  if (memoHint.value === '编辑中…') saveCurrentMemo()
}

async function delCurrentMemo() {
  if (!currentMemo.id) return
  try {
    await ElMessageBox.confirm('确定删除这条备忘吗？', '删除', { type: 'warning' })
  } catch (e) { return }
  await DeleteNote(currentMemo.id)
  resetCurrentMemo()
  await loadMemos()
  ElMessage.success('已删除')
}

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
const settings = reactive({ theme: 'light', musicPath: '', volume: 0.8, alertBg: '', accentColor: '' })

// ---------- 自定义主题色 ----------
const accentPresets = [
  '#007aff', '#00c7be', '#34c759', '#ff9500', '#ff3b30',
  '#ff2d55', '#af52de', '#5e5ce6', '#8e8e93',
]

function hexToRgba(hex, a) {
  let m = (hex || '').replace('#', '')
  if (m.length === 3) m = m.split('').map(c => c + c).join('')
  const n = parseInt(m, 16)
  if (isNaN(n)) return 'transparent'
  return `rgba(${(n >> 16) & 255}, ${(n >> 8) & 255}, ${n & 255}, ${a})`
}

// 把自定义主题色注入 CSS 变量（内联样式优先级高于皮肤变量集；空=恢复皮肤默认）
function applyAccent(color) {
  const root = document.documentElement
  if (color) {
    root.style.setProperty('--accent', color)
    root.style.setProperty('--accent-soft', hexToRgba(color, 0.14))
    root.style.setProperty('--el-color-primary', color)
  } else {
    root.style.removeProperty('--accent')
    root.style.removeProperty('--accent-soft')
    root.style.removeProperty('--el-color-primary')
  }
}

function onAccentPick(v) {
  settings.accentColor = v || ''
  applyAccent(settings.accentColor)
}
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
    settings.accentColor = s.accentColor || ''
    volumePct.value = Math.round(settings.volume * 100)
  } catch (e) { /* 用默认皮肤 */ }
  applyTheme(settings.theme)
  applyAccent(settings.accentColor)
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
  settings.accentColor = s.accentColor || ''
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
  await SaveSettings({ theme: settings.theme, musicPath: settings.musicPath, volume: settings.volume, alertBg: settings.alertBg, accentColor: settings.accentColor })
  applyAccent(settings.accentColor)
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
/* 自定义主题色颜色盘：与皮肤圆点同尺寸圆形 */
.skin-row :deep(.el-color-picker) { width: 34px; height: 34px; }
.skin-row :deep(.el-color-picker__trigger) {
  width: 34px; height: 34px;
  border-radius: 50%;
  border: 2px solid var(--border);
}
.skin-row :deep(.el-color-picker__color.is-null) { border-radius: 50%; }
.skin-row :deep(.el-color-picker__color-inner) { border-radius: 50%; }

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

/* ---- 放假安排（月历） ---- */
.holiday-dialog-title { font-size: var(--fs-lg); font-weight: 700; color: var(--ink); }
.cal-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.cal-nav { display: flex; align-items: center; gap: 10px; }
.cal-nav-btn {
  width: 30px; height: 30px;
  border: 1px solid var(--border);
  border-radius: 50%;
  background: var(--panel);
  color: var(--ink);
  font-size: 16px;
  line-height: 1;
  cursor: pointer;
  transition: background 0.15s;
}
.cal-nav-btn:hover { background: var(--accent-soft); }
.cal-ym { font-size: var(--fs-md); font-weight: 700; color: var(--ink); min-width: 96px; text-align: center; }
.cal-next {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 14px;
  margin-bottom: 12px;
  border-radius: var(--r-md);
  background: var(--accent-soft);
  font-size: var(--fs-sm);
  color: var(--ink);
}
.cal-next b { font-size: var(--fs-md); }
.cal-next-date { color: var(--ink-2); }
.cal-next-count {
  margin-left: auto;
  font-weight: 800;
  color: var(--accent);
}
.cal-next-count.live { color: var(--success); }
.cal-grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 4px;
}
.cal-wk {
  text-align: center;
  padding: 6px 0 8px;
  font-size: var(--fs-sm);
  font-weight: 600;
  color: var(--ink-2);
}
.cal-wk.red { color: var(--danger); }
.cal-cell {
  position: relative;
  min-height: 58px;
  padding: 7px 8px 6px;
  border-radius: var(--r-md);
  background: var(--panel);
  border: 1px solid transparent;
  cursor: pointer;
  transition: background 0.12s;
}
.cal-cell:hover { background: var(--accent-soft); }
.cal-cell.out { opacity: 0.38; cursor: default; }
.cal-cell.out:hover { background: var(--panel); }
.cal-day {
  font-size: var(--fs-md);
  font-weight: 700;
  color: var(--ink);
  line-height: 1.1;
}
.cal-cell.weekend .cal-day, .cal-cell.is-hol .cal-day { color: var(--danger); }
.cal-lunar {
  margin-top: 2px;
  font-size: var(--fs-xs);
  color: var(--ink-2);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* 节气/节日： accent 色突出 */
.cal-cell.sub-fest .cal-lunar { color: var(--accent); font-weight: 700; }
.cal-cell.is-hol { background: rgba(255, 59, 48, 0.06); }
.cal-cell.is-work { background: var(--bg-deep); }
.cal-badge {
  position: absolute;
  top: 4px; right: 4px;
  width: 16px; height: 16px;
  border-radius: 5px;
  font-size: 10px;
  font-weight: 700;
  line-height: 16px;
  text-align: center;
  color: #fff;
}
.cal-badge.xiu { background: var(--danger); }
.cal-badge.ban { background: #b6b9c2; }
.cal-cell.is-today {
  border-color: var(--accent);
  box-shadow: 0 0 0 1.5px var(--accent) inset;
}
.cal-dot {
  position: absolute;
  bottom: 5px; left: 50%;
  width: 5px; height: 5px;
  margin-left: -2.5px;
  border-radius: 50%;
  background: var(--accent);
}
.cal-legend {
  display: flex;
  gap: 18px;
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
  font-size: var(--fs-xs);
  color: var(--ink-2);
}
.cal-legend .lg { display: flex; align-items: center; gap: 5px; }
.cal-legend i { font-style: normal; display: inline-flex; align-items: center; justify-content: center; }
.cal-legend .lg-xiu {
  width: 15px; height: 15px;
  border-radius: 4px;
  background: var(--danger);
  color: #fff;
  font-size: 9px;
  font-weight: 700;
}
.cal-legend .lg-ban {
  width: 15px; height: 15px;
  border-radius: 4px;
  background: #b6b9c2;
  color: #fff;
  font-size: 9px;
  font-weight: 700;
}
.cal-legend .lg-dot {
  width: 6px; height: 6px;
  border-radius: 50%;
  background: var(--accent);
}
.cal-legend .lg-today {
  width: 14px; height: 14px;
  border-radius: 4px;
  box-shadow: 0 0 0 1.5px var(--accent) inset;
}

/* ---- 当天闹钟清单 ---- */
.day-detail-list { display: flex; flex-direction: column; gap: 10px; }
.day-detail-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 16px;
  border-radius: var(--r-md);
  background: var(--panel-2, var(--panel));
  border: 1px solid var(--border);
}
.day-detail-item.off { opacity: 0.55; }
.dd-title { font-size: var(--fs-md); font-weight: 700; color: var(--ink); }
.dd-meta { margin-top: 3px; display: flex; align-items: center; gap: 8px; font-size: var(--fs-sm); color: var(--ink-2); }
.dd-meta b { color: var(--accent); font-size: var(--fs-md); }
.dd-badge {
  font-size: var(--fs-xs);
  padding: 1px 8px;
  border-radius: 999px;
  background: var(--border);
  color: var(--ink-2);
}
.dd-off-tag { color: var(--danger); font-size: var(--fs-xs); }
.dd-actions { display: flex; align-items: center; gap: 8px; flex-shrink: 0; }
.dd-btn {
  width: 26px; height: 26px;
  border: none;
  border-radius: 7px;
  background: var(--border);
  color: var(--ink-2);
  cursor: pointer;
  font-size: 12px;
  line-height: 1;
}
.dd-btn:hover { background: var(--accent); color: #fff; }
.dd-btn.red:hover { background: var(--danger); }

/* ---- 备忘录 ---- */
.memo-dialog-title { font-size: var(--fs-lg); font-weight: 700; color: var(--ink); }
.memo-wrap {
  display: flex;
  gap: 0;
  height: 480px;
  border: 1px solid var(--border);
  border-radius: var(--r-lg);
  overflow: hidden;
}
.memo-side {
  width: 240px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  border-right: 1px solid var(--border);
  background: var(--bg-deep);
}
.memo-side-top {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px;
}
.memo-search {
  flex: 1;
  min-width: 0;
  height: 30px;
  padding: 0 10px;
  border: none;
  border-radius: var(--r-sm);
  background: var(--panel-solid);
  color: var(--ink);
  font-size: var(--fs-sm);
  outline: none;
}
.memo-add {
  width: 30px; height: 30px;
  flex-shrink: 0;
  border: none;
  border-radius: var(--r-sm);
  background: var(--accent);
  color: #fff;
  font-size: 18px;
  font-weight: 700;
  cursor: pointer;
  line-height: 1;
}
.memo-add:hover { filter: brightness(1.1); }
.memo-list { flex: 1; overflow-y: auto; padding: 0 8px 8px; }
.memo-item {
  padding: 10px 12px;
  border-radius: var(--r-md);
  cursor: pointer;
  transition: background 0.15s;
}
.memo-item:hover { background: var(--panel); }
.memo-item.active { background: var(--accent-soft); }
.memo-item-title {
  font-size: var(--fs-sm);
  font-weight: 600;
  color: var(--ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.memo-item.active .memo-item-title { color: var(--accent); }
.memo-item-time { margin-top: 3px; font-size: var(--fs-xs); color: var(--ink-2); }
.memo-list-empty {
  padding: 26px 10px;
  text-align: center;
  color: var(--ink-2);
  font-size: var(--fs-xs);
}
.memo-count {
  padding: 8px 14px 10px;
  font-size: var(--fs-xs);
  color: var(--ink-2);
  border-top: 1px solid var(--border);
}
.memo-main { flex: 1; display: flex; flex-direction: column; min-width: 0; background: var(--panel-solid); }
.memo-editor {
  flex: 1;
  border: none;
  outline: none;
  resize: none;
  padding: 18px 20px;
  background: transparent;
  color: var(--ink);
  font-size: var(--fs-md);
  line-height: 1.7;
  font-family: inherit;
}
.memo-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 14px;
  border-top: 1px solid var(--border);
}
.memo-hint { font-size: var(--fs-xs); color: var(--ink-2); }
</style>
