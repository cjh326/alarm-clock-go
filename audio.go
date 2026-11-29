package main

import (
	"bytes"
	"io"
	"math"
	"os"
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

// decodeAudio 解码音频：优先自定义文件，失败回退内置提示音
func decodeAudio(p *alertParams) (beep.StreamSeekCloser, beep.Format, error) {
	if p.MusicPath != "" {
		if f, oerr := os.Open(p.MusicPath); oerr == nil {
			if isMP3(p.MusicPath) {
				return mp3.Decode(f)
			}
			return wav.Decode(f)
		}
	}
	if isMP3(p.MusicPath) {
		return mp3.Decode(io.NopCloser(bytes.NewReader(defaultAlarmWAV)))
	}
	return wav.Decode(bytes.NewReader(defaultAlarmWAV))
}

// ---------- 弹框进程播放（整个进程生命周期只有一次播放，简单直接） ----------

// initAlertAudio 启动循环播放提醒音乐（弹框进程专用）
func initAlertAudio(p *alertParams) {
	streamer, format, err := decodeAudio(p)
	if err != nil || streamer == nil {
		return
	}
	sr := format.SampleRate
	if err := speaker.Init(sr, sr.N(time.Second/10)); err != nil {
		return
	}
	volumeCtl := &effects.Volume{
		Streamer: beep.Loop(-1, streamer),
		Base:     2,
		Volume:   volumeToDB(p.Volume),
	}
	speaker.Play(volumeCtl)
}

// stopAlertMusic 弹框进程退出时彻底关闭音频设备
func stopAlertMusic() {
	speaker.Close()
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
func stopPreviewMusic() {
	atomic.AddInt64(&previewGen, 1)
	speaker.Lock()
	speaker.Clear()
	speaker.Unlock()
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
