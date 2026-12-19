# 定时闹钟GO

一款基于 **Wails（Go + Vue 3）** 开发的 Windows 桌面定时闹钟工具：支持多闹钟、全屏提醒、倒数日、放假安排、农历月历、桌面倒计时挂件等。

> 官网：[比格网络 · 外贸网站建设](https://sz-xhg.com)
> 外贸网站建设 / 品牌官网设计 / 外贸独立站开发 / Google SEO 优化

---

## 功能特性

- **定时闹钟**：单次 / 每日 / 每周 / 工作日 / 自定义重复，支持批量生成、启停、删除
- **全屏提醒弹框**：独立进程的全屏提醒窗口，支持自定义图片 / 视频背景、主题配色、自动停止、稍后提醒（Snooze）
- **丰富铃声**：内置钢琴、水滴、鸟鸣、风铃、雨声、海浪、马林巴、八音盒等铃声，也支持选择本地音乐文件
- **倒数日**：重要日子天数统计与展示
- **桌面倒计时挂件**：独立小窗倒计时，常驻桌面
- **放假安排**：内置 2025–2027 年法定节假日与调休安排，自动高亮下一个假期并倒计时
- **农历 / 月历**：农历日期换算与月历视图
- **系统集成**：托盘图标、开机自启、全局热键、休眠唤醒支持、单实例保护
- **数据本地化**：规则与设置保存在本地，支持完整备份与恢复

## 技术栈

| 层 | 技术 |
| --- | --- |
| 桌面框架 | [Wails v2](https://wails.io/)（Go + WebView2） |
| 后端 | Go 1.26、energye/systray、faiface/beep |
| 前端 | Vue 3、Vite 5、Element Plus |
| 平台 | Windows |

## 构建

前置条件：Go 1.26+、Node.js 18+、[Wails CLI v2](https://wails.io/docs/gettingstarted/installation)

```bash
# 1. 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 2. 构建前端（frontend/dist 为 Go 内嵌资源，构建前需要先生成）
cd frontend
npm install
npm run build

# 3. 回到项目根目录构建应用（-s 表示跳过 Wails 的前端重建）
cd ..
wails build -s
```

产物位于 `build/bin/定时闹钟GO.exe`。运行数据默认保存在 `%AppData%\定时闹钟GO\data` 目录。

如需同时重建前端可直接执行 `wails build`。

## 目录结构

```
.
├── main.go               入口：主窗口 / 全屏提醒 / 桌面挂件三种启动模式
├── app.go                核心业务与 Wails 绑定方法
├── alarm.go              闹钟数据模型与持久化
├── scheduler.go          调度与触发
├── alert.go              全屏提醒弹框窗口
├── audio.go              铃声播放与预览
├── wake.go               休眠唤醒
├── countday.go / cdwidget.go  倒数日与桌面倒计时挂件
├── holidays.go           法定节假日数据与计算
├── notes.go / backup.go  便签与数据备份恢复
├── hotkey.go / autostart_windows.go / winutil.go  系统集成
├── assets/               内置铃声与图标资源
├── build/                Wails 打包资源
├── frontend/             Vue 3 前端（src/App.vue 为主界面）
└── tools/                辅助调试工具
```

## 官网

**比格网络** — 外贸网站建设 / 品牌官网设计 / 外贸独立站开发 / Google SEO 优化

- 官网：<https://sz-xhg.com>

## 许可证

[MIT License](./LICENSE)