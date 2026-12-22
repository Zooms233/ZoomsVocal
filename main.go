package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/energye/systray"
)

//go:embed assets/idle.ico
var idleIcon []byte

//go:embed assets/rec.ico
var recIcon []byte

type state int

const (
	stateIdle state = iota
	stateRecording
	stateTranscribing
)

var (
	cfg   *Config
	mu    sync.Mutex
	st    = stateIdle
	rec   *Recorder
	ready bool
)

func setStatus(s state, tip string) {
	mu.Lock()
	st = s
	mu.Unlock()
	if !ready {
		return
	}
	switch s {
	case stateRecording:
		systray.SetIcon(recIcon)
		systray.SetTooltip("● 录音中… 再按一次结束")
	case stateTranscribing:
		systray.SetIcon(idleIcon)
		systray.SetTooltip("转写中…")
	default:
		systray.SetIcon(idleIcon)
		systray.SetTooltip(tip)
	}
}

func onTap() {
	mu.Lock()
	cur := st
	mu.Unlock()

	switch cur {
	case stateIdle:
		r, err := startRecording()
		if err != nil {
			setStatus(stateIdle, "VoiceInput")
			showError(err.Error())
			return
		}
		rec = r
		setStatus(stateRecording, "")
		go func() {
			time.Sleep(time.Duration(cfg.MaxSeconds) * time.Second)
			mu.Lock()
			still := st == stateRecording
			mu.Unlock()
			if still {
				finish()
			}
		}()

	case stateRecording:
		finish()
	}
}

func finish() {
	mu.Lock()
	if st != stateRecording {
		mu.Unlock()
		return
	}
	st = stateTranscribing
	r := rec
	mu.Unlock()

	setStatus(stateTranscribing, "")
	wav := r.stop()

	text, err := transcribe(wav, cfg)
	if err != nil {
		setStatus(stateIdle, "VoiceInput")
		showError(err.Error())
		return
	}
	if text == "" {
		setStatus(stateIdle, "VoiceInput")
		return
	}
	if err := setClipboard(text); err != nil {
		setStatus(stateIdle, "VoiceInput")
		showError(err.Error())
		return
	}
	time.Sleep(80 * time.Millisecond)
	sendCtrlV()
	setStatus(stateIdle, "VoiceInput")
}

func showError(msg string) {
	if len(msg) > 120 {
		msg = msg[:120]
	}
	setStatus(stateIdle, "错误: "+msg)
	time.AfterFunc(5*time.Second, func() {
		setStatus(stateIdle, "VoiceInput")
	})
}

func main() {
	testFile := flag.String("test", "", "读 WAV 文件调 API 并打印识别结果，不录音")
	flag.Parse()

	c, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cfg = c

	if *testFile != "" {
		wav, err := os.ReadFile(*testFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		text, err := transcribe(wav, cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(text)
		return
	}

	if alreadyRunning() {
		return
	}

	go hook(hotkeyVK[cfg.Hotkey], onTap)

	systray.Run(func() {
		systray.SetIcon(idleIcon)
		systray.SetTooltip("VoiceInput")
		systray.SetOnRClick(func(menu systray.IMenu) { menu.ShowMenu() })
		systray.CreateMenu()
		systray.AddMenuItem("退出", "退出 VoiceInput").Click(func() { systray.Quit() })
		ready = true
	}, func() {})
}
