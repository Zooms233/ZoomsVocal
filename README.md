# voice-input

Windows 语音输入工具。点按热键说话，再点一次，识别出的文字自动粘贴到光标处。

- 云端 ASR（DeepSeek），无本地模型
- 单 exe，无运行时依赖，常驻约 12 MB
- 只用托盘图标，无窗口

## 用法

1. 下载 `voice-input.exe`
2. 在同目录放一个 `config.toml`（参考 `config.example.toml`，填上 `api_key`）
3. 双击运行，托盘出现灰色圆点
4. **点按右 Alt** 开始录音，图标变红；**再点一次**结束并识别，文字自动粘贴

托盘状态：

| 图标 | tooltip | 含义 |
|------|---------|------|
| 灰点 | `VoiceInput` | 空闲 |
| 红点 | `● 录音中… 再按一次结束` | 录音中 |
| 灰点 | `转写中…` | 上传识别中 |
| 灰点 | `错误: ...` | 失败，5 秒后恢复 |

右键托盘图标 → 退出。

## 配置

`config.toml` 放在 exe 同目录或当前工作目录。

```toml
api_base = "https://api.deepseek.com/v1"
api_key = "sk-xxx"
hotkey = "right_alt"   # right_alt / left_alt / right_ctrl / left_ctrl / capslock / right_win
max_seconds = 60       # 上限 120
```

| 项 | 说明 |
|------|------|
| `api_base` | ASR 服务地址，见下方 |
| `api_key` | 服务商 API Key |
| `hotkey` | 触发键，默认右 Alt |
| `max_seconds` | 录音时长上限，到点自动结束并识别；DeepSeek 单次上限 120 秒 |

## ASR 服务

当前实现按 DeepSeek 的接口写：

```
POST {api_base}/tools/asr
Authorization: Bearer {api_key}
multipart/form-data: file=audio.wav
```

请求体只有 `file` 一个字段，**没有** `model` / `language` 参数——DeepSeek 按音频内容自动判语种。音频为 16 位 PCM WAV，工具录制的就是 16kHz 单声道。

- 接口文档：https://api-docs.deepseek.com/zh-cn/api/asr/
- 语音识别指南：https://api-docs.deepseek.com/zh-cn/guides/asr
- 获取 API Key：https://platform.deepseek.com/api_keys

### 已知限制

- 音频格式必须是 16 位 PCM WAV 或 Ogg Opus，本工具固定输出 WAV
- 单文件 ≤ 8 MiB，时长 ≤ 120 秒
- 计费 0.39 元/小时（限时 5 折）

## 命令行

```
voice-input.exe --test <wav文件>     # 读文件调 API 并打印识别文本，不录音
```

## 从源码构建

需要 Go 1.24+ 和 gcc（录音库 malgo 依赖 cgo）：

```powershell
windres app.rc -O coff -o app.syso
go build -ldflags "-H windowsgui -s -w" -o voice-input.exe .
```

`app.rc` 把 `assets/app.ico` 嵌为 exe 图标，`app.syso` 是 windres 产物（已忽略）。

## 已知问题

- 录音依赖系统默认输入设备，环境无声时识别结果为空
- 在提权窗口（管理员身份运行的程序）内 Ctrl+V 会失败，这是 Windows 对低级钩子注入的限制
- 右 Alt 被吞掉，因此右 Alt 参与的快捷键（如右 Alt+Tab）会失效；左 Alt 不受影响
