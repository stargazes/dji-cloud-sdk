# PSDK功能 API 文档

## 概述

PSDK功能模块提供了与DJI PSDK负载设备的交互功能，主要包括**喊话器（Speaker）**控制和PSDK通用功能。

根据DJI官方文档，PSDK模块包含13个API接口。

## 模块结构

PSDK模块包含以下功能：

1. **Event APIs (4个)** - 通过 `thing/product/{sn}/events` Topic接收
2. **Service APIs (8个)** - 通过 `thing/product/{sn}/services` Topic发送
3. **Requests APIs (1个)** - 通过 `thing/product/{sn}/requests` Topic发送

## 常量定义

### 播放模式
```go
const (
    PlayModeSingle = 0 // 单次播放
    PlayModeLoop   = 1 // 循环播放(单曲)
)
```

### 存储模块类型
```go
const (
    StorageModuleMedia = 0 // 媒体
    StorageModulePSDK  = 1 // PSDK UI资源
)
```

## Event APIs (事件接口)

### 1. SubscribeSpeakerTTSPlayProgress - 订阅TTS播放进度

接收喊话器TTS播放的进度通知。

```go
err := client.PSDK.SubscribeSpeakerTTSPlayProgress(gatewaySN, func(progress *dji.SpeakerTTSPlayProgress) {
    fmt.Printf("TTS播放进度: 状态=%s, 进度=%d%%, 步骤=%s\n",
        progress.Output.Status,
        progress.Output.Progress.Percent,
        progress.Output.Progress.StepKey)
})
```

**事件名**: `speaker_tts_play_start_progress`

**数据结构**:
```go
type SpeakerTTSPlayProgress struct {
    Result int                       `json:"result"` // 结果返回码
    Output SpeakerTTSPlayProgressOut `json:"output"` // 输出
}

type SpeakerTTSPlayProgressOut struct {
    PSDKIndex int                 `json:"psdk_index"` // PSDK负载设备索引
    Status    string              `json:"status"`     // 当前所处阶段(in_progress/ok)
    MD5       string              `json:"md5"`        // 文件内容的MD5校验和
    Progress  SpeakerPlayProgress `json:"progress"`   // 进度
}

type SpeakerPlayProgress struct {
    Percent int    `json:"percent"`  // 进度百分比(0-100)
    StepKey string `json:"step_key"` // 当前步骤
}
```

**步骤说明**:
- `change_work_mode` - 切换工作模式
- `play` - 开始播放
- `upload` - 机场上传音频到PSDK

### 2. SubscribeSpeakerAudioPlayProgress - 订阅音频播放进度

接收喊话器音频播放的进度通知。

```go
err := client.PSDK.SubscribeSpeakerAudioPlayProgress(gatewaySN, func(progress *dji.SpeakerAudioPlayProgress) {
    fmt.Printf("音频播放进度: 状态=%s, 进度=%d%%, 步骤=%s\n",
        progress.Output.Status,
        progress.Output.Progress.Percent,
        progress.Output.Progress.StepKey)
})
```

**事件名**: `speaker_audio_play_start_progress`

**步骤说明**:
- `change_work_mode` - 切换工作模式
- `download` - 从云端下载音频文件到机场
- `encoding` - 编码PCM为OPUS
- `play` - 开始播放
- `upload` - 机场上传音频到PSDK

### 3. SubscribePSDKFloatingWindowText - 订阅PSDK浮窗文本

接收PSDK负载推送的浮窗文本内容。

```go
err := client.PSDK.SubscribePSDKFloatingWindowText(gatewaySN, func(text *dji.PSDKFloatingWindowText) {
    fmt.Printf("PSDK浮窗文本: %s\n", text.Value)
})
```

**事件名**: `psdk_floating_window_text`

**数据结构**:
```go
type PSDKFloatingWindowText struct {
    PSDKIndex int    `json:"psdk_index"` // PSDK负载设备索引
    Value     string `json:"value"`      // 浮窗内容
}
```

### 4. SubscribePSDKUIResourceUploadResult - 订阅UI资源包上传结果

接收PSDK UI资源包上传的结果通知。

```go
err := client.PSDK.SubscribePSDKUIResourceUploadResult(gatewaySN, func(result *dji.PSDKUIResourceUploadResult) {
    fmt.Printf("UI资源上传结果: ObjectKey=%s, Size=%d, Result=%d\n",
        result.ObjectKey, result.Size, result.Result)
})
```

**事件名**: `psdk_ui_resource_upload_result`

**数据结构**:
```go
type PSDKUIResourceUploadResult struct {
    PSDKIndex int    `json:"psdk_index"` // PSDK负载设备索引
    ObjectKey string `json:"object_key"` // OSS对象
    Size      int    `json:"size"`       // 文件大小(字节)
    Result    int    `json:"result"`     // 错误码
}
```

## Service APIs (服务接口)

### 5. SetSpeakerPlayVolume - 设置喊话器音量

设置喊话器的播放音量。

```go
err := client.PSDK.SetSpeakerPlayVolume(gatewaySN, psdkIndex, 80)
```

**方法名**: `speaker_play_volume_set`

**参数**:
- `gatewaySN`: 网关设备序列号
- `psdkIndex`: PSDK负载设备索引
- `volume`: 音量值(0-100)

### 6. SetSpeakerPlayMode - 设置喊话器播放模式

设置喊话器的播放模式（单次或循环）。

```go
// 单次播放
err := client.PSDK.SetSpeakerPlayMode(gatewaySN, psdkIndex, dji.PlayModeSingle)

// 循环播放
err := client.PSDK.SetSpeakerPlayMode(gatewaySN, psdkIndex, dji.PlayModeLoop)
```

**方法名**: `speaker_play_mode_set`

**参数**:
- `playMode`: 播放模式
  - `0` (PlayModeSingle) - 单次播放
  - `1` (PlayModeLoop) - 循环播放(单曲)

### 7. StopSpeakerPlay - 停止喊话器播放

停止当前正在播放的内容。

```go
err := client.PSDK.StopSpeakerPlay(gatewaySN, psdkIndex)
```

**方法名**: `speaker_play_stop`

### 8. ReplaySpeaker - 重新播放

重新播放上一次的内容。

```go
err := client.PSDK.ReplaySpeaker(gatewaySN, psdkIndex)
```

**方法名**: `speaker_replay`

### 9. StartSpeakerTTSPlay - 开始播放TTS文本

将文本转换为语音并播放。

```go
ttsData := &dji.TTSData{
    Name: "welcome",
    Text: "欢迎使用DJI Dock 3",
    MD5:  "bacee8ed225fa346f6da87f67c914728",
}
err := client.PSDK.StartSpeakerTTSPlay(gatewaySN, psdkIndex, ttsData)
```

**方法名**: `speaker_tts_play_start`

**数据结构**:
```go
type TTSData struct {
    Name string `json:"name"` // 文件名
    Text string `json:"text"` // 文本内容
    MD5  string `json:"md5"`  // 文件内容的MD5校验和
}
```

### 10. StartSpeakerAudioPlay - 开始播放音频

播放指定的音频文件。

```go
audioFile := &dji.AudioFile{
    Name:   "test_audio",
    URL:    "https://example.com/audio/test.pcm",
    MD5:    "e0ecd29bb44d9e08107aaccecdc6cae2",
    Format: "pcm",
}
err := client.PSDK.StartSpeakerAudioPlay(gatewaySN, psdkIndex, audioFile)
```

**方法名**: `speaker_audio_play_start`

**数据结构**:
```go
type AudioFile struct {
    Name   string `json:"name"`   // 文件名
    URL    string `json:"url"`    // 文件下载链接
    MD5    string `json:"md5"`    // 音频文件的MD5校验和
    Format string `json:"format"` // 文件格式(pcm)
}
```

**注意**: 目前仅支持PCM格式的音频文件。

### 11. SetPSDKInputBoxText - 发送文本框内容

向PSDK负载发送文本框内容。

```go
err := client.PSDK.SetPSDKInputBoxText(gatewaySN, psdkIndex, "Hello PSDK!")
```

**方法名**: `psdk_input_box_text_set`

**参数**:
- `text`: 文本内容（最大128字节）

### 12. SetPSDKWidgetValue - 设置控件值

设置PSDK负载的控件值（如开关、滑块等）。

```go
err := client.PSDK.SetPSDKWidgetValue(gatewaySN, psdkIndex, widgetIndex, value)
```

**方法名**: `psdk_widget_value_set`

**参数**:
- `widgetIndex`: 控件编号
- `value`: 控件值（由PSDK负载开发者自行定义）

## Requests APIs (请求接口)

### 13. GetStorageConfig - 获取上传临时凭证

获取用于上传文件的临时凭证（支持媒体和PSDK UI资源）。

```go
// 获取媒体上传凭证
err := client.PSDK.GetStorageConfig(gatewaySN, dji.StorageModuleMedia)

// 获取PSDK UI资源上传凭证
err := client.PSDK.GetStorageConfig(gatewaySN, dji.StorageModulePSDK)
```

**方法名**: `storage_config_get`

**参数**:
- `module`: 模块类型
  - `0` (StorageModuleMedia) - 媒体
  - `1` (StorageModulePSDK) - PSDK UI资源

**响应数据**:
```go
type StorageConfigGetResponse struct {
    Bucket          string      `json:"bucket"`            // 对象存储桶名称
    Credentials     Credentials `json:"credentials"`       // 凭证信息
    Endpoint        string      `json:"endpoint"`          // 对外服务的访问域名
    Provider        string      `json:"provider"`          // 云厂商(ali/aws/minio)
    Region          string      `json:"region"`            // 数据中心所在的地域
    ObjectKeyPrefix string      `json:"object_key_prefix"` // 对象存储桶的key的前缀
}
```

## 完整使用示例

```go
package main

import (
    "crypto/md5"
    "fmt"
    "log"
    "time"
    
    dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
    // 1. 创建客户端
    config := &dji.ClientConfig{
        Broker:   "tcp://localhost:1883",
        ClientID: "psdk-client",
        Username: "admin",
        Password: "password",
    }
    
    client, _ := dji.NewClient(config)
    client.Connect()
    defer client.Disconnect()
    
    gatewaySN := "your-gateway-sn"
    psdkIndex := 2
    
    // 2. 订阅事件
    client.PSDK.SubscribeSpeakerTTSPlayProgress(gatewaySN, func(progress *dji.SpeakerTTSPlayProgress) {
        fmt.Printf("TTS进度: %d%%\n", progress.Output.Progress.Percent)
    })
    
    client.PSDK.SubscribePSDKFloatingWindowText(gatewaySN, func(text *dji.PSDKFloatingWindowText) {
        fmt.Printf("浮窗文本: %s\n", text.Value)
    })
    
    // 3. 设置音量
    client.PSDK.SetSpeakerPlayVolume(gatewaySN, psdkIndex, 80)
    
    // 4. 设置播放模式
    client.PSDK.SetSpeakerPlayMode(gatewaySN, psdkIndex, dji.PlayModeSingle)
    
    // 5. 播放TTS
    ttsData := &dji.TTSData{
        Name: "welcome",
        Text: "欢迎使用DJI Dock 3",
        MD5:  fmt.Sprintf("%x", md5.Sum([]byte("欢迎使用DJI Dock 3"))),
    }
    client.PSDK.StartSpeakerTTSPlay(gatewaySN, psdkIndex, ttsData)
    
    // 6. 设置控件值
    client.PSDK.SetPSDKWidgetValue(gatewaySN, psdkIndex, 1, 60)
    
    // 7. 获取上传凭证
    client.PSDK.GetStorageConfig(gatewaySN, dji.StorageModulePSDK)
    
    time.Sleep(30 * time.Second)
}
```

## API列表总结

### Event APIs (4个)
1. SubscribeSpeakerTTSPlayProgress - 订阅TTS播放进度
2. SubscribeSpeakerAudioPlayProgress - 订阅音频播放进度
3. SubscribePSDKFloatingWindowText - 订阅PSDK浮窗文本
4. SubscribePSDKUIResourceUploadResult - 订阅UI资源包上传结果

### Service APIs (8个)
5. SetSpeakerPlayVolume - 设置喊话器音量
6. SetSpeakerPlayMode - 设置喊话器播放模式
7. StopSpeakerPlay - 停止喊话器播放
8. ReplaySpeaker - 重新播放
9. StartSpeakerTTSPlay - 开始播放TTS文本
10. StartSpeakerAudioPlay - 开始播放音频
11. SetPSDKInputBoxText - 发送文本框内容
12. SetPSDKWidgetValue - 设置控件值

### Requests APIs (1个)
13. GetStorageConfig - 获取上传临时凭证

**总计: 13个API方法**

## 注意事项

1. **PSDK索引**: PSDK负载设备索引通常为2，具体值取决于负载挂载位置
2. **音频格式**: 目前仅支持PCM格式的音频文件
3. **文本长度**: 文本框内容最大128字节
4. **MD5校验**: TTS和音频文件都需要提供MD5校验和
5. **播放模式**: 设置播放模式后会影响后续所有播放操作
6. **音量范围**: 音量值范围为0-100
7. **控件值**: 控件值的含义由PSDK负载开发者定义
8. **上传凭证**: 凭证有过期时间，需要在过期前使用

## 使用场景

### 1. 应急广播
```go
// 设置最大音量
client.PSDK.SetSpeakerPlayVolume(gatewaySN, psdkIndex, 100)

// 循环播放警告信息
client.PSDK.SetSpeakerPlayMode(gatewaySN, psdkIndex, dji.PlayModeLoop)

ttsData := &dji.TTSData{
    Name: "warning",
    Text: "请注意安全，立即撤离",
    MD5:  fmt.Sprintf("%x", md5.Sum([]byte("请注意安全，立即撤离"))),
}
client.PSDK.StartSpeakerTTSPlay(gatewaySN, psdkIndex, ttsData)
```

### 2. 信息播报
```go
// 单次播放
client.PSDK.SetSpeakerPlayMode(gatewaySN, psdkIndex, dji.PlayModeSingle)

// 播放预录音频
audioFile := &dji.AudioFile{
    Name:   "announcement",
    URL:    "https://example.com/audio/announcement.pcm",
    MD5:    "file_md5_hash",
    Format: "pcm",
}
client.PSDK.StartSpeakerAudioPlay(gatewaySN, psdkIndex, audioFile)
```

### 3. 远程控制PSDK负载
```go
// 发送文本指令
client.PSDK.SetPSDKInputBoxText(gatewaySN, psdkIndex, "START_MISSION")

// 设置负载参数
client.PSDK.SetPSDKWidgetValue(gatewaySN, psdkIndex, 1, 75) // 设置滑块1为75
client.PSDK.SetPSDKWidgetValue(gatewaySN, psdkIndex, 2, 1)  // 打开开关2
```

### 4. 监控PSDK状态
```go
// 监控浮窗文本
client.PSDK.SubscribePSDKFloatingWindowText(gatewaySN, func(text *dji.PSDKFloatingWindowText) {
    log.Printf("PSDK状态: %s", text.Value)
    
    // 根据状态执行相应操作
    if strings.Contains(text.Value, "ERROR") {
        // 处理错误
    }
})

// 监控UI资源上传
client.PSDK.SubscribePSDKUIResourceUploadResult(gatewaySN, func(result *dji.PSDKUIResourceUploadResult) {
    if result.Result == 0 {
        log.Printf("UI资源上传成功: %s", result.ObjectKey)
    } else {
        log.Printf("UI资源上传失败: %d", result.Result)
    }
})
```

## 参考文档

- [DJI Cloud API - PSDK功能](https://developer.dji.com/doc/cloud-api-tutorial/cn/api-reference/dock-to-cloud/mqtt/dock/dock3/psdk.html)
- [DJI PSDK官方文档](https://developer.dji.com/doc/payload-sdk-tutorial/cn/)
- [MQTT协议规范](https://mqtt.org/)

## 故障排查

### 1. TTS播放无声音
- 检查音量设置是否为0
- 确认PSDK负载是否在线
- 验证TTS文本是否为空

### 2. 音频播放失败
- 确认音频文件格式为PCM
- 检查音频文件URL是否可访问
- 验证MD5校验和是否正确

### 3. 控件设置无效
- 确认控件索引是否正确
- 检查控件值范围是否合法
- 验证PSDK负载是否支持该控件

### 4. 上传凭证获取失败
- 检查网关连接状态
- 确认模块类型参数正确
- 验证MQTT连接是否正常
