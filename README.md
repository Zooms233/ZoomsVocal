# voice-input

Windows 托盘语音输入工具。按一下热键开始录音，再按一下结束，识别出的文字直接粘贴到光标处。

云端识别（DeepSeek ASR），单 exe，无运行时依赖。

## 使用

把 `config.toml`（模板见 `config.example.toml`）和 `voice-input.exe` 放同一目录，填上 `api_key`，双击运行。

| 托盘图标 | 提示 | 状态 |
|---|---|---|
| 灰点 | `VoiceInput` | 空闲 |
| 红点 | `● 录音中… 再按一次结束` | 录音中 |
| 灰点 | `转写中…` | 识别中 |
| 灰点 | `错误: ...` | 失败，5 秒后复位 |

右键图标退出。

## 配置

`config.toml` 从 exe 同目录或当前工作目录读取。

| 项 | 默认 | 说明 |
|---|---|---|
| `api_base` | 必填 | ASR 服务地址 |
| `api_key` | 必填 | 服务商 API Key |
| `hotkey` | `right_alt` | 触发键：`right_alt` / `left_alt` / `right_ctrl` / `left_ctrl` / `capslock` / `right_win` |
| `max_seconds` | `60` | 录音上限，到点自动识别；超过 120 按 120 算 |

热键按键会被吞掉，右 Alt 参与的快捷键（如右 Alt+Tab）随之失效。

## ASR 接口

```
POST {api_base}/tools/asr
Authorization: Bearer {api_key}
multipart/form-data: file=audio.wav
```

只有 `file` 一个字段，没有 `model` / `language`，语种由服务端判断。音频为 16kHz 单声道 16 位 PCM WAV，本工具直接录制该格式。

- [接口文档](https://api-docs.deepseek.com/zh-cn/api/asr/)
- [语音识别指南](https://api-docs.deepseek.com/zh-cn/guides/asr)
- [获取 API Key](https://platform.deepseek.com/api_keys)

## 命令行

```
voice-input.exe --test <wav文件>   # 读文件调 API 并打印识别文本，不录音
```

## 构建

需要 Go 1.24+ 和 gcc（malgo 依赖 cgo）：

```powershell
windres app.rc -O coff -o app.syso
go build -ldflags "-H windowsgui -s -w" -o voice-input.exe .
```
