package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	APIBase    string `toml:"api_base"`
	APIKey     string `toml:"api_key"`
	Hotkey     string `toml:"hotkey"`
	MaxSeconds int    `toml:"max_seconds"`
}

func loadConfig() (*Config, error) {
	path := ""
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "config.toml")
		if _, err := os.Stat(p); err == nil {
			path = p
		}
	}
	if path == "" {
		if _, err := os.Stat("config.toml"); err == nil {
			path = "config.toml"
		}
	}
	if path == "" {
		return nil, fmt.Errorf("找不到 config.toml")
	}

	var c Config
	if _, err := toml.DecodeFile(path, &c); err != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", path, err)
	}
	if c.APIBase == "" || c.APIKey == "" {
		return nil, fmt.Errorf("%s 缺少 api_base / api_key", path)
	}
	if c.Hotkey == "" {
		c.Hotkey = "right_alt"
	}
	if c.MaxSeconds <= 0 {
		c.MaxSeconds = 60
	}
	if c.MaxSeconds > 120 {
		c.MaxSeconds = 120
	}
	if _, ok := hotkeyVK[c.Hotkey]; !ok {
		return nil, fmt.Errorf("不支持的 hotkey: %s", c.Hotkey)
	}
	return &c, nil
}
