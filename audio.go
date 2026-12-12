package main

import (
	"bytes"
	"math"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/effects"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/wav"
)

const previewSampleRate beep.SampleRate = 44100

// seekCloser 把 bytes.Reader 包装成 wav.Decode 需要的 ReadSeekCloser
// （NopCloser 会丢 Seek，beep.Loop 循环回绕时 panic 导致弹框进程崩溃）
type seekCloser struct{ *bytes.Reader }

func (c seekCloser) Close() error { return nil }

// decodeAudio 解码音频：内置音色协议（builtin:xxx）> 自定义文件 > 兜底默认音
func decodeAudio(p *alertParams) (beep.StreamSeekCloser, beep.Format, error) {
	path := p.MusicPath
	if path == "" {
		path = "builtin:piano" // 空值 = 默认钢琴音色
	}
	if name, ok := builtinToneName(path); ok {
		if b, oerr := builtinAudioFS.ReadFile("assets/" + name + ".wav"); oerr == nil {
			return wav.Decode(seekCloser{bytes.NewReader(b)})
		}
		return wav.Decode(seekCloser{bytes.NewReader(defaultAlarmWAV)})
	}
	if f, oerr := os.Open(path); oerr == nil {
		if isMP3(path) {
			return mp3.Decode(f)
		}
		return wav.Decode(f)
	}
	// 自定义文件打不开，统一回退内置默认音（WAV 格式确定，不会二次解码失败）
	return wav.Decode(seekCloser{bytes.NewReader(defaultAlarmWAV)})
}

// builtinToneName 识别内置音色协议值，只放行已知音色名
func builtinToneName(path string) (string, bool) {
	if !strings.HasPrefix(path, "builtin:") {
		return "", false
	}
	name := strings.TrimPrefix(path, "builtin:")
	switch name {
	case "piano", "water", "bird", "chime", "rain", "wave", "marimba", "musicbox":
		return name, true
	}
	return "", false
}

// ---------- 弹框进程播放（整个进程生命周期只有一次播放，简单直接） ----------

// alertAudioReady 标记音频设备是否已初始化（异步起播后 Quit 可能先到，须防 nil Close）
var alertAudioReady atomic.Bool

// initAlertAudio 启动循环播放提醒音乐（弹框进程专用，goroutine 中异步调用）
func initAlertAudio(p *alertParams) {
	streamer, format, err := decodeAudio(p)
	if err != nil || streamer == nil {
		return
	}
	sr := format.SampleRate
	// 缓冲 500ms：窗口启动阶段 WebView2 抢 CPU，100ms 小缓冲容易欠载导致声音断续
	if err := speaker.Init(sr, sr.N(time.Second/2)); err != nil {
		return
	}
	alertAudioReady.Store(true)
	// 响铃期间阻止系统睡眠（含锁屏熄屏；进程退出自动恢复，无需清理）
	keepSystemAwake(true)
	volumeCtl := &effects.Volume{
		Streamer: beep.Loop(-1, streamer),
		Base:     2,
		Volume:   volumeToDB(p.Volume),
	}
	speaker.Play(volumeCtl)

	// 自动停铃：到点静音（窗口保持，等用户手动关闭）
	if p.AutoStopMin > 0 {
		time.AfterFunc(time.Duration(p.AutoStopMin)*time.Minute, stopAlertMusic)
	}
}

// stopAlertMusic 弹框进程退出时彻底关闭音频设备（未初始化时安全跳过）
func stopAlertMusic() {
	if alertAudioReady.Load() {
		alertAudioReady.Store(false)
		speaker.Close()
	}
}

// ---------- 主进程试听 ----------

// 设计要点：主进程不反复 Init/Close 音频设备（oto 撕卸有竞态，可能导致 StopPreview
// 挂起、按钮状态卡死）。只 Init 一次，停止用 speaker.Clear() 瞬间静音；
// 每次试听带代次号，30 秒后自动停，防忘记关。
var (
	previewOnce sync.Once
	previewGen  int64 // 播放代次：每次开始 +1；自动停定时器只停自己那一代
)

// startPreviewMusic 主进程试听：循环播放，直到 stopPreviewMusic 或 30 秒超时
func startPreviewMusic(path string, volume float64) error {
	previewOnce.Do(func() {
		_ = speaker.Init(previewSampleRate, previewSampleRate.N(time.Second/10))
	})
	gen := atomic.AddInt64(&previewGen, 1)

	p := &alertParams{MusicPath: path, Volume: volume}
	streamer, format, err := decodeAudio(p)
	if err != nil || streamer == nil {
		return err
	}
	// Loop 需要原始 Seeker，先套循环再重采样对齐固定采样率
	looped := beep.Loop(-1, streamer)
	var s beep.Streamer = looped
	if format.SampleRate != previewSampleRate {
		s = beep.Resample(3, format.SampleRate, previewSampleRate, looped)
	}
	volumeCtl := &effects.Volume{
		Streamer: s,
		Base:     2,
		Volume:   volumeToDB(volume),
	}
	speaker.Play(volumeCtl)

	// 30 秒后自动停止（若期间没有新的播放取代它）
	go func(g int64) {
		time.Sleep(30 * time.Second)
		if atomic.LoadInt64(&previewGen) == g {
			stopPreviewMusic()
		}
	}(gen)
	return nil
}

// stopPreviewMusic 立即静音（清空 mixer，不撕设备，绝不阻塞）
// 注意：beep 的 speaker.Clear() 内部自己拿锁，外层不能再 Lock（Mutex 不可重入，会自死锁）
func stopPreviewMusic() {
	atomic.AddInt64(&previewGen, 1)
	speaker.Clear()
}

func isMP3(path string) bool {
	return len(path) > 4 && path[len(path)-4:] == ".mp3"
}

// volumeToDB 用户音量 0~1 → dB（1=0dB 不衰减，0=静音）
func volumeToDB(v float64) float64 {
	if v <= 0 {
		return -60
	}
	if v >= 1 {
		return 0
	}
	return 20 * math.Log10(v)
}
