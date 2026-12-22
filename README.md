# voice-input

Windows 托盘语音输入：按热键开始录音，再按一次结束，识别文字自动粘贴到光标处。

## 使用

1. 复制 [`config.example.toml`](config.example.toml) 为 `config.toml`，与 `voice-input.exe` 放同一目录
2. 填 `api_key`
3. 双击运行，右键托盘图标退出

## 配置

字段与注释见 [`config.example.toml`](config.example.toml)。

## 构建

需要 Go 1.21+ 和 gcc：

```powershell
windres app.rc -O coff -o app.syso
go build -ldflags "-H windowsgui -s -w" -o voice-input.exe .
```
