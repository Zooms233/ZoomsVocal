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
	stateStarting
	stateRecording
	stateTranscribing
)

var (
	cfg      *Config
	mu       sync.Mutex
	st       = stateIdle
	rec      *Recorder
	recTimer *time.Timer
	ready    bool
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
	if cur == stateIdle {
		st = stateStarting
	}
	mu.Unlock()

	switch cur {
	case stateIdle:
		r, err := startRecording()
		if err != nil {
			setStatus(stateIdle, "VoiceInput")
			showError(err.Error())
			return
		}
		mu.Lock()
		st = stateRecording
		rec = r
		recTimer = time.AfterFunc(time.Duration(cfg.MaxSeconds)*time.Second, finish)
		mu.Unlock()
		setStatus(stateRecording, "")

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
	if recTimer != nil {
		recTimer.Stop()
		recTimer = nil
	}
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
	if r := []rune(msg); len(r) > 120 {
		msg = string(r[:120])
	}
	setStatus(stateIdle, "错误: "+msg)
	time.AfterFunc(5*time.Second, func() {
		mu.Lock()
		idle := st == stateIdle
		mu.Unlock()
		if !ready || !idle {
			return
		}
		systray.SetTooltip("VoiceInput")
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
