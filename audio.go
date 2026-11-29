package main

import (
	"bytes"
	"io"
	"math"
	"os"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/effects"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/wav"
)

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

// initAlertAudio 启动循环播放提醒音乐
func initAlertAudio(p *alertParams) {
	startPreviewMusic(p.MusicPath, p.Volume)
}

// startPreviewMusic 循环播放指定音频（path 为空或文件缺失时回退内置默认音）；
// 主进程试听与弹框进程播放共用此实现。重复调用会先停掉上一次播放。
func startPreviewMusic(path string, volume float64) error {
	stopAlertMusic() // speaker.Close()，清掉旧的播放器
	p := &alertParams{MusicPath: path, Volume: volume}
	streamer, format, err := decodeAudio(p)
	if err != nil || streamer == nil {
		return err
	}
	sr := format.SampleRate
	if err := speaker.Init(sr, sr.N(time.Second/10)); err != nil {
		return err
	}
	volumeCtl := &effects.Volume{
		Streamer: beep.Loop(-1, streamer),
		Base:     2,
		Volume:   volumeToDB(volume),
	}
	speaker.Play(volumeCtl)
	return nil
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

func stopAlertMusic() {
	speaker.Close()
}
