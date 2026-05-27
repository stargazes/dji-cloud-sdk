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
go get gitee.com/stargazes/dji-cloud-sdk.git
```

### 2. 创建客户端

```go
import dji "gitee.com/stargazes/dji-cloud-sdk.git"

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


### 组织管理

#### 绑定设备到组织

```go
// 绑定设备
bindReq := &dji.BindDevicesRequest{
    BindDevices: []dji.BindDevice{
        {
            SN:                 gatewaySN,
            DeviceCallsign:     "Dock-001",
            DeviceModelKey:     "0-67-0",
            OrganizationID:     "org-123456",
            DeviceBindingCode:  "binding-code-from-dji",
        },
    },
}

client.Organization.BindDevices(gatewaySN, bindReq)
```

#### 解绑设备

```go
// 解绑设备
client.Organization.UnbindDevices(gatewaySN, []string{droneSN})
```

### 远程解禁

#### 申请飞行区解禁

```go
// 申请解禁
unlockReq := &dji.UnlockRequest{
    FlightID: "flight-" + dji.GenerateUUID(),
    UnlockAreas: []dji.UnlockArea{
        {
            AreaID:    "area-001",
            Latitude:  22.5431,
            Longitude: 113.9520,
            Radius:    500,      // 半径500米
            Height:    120,      // 高度120米
            BeginTime: time.Now().UnixMilli(),
            EndTime:   time.Now().Add(2 * time.Hour).UnixMilli(),
        },
    },
}

client.FlySafe.RequestUnlock(gatewaySN, unlockReq)

// 订阅解禁状态
client.FlySafe.SubscribeUnlockStatus(gatewaySN, func(status *dji.UnlockStatus) {
    switch status.Status {
    case dji.UnlockStatusPending:
        log.Printf("解禁申请待审核")
    case dji.UnlockStatusApproved:
        log.Printf("解禁已批准，有效期至: %d", status.ExpireTime)
    case dji.UnlockStatusRejected:
        log.Printf("解禁被拒绝，原因: %s", status.Reason)
    case dji.UnlockStatusExpired:
        log.Printf("解禁已过期")
    }
})

// 查询解禁状态
client.FlySafe.QueryUnlockStatus(gatewaySN, unlockReq.FlightID)

// 取消解禁
client.FlySafe.CancelUnlock(gatewaySN, unlockReq.FlightID)
```

### AirSense空域感知

#### 订阅AirSense数据

```go
// 启用AirSense
client.AirSense.EnableAirSense(gatewaySN, true)

// 订阅AirSense数据
client.AirSense.SubscribeAirSenseData(gatewaySN, func(data *dji.AirSenseData) {
    log.Printf("检测到 %d 架飞行器", len(data.Aircrafts))
    
    for _, aircraft := range data.Aircrafts {
        log.Printf("飞行器信息:")
        log.Printf("  ICAO: %s", aircraft.ICAO)
        log.Printf("  呼号: %s", aircraft.CallSign)
        log.Printf("  距离: %.2f米", aircraft.Distance)
        log.Printf("  高度: %.2f米", aircraft.Altitude)
        log.Printf("  速度: %.2f m/s", aircraft.Speed)
        log.Printf("  航向: %.2f度", aircraft.Heading)
        
        switch aircraft.ThreatLevel {
        case dji.ThreatLevelNone:
            log.Printf("  威胁等级: 无威胁")
        case dji.ThreatLevelLow:
            log.Printf("  威胁等级: 低")
        case dji.ThreatLevelMedium:
            log.Printf("  威胁等级: 中")
        case dji.ThreatLevelHigh:
            log.Printf("  威胁等级: 高")
        }
    }
})

// 订阅AirSense告警
client.AirSense.SubscribeAirSenseAlert(gatewaySN, func(alert *dji.AirSenseAlert) {
    alertType := "接近告警"
    if alert.AlertType == dji.AlertTypeCollision {
        alertType = "碰撞告警"
    }
    
    log.Printf("%s！", alertType)
    log.Printf("  目标ICAO: %s", alert.Target.ICAO)
    log.Printf("  距离: %.2f米", alert.Target.Distance)
    log.Printf("  告警等级: %d", alert.AlertLevel)
    
    // 如果是碰撞告警，可以采取紧急措施
    if alert.AlertType == dji.AlertTypeCollision && alert.AlertLevel >= 2 {
        log.Printf("紧急情况！考虑执行返航")
        // client.Wayline.ReturnHome(gatewaySN)
    }
})
```

### PSDK负载管理

#### 发送PSDK命令

```go
// 发送PSDK命令到负载设备
cmd := &dji.PSDKCommand{
    PayloadIndex: "39-0-0", // 负载索引（type-subtype-gimbalindex）
    Command:      "take_photo",
    Params: map[string]interface{}{
        "mode":     "single",
        "interval": 2,
    },
}

client.PSDK.SendPSDKCommand(gatewaySN, cmd)
```

#### PSDK数据通信

```go
// 订阅PSDK上行数据
client.PSDK.SubscribePSDKDataUplink(gatewaySN, func(data *dji.PSDKDataUplink) {
    log.Printf("收到PSDK上行数据")
    log.Printf("  负载索引: %s", data.PayloadIndex)
    log.Printf("  数据: %s", data.Data) // Base64编码
    log.Printf("  时间戳: %d", data.Timestamp)
    
    // 解码并处理数据
    // decodedData, _ := base64.StdEncoding.DecodeString(data.Data)
})

// 发送PSDK下行数据
downlinkData := &dji.PSDKDataDownlink{
    PayloadIndex: "39-0-0",
    Data:         "base64-encoded-data",
}

client.PSDK.SendPSDKDataDownlink(gatewaySN, downlinkData)

// 订阅PSDK负载状态
client.PSDK.SubscribePSDKStatus(gatewaySN, func(status *dji.PSDKStatus) {
    if status.Online {
        log.Printf("负载 %s 在线", status.PayloadIndex)
        log.Printf("状态数据: %+v", status.Status)
    } else {
        log.Printf("负载 %s 离线", status.PayloadIndex)
    }
})
```

### 媒体管理

DJI Dock 3的媒体管理主要包括：获取上传凭证、上传优先级管理、上传结果上报。

#### 完整的媒体上传流程

```go
func uploadMediaFiles(client *dji.Client, gatewaySN string, flightID string) {
    // 步骤1: 订阅凭证响应
    client.Media.SubscribeStorageConfig(gatewaySN, func(resp *dji.StorageConfigResponse) {
        if resp.Result != 0 {
            log.Printf("获取凭证失败，错误码: %d", resp.Result)
            return
        }
        
        log.Printf("收到上传凭证:")
        log.Printf("  Provider: %s", resp.Output.Provider) // ali/aws/minio
        log.Printf("  Bucket: %s", resp.Output.Bucket)
        log.Printf("  Region: %s", resp.Output.Region)
        log.Printf("  Endpoint: %s", resp.Output.Endpoint)
        log.Printf("  ObjectKeyPrefix: %s", resp.Output.ObjectKeyPrefix)
        
        // 使用凭证上传到云存储
        err := uploadToOSS(resp.Output, localFilePath)
        
        // 步骤4: 上报上传结果
        fileInfo := &dji.FileInfo{
            ObjectKey: resp.Output.ObjectKeyPrefix + "/photo_001.jpg",
            Path:      "media/2024/01",
            Name:      "photo_001.jpg",
            Ext: dji.FileExt{
                FlightID:        flightID,
                DroneModelKey:   "0-67-0",
                PayloadModelKey: "52-0-0",
                IsOriginal:      true,
            },
            Metadata: dji.FileMetadata{
                GimbalYawDegree:  -91.40,
                AbsoluteAltitude: 56.311,
                RelativeAltitude: 41.124,
                CreateTime:       "2024-01-10 16:04:20",
                ShootPosition: dji.ShootPosition{
                    Lat: 22.907809968,
                    Lng: 113.703482143,
                },
            },
        }
        
        if err != nil {
            log.Printf("上传失败: %v", err)
        } else {
            client.Media.ReportFileUploadCallback(gatewaySN, fileInfo)
        }
    })
    
    // 步骤2: 请求上传凭证
    client.Media.GetStorageConfig(gatewaySN)
    
    // 步骤3: 设置上传优先级（可选）
    client.Media.ReportHighestPriorityUpload(gatewaySN, flightID)
}
```

#### 获取上传临时凭证

```go
// 订阅凭证响应
client.Media.SubscribeStorageConfig(gatewaySN, func(resp *dji.StorageConfigResponse) {
    if resp.Result != 0 {
        log.Printf("获取凭证失败")
        return
    }
    
    // 凭证信息
    creds := resp.Output.Credentials
    log.Printf("AccessKeyID: %s", creds.AccessKeyID)
    log.Printf("AccessKeySecret: %s", creds.AccessKeySecret)
    log.Printf("SecurityToken: %s", creds.SecurityToken)
    log.Printf("过期时间: %d秒", creds.Expire)
    
    // 使用凭证上传文件到云存储
    // 支持阿里云OSS、AWS S3、MinIO
})

// 请求凭证
client.Media.GetStorageConfig(gatewaySN)
```

#### 媒体文件上传优先级管理

```go
// 上报当前优先级最高的任务
client.Media.ReportHighestPriorityUpload(gatewaySN, "flight-123")

// 设置某个任务为最高优先级上传
client.Media.SetUploadPrioritize(gatewaySN, "flight-123")
```

#### 上报上传结果

```go
// 上传完成后，上报上传结果
fileInfo := &dji.FileInfo{
    ObjectKey: "b4cfaae6-bd9d-4cd0-8472-63b608c3c581/photo_001.jpg",
    Path:      "media/2024/01",
    Name:      "photo_001.jpg",
    Ext: dji.FileExt{
        FlightID:        "flight-123",
        DroneModelKey:   "0-67-0",      // 飞行器型号
        PayloadModelKey: "52-0-0",      // 负载型号
        IsOriginal:      true,          // 是否为原图
    },
    Metadata: dji.FileMetadata{
        GimbalYawDegree:  -91.40,       // 云台偏航角
        AbsoluteAltitude: 56.311,       // 拍摄绝对高度
        RelativeAltitude: 41.124,       // 拍摄相对高度
        CreateTime:       "2024-01-10 16:04:20",
        ShootPosition: dji.ShootPosition{
            Lat: 22.907809968,          // 拍摄位置纬度
            Lng: 113.703482143,         // 拍摄位置经度
        },
    },
}

client.Media.ReportFileUploadCallback(gatewaySN, fileInfo)
```

#### 使用阿里云OSS上传示例

```go
import (
    "github.com/aliyun/aliyun-oss-go-sdk/oss"
)

func uploadToAliOSS(config dji.StorageConfigOutput, localFile string) error {
    // 创建OSSClient
    client, err := oss.New(
        config.Endpoint,
        config.Credentials.AccessKeyID,
        config.Credentials.AccessKeySecret,
        oss.SecurityToken(config.Credentials.SecurityToken),
    )
    if err != nil {
        return err
    }
    
    // 获取存储桶
    bucket, err := client.Bucket(config.Bucket)
    if err != nil {
        return err
    }
    
    // 上传文件
    objectKey := config.ObjectKeyPrefix + "/photo_001.jpg"
    err = bucket.PutObjectFromFile(objectKey, localFile)
    return err
}
```

## 完整应用示例

### 示例1：完整的任务执行流程

```go
package main

import (
    "log"
    "time"
    
    dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
    // 1. 创建客户端
    config := &dji.ClientConfig{
        Broker:   "tcp://mqtt.example.com:1883",
        ClientID: "my-client",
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
    
    gatewaySN := "your-gateway-sn"
    
    // 2. 订阅设备状态
    client.Device.SubscribeOSD(gatewaySN, func(osd *dji.OSDMessage) {
        log.Printf("电量: %v%%", osd.Data["battery_capacity"])
    })
    
    // 3. 订阅HMS告警
    client.HMS.SubscribeHMS(gatewaySN, func(hms *dji.HMSMessage) {
        for _, info := range hms.Data {
            if info.Level >= dji.HMSLevelWarning {
                log.Printf("告警: Key=%d, Level=%d", info.Key, info.Level)
            }
        }
    })
    
    // 4. 打开舱盖
    log.Println("打开舱盖...")
    client.RemoteCtrl.OpenCover(gatewaySN)
    time.Sleep(10 * time.Second)
    
    // 5. 飞行器开机
    log.Println("飞行器开机...")
    client.RemoteCtrl.DroneOpen(gatewaySN)
    time.Sleep(30 * time.Second)
    
    // 6. 下发航线任务
    log.Println("下发航线任务...")
    taskReq := &dji.FlightTaskPrepareRequest{
        FlightID:    "flight-" + dji.GenerateUUID(),
        ExecuteTime: time.Now().Add(2 * time.Minute).UnixMilli(),
        TaskType:    dji.TaskTypeScheduled,
        File: &dji.WaylineFile{
            URL:         "https://example.com/wayline.kmz",
            Fingerprint: "md5-hash",
        },
        RTHAltitude:          100,
        RTHMode:              dji.RTHModeFixed,
        OutOfControlAction:   dji.OutOfControlActionRTH,
        WaylinePrecisionType: dji.WaylinePrecisionRTK,
    }
    
    client.Wayline.PrepareTask(gatewaySN, taskReq)
    
    // 7. 订阅任务进度
    client.Wayline.SubscribeTaskProgress(gatewaySN, func(progress *dji.TaskProgressEvent) {
        log.Printf("任务进度: %d%%", progress.Output.Progress.Percent)
        
        if progress.Output.Status == dji.TaskStatusCompleted {
            log.Println("任务完成！")
        }
    })
    
    // 8. 执行任务
    log.Println("执行任务...")
    client.Wayline.ExecuteTask(gatewaySN, taskReq.FlightID, nil)
    
    // 9. 等待任务完成
    time.Sleep(30 * time.Minute)
    
    // 10. 关闭舱盖
    log.Println("关闭舱盖...")
    client.RemoteCtrl.CloseCover(gatewaySN)
    
    log.Println("任务流程完成！")
}
```

### 示例2：带AirSense的安全飞行

```go
func safeFlightWithAirSense(client *dji.Client, gatewaySN string) {
    // 启用AirSense
    client.AirSense.EnableAirSense(gatewaySN, true)
    
    // 监控空域
    client.AirSense.SubscribeAirSenseAlert(gatewaySN, func(alert *dji.AirSenseAlert) {
        if alert.AlertType == dji.AlertTypeCollision && alert.AlertLevel >= 2 {
            log.Printf("碰撞告警！立即返航")
            client.Wayline.ReturnHome(gatewaySN)
        }
    })
    
    // 执行任务...
}
```

### 示例3：限飞区飞行

```go
func flyInRestrictedArea(client *dji.Client, gatewaySN string) {
    // 1. 申请解禁
    unlockReq := &dji.UnlockRequest{
        FlightID: "flight-" + dji.GenerateUUID(),
        UnlockAreas: []dji.UnlockArea{
            {
                AreaID:    "area-001",
                Latitude:  22.5431,
                Longitude: 113.9520,
                Radius:    500,
                Height:    120,
                BeginTime: time.Now().UnixMilli(),
                EndTime:   time.Now().Add(2 * time.Hour).UnixMilli(),
            },
        },
    }
    
    client.FlySafe.RequestUnlock(gatewaySN, unlockReq)
    
    // 2. 等待审批
    approved := false
    client.FlySafe.SubscribeUnlockStatus(gatewaySN, func(status *dji.UnlockStatus) {
        if status.Status == dji.UnlockStatusApproved {
            approved = true
            log.Println("解禁已批准，可以开始飞行")
        }
    })
    
    // 3. 等待批准后执行任务
    for !approved {
        time.Sleep(5 * time.Second)
    }
    
    // 4. 执行任务...
}
```

## 性能优化建议

### 1. 连接池管理

对于多机场场景，建议使用连接池：

```go
type ClientPool struct {
    clients map[string]*dji.Client
    mu      sync.RWMutex
}

func (p *ClientPool) GetClient(gatewaySN string) *dji.Client {
    p.mu.RLock()
    defer p.mu.RUnlock()
    return p.clients[gatewaySN]
}
```

### 2. 消息批处理

批量处理消息可以提高效率：

```go
type MessageBatcher struct {
    messages []interface{}
    mu       sync.Mutex
    ticker   *time.Ticker
}

func (b *MessageBatcher) Add(msg interface{}) {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.messages = append(b.messages, msg)
}

func (b *MessageBatcher) Flush() {
    b.mu.Lock()
    defer b.mu.Unlock()
    // 批量处理消息
    b.messages = b.messages[:0]
}
```

### 3. 错误重试

实现指数退避重试：

```go
func retryWithBackoff(fn func() error, maxRetries int) error {
    for i := 0; i < maxRetries; i++ {
        if err := fn(); err == nil {
            return nil
        }
        time.Sleep(time.Duration(1<<uint(i)) * time.Second)
    }
    return fmt.Errorf("max retries exceeded")
}
```

## 故障排查

### 问题1：MQTT连接频繁断开

**可能原因:**
1. 网络不稳定
2. Keep-alive时间设置不当
3. 防火墙限制

**解决方案:**
```go
config := &dji.ClientConfig{
    Broker:   "tcp://mqtt.example.com:1883",
    ClientID: "my-client",
    Username: "username",
    Password: "password",
    // 增加keep-alive时间
    // 实现自动重连
}
```

### 问题2：任务执行失败

**排查步骤:**
1. 检查设备状态（电量、GPS信号）
2. 检查航线文件是否正确
3. 查看HMS告警
4. 检查任务参数

### 问题3：直播延迟高

**优化方案:**
1. 降低直播清晰度
2. 使用WebRTC协议
3. 优化网络带宽
4. 检查服务器性能
