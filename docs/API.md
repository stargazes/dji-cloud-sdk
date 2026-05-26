# DJI Dock 3 SDK API 文档

## 目录

- [客户端](#客户端)
- [设备管理](#设备管理)
- [航线管理](#航线管理)
- [直播功能](#直播功能)
- [媒体管理](#媒体管理)
- [HMS健康管理](#hms健康管理)
- [固件升级](#固件升级)
- [远程日志](#远程日志)
- [配置管理](#配置管理)
- [指令飞行](#指令飞行)
- [自定义飞行区](#自定义飞行区)
- [远程控制](#远程控制)
- [组织管理](#组织管理)
- [远程解禁](#远程解禁)
- [AirSense空域感知](#airsense空域感知)
- [PSDK负载管理](#psdk负载管理)

## 客户端

### NewClient

创建新的DJI Dock 3客户端。

```go
func NewClient(config *ClientConfig) (*Client, error)
```

**参数:**
- `config`: 客户端配置

**返回:**
- `*Client`: 客户端实例
- `error`: 错误信息

**示例:**
```go
config := &dji.ClientConfig{
    Broker:   "tcp://mqtt.example.com:1883",
    ClientID: "my-client-id",
    Username: "username",
    Password: "password",
}

client, err := dji.NewClient(config)
```

### Connect

连接到MQTT服务器。

```go
func (c *Client) Connect() error
```

### Disconnect

断开MQTT连接。

```go
func (c *Client) Disconnect()
```

## 设备管理

### SubscribeOSD

订阅设备OSD数据（定频上报，0.5Hz）。

```go
func (s *DeviceService) SubscribeOSD(deviceSN string, handler OSDHandler) error
```

**参数:**
- `deviceSN`: 设备序列号
- `handler`: OSD消息处理函数

**示例:**
```go
client.Device.SubscribeOSD(gatewaySN, func(osd *dji.OSDMessage) {
    log.Printf("收到OSD数据: %+v", osd.Data)
})
```

### SubscribeState

订阅设备State数据（状态变化时上报）。

```go
func (s *DeviceService) SubscribeState(deviceSN string, handler StateHandler) error
```

### SetProperty

设置设备属性。

```go
func (s *DeviceService) SetProperty(gatewaySN string, properties PropertySetData) error
```

**示例:**
```go
client.Device.SetProperty(gatewaySN, dji.PropertySetData{
    "battery_store_mode": 2, // 待命模式
})
```

### UpdateTopology

更新设备拓扑（设备上下线）。

```go
func (s *DeviceService) UpdateTopology(gatewaySN string, topoData *UpdateTopoData) error
```

## 航线管理

### PrepareTask

下发航线任务。

```go
func (s *WaylineService) PrepareTask(gatewaySN string, req *FlightTaskPrepareRequest) error
```

**参数:**
- `gatewaySN`: 网关设备序列号
- `req`: 任务准备请求

**示例:**
```go
taskReq := &dji.FlightTaskPrepareRequest{
    FlightID:    "flight-123",
    ExecuteTime: time.Now().Add(5 * time.Minute).UnixMilli(),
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
```

### ExecuteTask

执行任务。

```go
func (s *WaylineService) ExecuteTask(gatewaySN string, flightID string, multiDockTask *MultiDockTask) error
```

### PauseTask

暂停任务。

```go
func (s *WaylineService) PauseTask(gatewaySN string) error
```

### RecoveryTask

恢复任务。

```go
func (s *WaylineService) RecoveryTask(gatewaySN string) error
```

### UndoTask

取消任务。

```go
func (s *WaylineService) UndoTask(gatewaySN string, flightIDs []string) error
```

### ReturnHome

一键返航。

```go
func (s *WaylineService) ReturnHome(gatewaySN string) error
```

### CancelReturnHome

取消返航。

```go
func (s *WaylineService) CancelReturnHome(gatewaySN string) error
```

### SubscribeTaskProgress

订阅任务进度。

```go
func (s *WaylineService) SubscribeTaskProgress(gatewaySN string, handler func(*TaskProgressEvent)) error
```

**示例:**
```go
client.Wayline.SubscribeTaskProgress(gatewaySN, func(progress *dji.TaskProgressEvent) {
    log.Printf("任务进度: %d%%", progress.Output.Progress.Percent)
})
```

## 直播功能

### StartLive

开始直播。

```go
func (s *LiveService) StartLive(gatewaySN string, req *StartLiveRequest) error
```

**支持的协议:**
- RTMP
- GB28181
- WebRTC (WHIP)

**示例:**
```go
// RTMP直播
rtmpURL := dji.BuildRTMPURL("192.168.1.100", 1935, "live", "stream1")
videoID := dji.BuildVideoID(droneSN, 39, 0, 7, 0)

liveReq := &dji.StartLiveRequest{
    URLType:      dji.LiveURLTypeRTMP,
    URL:          rtmpURL,
    VideoID:      videoID,
    VideoQuality: dji.LiveQualityHD,
}

client.Live.StartLive(gatewaySN, liveReq)
```

### StopLive

停止直播。

```go
func (s *LiveService) StopLive(gatewaySN string, videoID string) error
```

### ChangeLiveCamera

切换直播相机。

```go
func (s *LiveService) ChangeLiveCamera(gatewaySN string, videoID string, cameraPosition CameraPosition) error
```

### ChangeLiveLens

设置直播镜头。

```go
func (s *LiveService) ChangeLiveLens(gatewaySN string, videoType VideoType) error
```

**镜头类型:**
- `VideoTypeNormal`: 默认
- `VideoTypeWide`: 广角
- `VideoTypeZoom`: 变焦
- `VideoTypeIR`: 红外

### SetLiveQuality

设置直播清晰度。

```go
func (s *LiveService) SetLiveQuality(gatewaySN string, videoID string, quality LiveQuality) error
```

**清晰度选项:**
- `LiveQualityAdaptive`: 自适应
- `LiveQualitySmooth`: 流畅 (960×540, 512Kbps)
- `LiveQualitySD`: 标清 (1280×720, 1Mbps)
- `LiveQualityHD`: 高清 (1280×720, 1.5Mbps)
- `LiveQualityUHD`: 超清 (1920×1080, 3Mbps)

## 媒体管理

### ReportMediaPriorityUpload

媒体文件上传优先级上报。

```go
func (s *MediaService) ReportMediaPriorityUpload(gatewaySN string, req *MediaPriorityUploadRequest) error
```

**参数:**
- `gatewaySN`: 网关设备序列号
- `req`: 优先级上报请求

**示例:**
```go
priorityReq := &dji.MediaPriorityUploadRequest{
    FlightID: "flight-123",
    Files: []dji.MediaFileInfo{
        {
            Fingerprint: "md5-hash-1",
            ObjectKey:   "media/2024/photo_001.jpg",
        },
    },
}

client.Media.ReportMediaPriorityUpload(gatewaySN, priorityReq)
```

### SetMediaHighestPriorityUpload

调整上传的文件为最高优先级。

```go
func (s *MediaService) SetMediaHighestPriorityUpload(gatewaySN string, req *MediaHighestPriorityUploadRequest) error
```

**示例:**
```go
highestReq := &dji.MediaHighestPriorityUploadRequest{
    FlightID: "flight-123",
    Files: []dji.MediaFileInfo{
        {
            Fingerprint: "md5-hash-1",
            ObjectKey:   "media/2024/photo_001.jpg",
        },
    },
}

client.Media.SetMediaHighestPriorityUpload(gatewaySN, highestReq)
```

### GetUploadCredentials

获取上传临时凭证。

```go
func (s *MediaService) GetUploadCredentials(gatewaySN string, req *UploadCredentialsRequest) error
```

**示例:**
```go
credsReq := &dji.UploadCredentialsRequest{
    Bucket: "my-bucket",
    Region: "cn-hangzhou",
    Credentials: []dji.MediaFileInfo{
        {
            Fingerprint: "md5-hash-1",
            ObjectKey:   "media/2024/photo_001.jpg",
        },
    },
}

client.Media.GetUploadCredentials(gatewaySN, credsReq)
```

### ReportMediaUploadResult

媒体文件上传结果上报。

```go
func (s *MediaService) ReportMediaUploadResult(gatewaySN string, req *MediaUploadCallbackRequest) error
```

**示例:**
```go
resultReq := &dji.MediaUploadCallbackRequest{
    Result: dji.MediaUploadResult{
        Fingerprint: "md5-hash-1",
        ObjectKey:   "media/2024/photo_001.jpg",
        Status:      0, // 0:成功, 1:失败
    },
}

client.Media.ReportMediaUploadResult(gatewaySN, resultReq)
```

### SubscribeUploadCredentials

订阅上传临时凭证响应。

```go
func (s *MediaService) SubscribeUploadCredentials(gatewaySN string, handler func(*UploadCredentialsResponse)) error
```

**示例:**
```go
client.Media.SubscribeUploadCredentials(gatewaySN, func(creds *dji.UploadCredentialsResponse) {
    log.Printf("收到上传凭证:")
    log.Printf("  Bucket: %s", creds.Bucket)
    log.Printf("  Endpoint: %s", creds.Endpoint)
    log.Printf("  ObjectKey: %s", creds.ObjectKey)
    
    // 使用凭证上传文件到云存储
})
```

## HMS健康管理

### SubscribeHMS

订阅HMS消息。

```go
func (s *HMSService) SubscribeHMS(gatewaySN string, handler func(*HMSMessage)) error
```

**示例:**
```go
client.HMS.SubscribeHMS(gatewaySN, func(hms *dji.HMSMessage) {
    for _, info := range hms.Data {
        log.Printf("HMS告警: Level=%d, Key=%d", info.Level, info.Key)
    }
})
```

## 固件升级

### UpgradeFirmware

升级固件。

```go
func (s *FirmwareService) UpgradeFirmware(gatewaySN string, req *FirmwareUpgradeRequest) error
```

### CancelFirmwareUpgrade

取消固件升级。

```go
func (s *FirmwareService) CancelFirmwareUpgrade(gatewaySN string) error
```

### ConsistencyUpgrade

一致性升级。

```go
func (s *FirmwareService) ConsistencyUpgrade(gatewaySN string) error
```

## 远程日志

### RequestLogUpload

请求日志上传。

```go
func (s *RemoteLogService) RequestLogUpload(gatewaySN string, req *LogUploadRequest) error
```

### CancelLogUpload

取消日志上传。

```go
func (s *RemoteLogService) CancelLogUpload(gatewaySN string) error
```

## 配置管理

### UpdateConfig

更新配置。

```go
func (s *ConfigService) UpdateConfig(gatewaySN string, req *ConfigUpdateRequest) error
```

### UpdateNTPConfig

更新NTP服务器配置。

```go
func (s *ConfigService) UpdateNTPConfig(gatewaySN string, ntpServerURL string) error
```

## 指令飞行

### DroneControl

飞行器控制。

```go
func (s *DRCService) DroneControl(gatewaySN string, data *DroneControlData) error
```

### SubscribeDRCUp

订阅DRC上行消息。

```go
func (s *DRCService) SubscribeDRCUp(gatewaySN string, handler func(*DRCResponse)) error
```

## 自定义飞行区

### UpdateCustomFlyRegion

更新自定义飞行区。

```go
func (s *FlyRegionService) UpdateCustomFlyRegion(gatewaySN string, req *CustomFlyRegionRequest) error
```

### SyncCustomFlyRegion

同步自定义飞行区。

```go
func (s *FlyRegionService) SyncCustomFlyRegion(gatewaySN string) error
```

## 远程控制

### OpenCover / CloseCover

打开/关闭舱盖。

```go
func (s *RemoteCtrlService) OpenCover(gatewaySN string) error
func (s *RemoteCtrlService) CloseCover(gatewaySN string) error
```

### DroneOpen / DroneClose

飞行器开机/关机。

```go
func (s *RemoteCtrlService) DroneOpen(gatewaySN string) error
func (s *RemoteCtrlService) DroneClose(gatewaySN string) error
```

### ChargeOpen / ChargeClose

开始/停止充电。

```go
func (s *RemoteCtrlService) ChargeOpen(gatewaySN string) error
func (s *RemoteCtrlService) ChargeClose(gatewaySN string) error
```

### SetSupplementLight

设置补光灯。

```go
func (s *RemoteCtrlService) SetSupplementLight(gatewaySN string, enable bool) error
```

### SetBatteryStoreMode

设置电池运行模式。

```go
func (s *RemoteCtrlService) SetBatteryStoreMode(gatewaySN string, mode int) error
```

**模式:**
- `1`: 计划模式（电量保持55%-60%，电池寿命较长）
- `2`: 待命模式（电量保持90%-95%，电池寿命较短）

### SetAlarmState

设置机场声光报警状态。

```go
func (s *RemoteCtrlService) SetAlarmState(gatewaySN string, enable bool) error
```


## 组织管理

### BindDevices

绑定设备到组织。

```go
func (s *OrganizationService) BindDevices(gatewaySN string, req *BindDevicesRequest) error
```

**参数:**
- `gatewaySN`: 网关设备序列号
- `req`: 绑定请求

**示例:**
```go
bindReq := &dji.BindDevicesRequest{
    BindDevices: []dji.BindDevice{
        {
            SN:                 "gateway-sn-123",
            DeviceCallsign:     "Dock-001",
            DeviceModelKey:     "0-67-0",
            OrganizationID:     "org-123",
            DeviceBindingCode:  "binding-code-123",
        },
    },
}

client.Organization.BindDevices(gatewaySN, bindReq)
```

### UnbindDevices

解绑设备。

```go
func (s *OrganizationService) UnbindDevices(gatewaySN string, deviceSNs []string) error
```

**参数:**
- `gatewaySN`: 网关设备序列号
- `deviceSNs`: 要解绑的设备序列号列表

**示例:**
```go
client.Organization.UnbindDevices(gatewaySN, []string{"device-sn-1", "device-sn-2"})
```

## 远程解禁

### RequestUnlock

申请飞行区解禁。

```go
func (s *FlySafeService) RequestUnlock(gatewaySN string, req *UnlockRequest) error
```

**参数:**
- `gatewaySN`: 网关设备序列号
- `req`: 解禁申请请求

**示例:**
```go
unlockReq := &dji.UnlockRequest{
    FlightID: "flight-123",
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
```

### QueryUnlockStatus

查询解禁状态。

```go
func (s *FlySafeService) QueryUnlockStatus(gatewaySN string, flightID string) error
```

**示例:**
```go
client.FlySafe.QueryUnlockStatus(gatewaySN, "flight-123")
```

### CancelUnlock

取消解禁。

```go
func (s *FlySafeService) CancelUnlock(gatewaySN string, flightID string) error
```

### SubscribeUnlockStatus

订阅解禁状态更新。

```go
func (s *FlySafeService) SubscribeUnlockStatus(gatewaySN string, handler func(*UnlockStatus)) error
```

**解禁状态:**
- `UnlockStatusPending` (0): 待审核
- `UnlockStatusApproved` (1): 已批准
- `UnlockStatusRejected` (2): 已拒绝
- `UnlockStatusExpired` (3): 已过期

**示例:**
```go
client.FlySafe.SubscribeUnlockStatus(gatewaySN, func(status *dji.UnlockStatus) {
    switch status.Status {
    case dji.UnlockStatusApproved:
        log.Printf("解禁已批准，任务ID: %s", status.FlightID)
    case dji.UnlockStatusRejected:
        log.Printf("解禁被拒绝，原因: %s", status.Reason)
    }
})
```

## AirSense空域感知

### SubscribeAirSenseData

订阅AirSense数据。

```go
func (s *AirSenseService) SubscribeAirSenseData(gatewaySN string, handler func(*AirSenseData)) error
```

**示例:**
```go
client.AirSense.SubscribeAirSenseData(gatewaySN, func(data *dji.AirSenseData) {
    log.Printf("检测到 %d 架飞行器", len(data.Aircrafts))
    for _, aircraft := range data.Aircrafts {
        log.Printf("ICAO: %s, 距离: %.2fm, 威胁等级: %d", 
            aircraft.ICAO, aircraft.Distance, aircraft.ThreatLevel)
    }
})
```

### SubscribeAirSenseAlert

订阅AirSense告警。

```go
func (s *AirSenseService) SubscribeAirSenseAlert(gatewaySN string, handler func(*AirSenseAlert)) error
```

**告警类型:**
- `AlertTypeApproach` (1): 接近告警
- `AlertTypeCollision` (2): 碰撞告警

**威胁等级:**
- `ThreatLevelNone` (0): 无威胁
- `ThreatLevelLow` (1): 低威胁
- `ThreatLevelMedium` (2): 中威胁
- `ThreatLevelHigh` (3): 高威胁

**示例:**
```go
client.AirSense.SubscribeAirSenseAlert(gatewaySN, func(alert *dji.AirSenseAlert) {
    if alert.AlertType == dji.AlertTypeCollision {
        log.Printf("碰撞告警！目标ICAO: %s, 距离: %.2fm", 
            alert.Target.ICAO, alert.Target.Distance)
    }
})
```

### EnableAirSense

启用或禁用AirSense。

```go
func (s *AirSenseService) EnableAirSense(gatewaySN string, enable bool) error
```

**示例:**
```go
// 启用AirSense
client.AirSense.EnableAirSense(gatewaySN, true)

// 禁用AirSense
client.AirSense.EnableAirSense(gatewaySN, false)
```

## PSDK负载管理

### SendPSDKCommand

发送PSDK命令到负载设备。

```go
func (s *PSDKService) SendPSDKCommand(gatewaySN string, cmd *PSDKCommand) error
```

**参数:**
- `gatewaySN`: 网关设备序列号
- `cmd`: PSDK命令

**示例:**
```go
cmd := &dji.PSDKCommand{
    PayloadIndex: "39-0-0", // 负载索引
    Command:      "take_photo",
    Params: map[string]interface{}{
        "mode": "single",
    },
}

client.PSDK.SendPSDKCommand(gatewaySN, cmd)
```

### SendPSDKDataDownlink

发送PSDK下行数据。

```go
func (s *PSDKService) SendPSDKDataDownlink(gatewaySN string, data *PSDKDataDownlink) error
```

**示例:**
```go
data := &dji.PSDKDataDownlink{
    PayloadIndex: "39-0-0",
    Data:         "base64-encoded-data",
}

client.PSDK.SendPSDKDataDownlink(gatewaySN, data)
```

### SubscribePSDKDataUplink

订阅PSDK上行数据。

```go
func (s *PSDKService) SubscribePSDKDataUplink(gatewaySN string, handler func(*PSDKDataUplink)) error
```

**示例:**
```go
client.PSDK.SubscribePSDKDataUplink(gatewaySN, func(data *dji.PSDKDataUplink) {
    log.Printf("收到PSDK上行数据，负载: %s", data.PayloadIndex)
    // 处理Base64编码的数据
})
```

### SubscribePSDKStatus

订阅PSDK负载状态。

```go
func (s *PSDKService) SubscribePSDKStatus(gatewaySN string, handler func(*PSDKStatus)) error
```

**示例:**
```go
client.PSDK.SubscribePSDKStatus(gatewaySN, func(status *dji.PSDKStatus) {
    if status.Online {
        log.Printf("负载 %s 在线", status.PayloadIndex)
    } else {
        log.Printf("负载 %s 离线", status.PayloadIndex)
    }
})
```
