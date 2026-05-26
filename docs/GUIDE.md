# DJI Dock 3 SDK 使用指南

## 概述

本SDK封装了大疆DJI Dock 3机场的上云API，提供了完整的Go语言接口，用于实现机场的远程控制和管理。

## 架构设计

SDK采用模块化设计，主要包含以下模块：

- **Client**: 核心客户端，负责MQTT连接管理
- **Device**: 设备管理，处理设备属性和拓扑
- **Wayline**: 航线管理，控制任务执行
- **Live**: 直播功能，管理视频流
- **Media**: 媒体管理，处理文件上传下载
- **HMS**: 健康管理系统，监控设备状态
- **Firmware**: 固件升级
- **RemoteLog**: 远程日志管理
- **Config**: 配置更新
- **DRC**: 指令飞行（Drone Remote Control）
- **FlyRegion**: 自定义飞行区
- **RemoteCtrl**: 远程控制

## 快速开始

### 1. 安装

```bash
go get github.com/yourusername/dji-dock3-sdk
```

### 2. 创建客户端

```go
import dji "github.com/yourusername/dji-dock3-sdk"

config := &dji.ClientConfig{
    Broker:   "tcp://mqtt.example.com:1883",
    ClientID: "my-client-id",
    Username: "username",
    Password: "password",
}

client, err := dji.NewClient(config)
if err != nil {
    log.Fatal(err)
}

if err := client.Connect(); err != nil {
    log.Fatal(err)
}
defer client.Disconnect()
```

### 3. 订阅设备数据

```go
gatewaySN := "your-gateway-sn"

// 订阅OSD数据（定频上报，0.5Hz）
client.Device.SubscribeOSD(gatewaySN, func(osd *dji.OSDMessage) {
    log.Printf("收到OSD数据: %+v", osd.Data)
})

// 订阅State数据（状态变化时上报）
client.Device.SubscribeState(gatewaySN, func(state *dji.StateMessage) {
    log.Printf("收到State数据: %+v", state.Data)
})
```

## 核心功能

### 航线任务管理

#### 下发并执行航线任务

```go
// 1. 下发任务
taskReq := &dji.FlightTaskPrepareRequest{
    FlightID:    "flight-" + dji.GenerateUUID(),
    ExecuteTime: time.Now().Add(5 * time.Minute).UnixMilli(),
    TaskType:    dji.TaskTypeScheduled,
    File: &dji.WaylineFile{
        URL:         "https://example.com/wayline.kmz",
        Fingerprint: "md5-hash-of-file",
    },
    RTHAltitude:          100,
    RTHMode:              dji.RTHModeFixed,
    OutOfControlAction:   dji.OutOfControlActionRTH,
    ExitWaylineWhenRCLost: 0,
    WaylinePrecisionType: dji.WaylinePrecisionRTK,
}

err := client.Wayline.PrepareTask(gatewaySN, taskReq)

// 2. 订阅任务进度
client.Wayline.SubscribeTaskProgress(gatewaySN, func(progress *dji.TaskProgressEvent) {
    log.Printf("任务进度: %d%%", progress.Output.Progress.Percent)
})

// 3. 执行任务
err = client.Wayline.ExecuteTask(gatewaySN, taskReq.FlightID, nil)

// 4. 控制任务
client.Wayline.PauseTask(gatewaySN)      // 暂停
client.Wayline.RecoveryTask(gatewaySN)   // 恢复
client.Wayline.UndoTask(gatewaySN, []string{taskReq.FlightID}) // 取消
```

#### 条件任务

条件任务允许设置任务就绪条件，满足条件后自动执行：

```go
taskReq := &dji.FlightTaskPrepareRequest{
    FlightID: "flight-" + dji.GenerateUUID(),
    TaskType: dji.TaskTypeConditional,
    File: &dji.WaylineFile{
        URL:         "https://example.com/wayline.kmz",
        Fingerprint: "md5-hash",
    },
    ReadyConditions: &dji.ReadyConditions{
        BatteryCapacity: 90,                                    // 电量≥90%
        BeginTime:       time.Now().UnixMilli(),                // 开始时间
        EndTime:         time.Now().Add(2 * time.Hour).UnixMilli(), // 结束时间
    },
    RTHAltitude:          100,
    RTHMode:              dji.RTHModeFixed,
    OutOfControlAction:   dji.OutOfControlActionRTH,
    WaylinePrecisionType: dji.WaylinePrecisionRTK,
}

client.Wayline.PrepareTask(gatewaySN, taskReq)
```

#### 断点续飞

支持从断点位置继续执行航线任务：

```go
taskReq := &dji.FlightTaskPrepareRequest{
    FlightID: "flight-123",
    TaskType: dji.TaskTypeImmediate,
    File: &dji.WaylineFile{
        URL:         "https://example.com/wayline.kmz",
        Fingerprint: "md5-hash",
    },
    BreakPoint: &dji.BreakPoint{
        Index:      5,      // 断点序号
        State:      0,      // 0:在航段上, 1:在航点上
        Progress:   0.5,    // 航段进度
        WaylineID:  0,      // 航线ID
        Latitude:   22.123,
        Longitude:  113.456,
        Height:     100.0,
    },
    RTHAltitude:          100,
    RTHMode:              dji.RTHModeFixed,
    OutOfControlAction:   dji.OutOfControlActionRTH,
    WaylinePrecisionType: dji.WaylinePrecisionRTK,
}

client.Wayline.PrepareTask(gatewaySN, taskReq)
```

#### 空中下发航线

飞行器在空中时可以下发小体积航线：

```go
req := &dji.InFlightWaylineRequest{
    File: &dji.WaylineFile{
        URL:         "https://example.com/small-wayline.kmz",
        Fingerprint: "md5-hash",
    },
    InFlightWaylineID:    "in-flight-" + dji.GenerateUUID(),
    OutOfControlAction:   dji.OutOfControlActionRTH,
    ExitWaylineWhenRCLost: 0,
    RTHAltitude:          120,
    RTHMode:              dji.RTHModeFixed,
    WaylinePrecisionType: dji.WaylinePrecisionRTK,
}

client.Wayline.InFlightWaylineDeliver(gatewaySN, req)
```

### 直播功能

#### RTMP直播

```go
// 构建视频流ID
videoID := dji.BuildVideoID(droneSN, 39, 0, 7, 0)

// 构建RTMP URL
rtmpURL := dji.BuildRTMPURL("192.168.1.100", 1935, "live", "stream1")

// 开始直播
liveReq := &dji.StartLiveRequest{
    URLType:      dji.LiveURLTypeRTMP,
    URL:          rtmpURL,
    VideoID:      videoID,
    VideoQuality: dji.LiveQualityHD,
}

client.Live.StartLive(gatewaySN, liveReq)

// 设置清晰度
client.Live.SetLiveQuality(gatewaySN, videoID, dji.LiveQualityUHD)

// 切换镜头
client.Live.ChangeLiveLens(gatewaySN, dji.VideoTypeZoom)

// 停止直播
client.Live.StopLive(gatewaySN, videoID)
```

#### WebRTC直播

```go
webrtcURL := dji.BuildWebRTCURL("192.168.1.100", 8080, "live", "stream1")

liveReq := &dji.StartLiveRequest{
    URLType:      dji.LiveURLTypeWebRTC,
    URL:          webrtcURL,
    VideoID:      videoID,
    VideoQuality: dji.LiveQualityHD,
}

client.Live.StartLive(gatewaySN, liveReq)
```

### 远程控制

#### 机场控制

```go
// 打开舱盖
client.RemoteCtrl.OpenCover(gatewaySN)

// 飞行器开机
client.RemoteCtrl.DroneOpen(gatewaySN)

// 开始充电
client.RemoteCtrl.ChargeOpen(gatewaySN)

// 停止充电
client.RemoteCtrl.ChargeClose(gatewaySN)

// 飞行器关机
client.RemoteCtrl.DroneClose(gatewaySN)

// 关闭舱盖
client.RemoteCtrl.CloseCover(gatewaySN)
```

#### 设备属性设置

```go
// 设置电池运行模式
client.RemoteCtrl.SetBatteryStoreMode(gatewaySN, 2) // 待命模式

// 设置补光灯
client.RemoteCtrl.SetSupplementLight(gatewaySN, true)

// 设置声光报警
client.RemoteCtrl.SetAlarmState(gatewaySN, true)
```

### HMS健康管理

```go
client.HMS.SubscribeHMS(gatewaySN, func(hms *dji.HMSMessage) {
    for _, info := range hms.Data {
        switch info.Level {
        case dji.HMSLevelNotice:
            log.Printf("提示: Key=%d", info.Key)
        case dji.HMSLevelWarning:
            log.Printf("警告: Key=%d", info.Key)
        case dji.HMSLevelCritical:
            log.Printf("严重: Key=%d", info.Key)
        }
    }
})
```

### 固件升级

```go
req := &dji.FirmwareUpgradeRequest{
    Devices: []dji.FirmwareDevice{
        {
            SN:              droneSN,
            DeviceModelKey:  "0-67-0",
            FirmwareVersion: "01.02.03.04",
            File: &dji.FirmwareFile{
                URL:         "https://example.com/firmware.bin",
                Fingerprint: "md5-hash",
                Size:        1024000,
            },
        },
    },
}

client.Firmware.UpgradeFirmware(gatewaySN, req)
```

## 最佳实践

### 1. 错误处理

始终检查错误返回值：

```go
if err := client.Wayline.ExecuteTask(gatewaySN, flightID, nil); err != nil {
    log.Printf("执行任务失败: %v", err)
    // 进行错误处理
}
```

### 2. 连接管理

使用defer确保连接正确关闭：

```go
client, err := dji.NewClient(config)
if err != nil {
    log.Fatal(err)
}

if err := client.Connect(); err != nil {
    log.Fatal(err)
}
defer client.Disconnect()
```

### 3. 消息订阅

在执行操作前先订阅相关消息：

```go
// 先订阅进度
client.Wayline.SubscribeTaskProgress(gatewaySN, progressHandler)

// 再执行任务
client.Wayline.ExecuteTask(gatewaySN, flightID, nil)
```

### 4. 超时处理

为长时间运行的操作设置超时：

```go
config := &dji.ClientConfig{
    Broker:   "tcp://mqtt.example.com:1883",
    ClientID: "my-client",
    Username: "username",
    Password: "password",
    Timeout:  30 * time.Second, // 连接超时
}
```

## 常见问题

### Q: 如何获取设备序列号？

A: 设备序列号通常在设备标签上，或通过DJI官方工具获取。

### Q: MQTT连接失败怎么办？

A: 检查以下几点：
1. MQTT服务器地址是否正确
2. 用户名和密码是否正确
3. 网络连接是否正常
4. 防火墙是否允许MQTT端口（默认1883）

### Q: 如何处理任务执行失败？

A: 订阅任务进度事件，检查返回的错误码和状态：

```go
client.Wayline.SubscribeTaskProgress(gatewaySN, func(progress *dji.TaskProgressEvent) {
    if progress.Output.Status == dji.TaskStatusFailed {
        log.Printf("任务失败，错误码: %d", progress.Result)
    }
})
```

### Q: 直播延迟较高怎么办？

A: 尝试以下方法：
1. 降低直播清晰度
2. 使用WebRTC协议（延迟更低）
3. 优化网络带宽
4. 检查服务器性能

## 参考资料

- [DJI官方文档](https://developer.dji.com/doc/cloud-api-tutorial/cn/)
- [MQTT协议](https://mqtt.org/)
- [示例代码](../examples/)
