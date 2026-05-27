# DRC (指令飞行) API 文档

## 概述

DRC（Drone Remote Control，指令飞行）模块提供了对DJI Dock 3飞行器的远程控制功能，包括飞行控制、相机控制、云台控制等40+个API接口。

## 模块结构

DRC模块包含以下三类API：

1. **Service APIs (服务接口)** - 通过 `thing/product/{sn}/services` Topic发送
2. **DRC专用APIs** - 通过 `thing/product/{sn}/drc/down` Topic发送
3. **Event APIs (事件接口)** - 通过 `thing/product/{sn}/events` Topic接收

## 常量定义

### DRC连接状态
```go
const (
    DRCStateDisconnected = 0 // 未连接
    DRCStateConnecting   = 1 // 连接中
    DRCStateConnected    = 2 // 已连接
)
```

### DRC模式
```go
const (
    DRCModeA = 0 // A模式
    DRCModeB = 1 // B模式
    DRCModeC = 2 // C模式
)
```

### 相机模式
```go
const (
    CameraModePhoto = 0 // 拍照模式
    CameraModeVideo = 1 // 录像模式
)
```

### 相机类型
```go
const (
    CameraTypeWide   = "wide"   // 广角
    CameraTypeZoom   = "zoom"   // 变焦
    CameraTypeIR     = "ir"     // 红外
    CameraTypeNormal = "normal" // 普通
)
```

### 云台模式
```go
const (
    GimbalModeFree = 0 // 自由模式
    GimbalModeFPV  = 1 // FPV模式
    GimbalModeYaw  = 2 // YAW跟随模式
)
```

## Service APIs (服务接口)

### 1. 控制权管理

#### FlightAuthorityGrab - 抢夺飞行控制权
```go
err := client.DRC.FlightAuthorityGrab(gatewaySN)
```
抢夺飞行器的飞行控制权，获取控制权后才能进行飞行控制操作。

#### PayloadAuthorityGrab - 抢夺负载控制权
```go
err := client.DRC.PayloadAuthorityGrab(gatewaySN)
```
抢夺飞行器负载（相机、云台等）的控制权。

### 2. DRC模式管理

#### DRCModeEnter - 进入DRC模式
```go
err := client.DRC.DRCModeEnter(gatewaySN, dji.DRCModeA)
```
进入DRC模式，参数：
- `gatewaySN`: 网关设备序列号
- `mode`: DRC模式 (0:A模式, 1:B模式, 2:C模式)

#### DRCModeExit - 退出DRC模式
```go
err := client.DRC.DRCModeExit(gatewaySN)
```
退出DRC模式，释放控制权。

### 3. 飞行控制

#### TakeoffToPoint - 一键起飞到目标点
```go
req := &dji.TakeoffToPointRequest{
    TargetLatitude:  22.5431,  // 目标纬度
    TargetLongitude: 113.9520, // 目标经度
    TargetHeight:    50.0,     // 目标高度(米)
    SecurityHeight:  20.0,     // 安全起飞高度(米)
    MaxSpeed:        5.0,      // 最大速度(m/s)
    RthAltitude:     100.0,    // 返航高度(米)
}
err := client.DRC.TakeoffToPoint(gatewaySN, req)
```
一键起飞并飞往指定目标点。

#### FlyToPoint - 飞向目标点
```go
req := &dji.FlyToPointRequest{
    TargetLatitude:  22.5435,  // 目标纬度
    TargetLongitude: 113.9525, // 目标经度
    TargetHeight:    60.0,     // 目标高度(米)
    MaxSpeed:        8.0,      // 最大速度(m/s)
}
err := client.DRC.FlyToPoint(gatewaySN, req)
```
控制飞行器飞往指定目标点。

### 4. 相机控制

#### CameraModeSet - 设置相机模式
```go
err := client.DRC.CameraModeSet(gatewaySN, dji.CameraTypeWide, dji.CameraModePhoto)
```
设置相机工作模式（拍照或录像）。

#### CameraPhotoTake - 拍照
```go
err := client.DRC.CameraPhotoTake(gatewaySN, dji.CameraTypeWide)
```
控制相机拍照。

#### CameraRecordingStart - 开始录像
```go
err := client.DRC.CameraRecordingStart(gatewaySN, dji.CameraTypeWide)
```
开始录像。

#### CameraRecordingStop - 停止录像
```go
err := client.DRC.CameraRecordingStop(gatewaySN, dji.CameraTypeWide)
```
停止录像。

#### CameraAim - 相机瞄准
```go
req := &dji.CameraAimRequest{
    CameraType:      dji.CameraTypeWide,
    Locked:          1,      // 是否锁定(0:否, 1:是)
    X:               0.5,    // 屏幕X坐标(0~1)
    Y:               0.5,    // 屏幕Y坐标(0~1)
    TargetLatitude:  22.5432,
    TargetLongitude: 113.9522,
    TargetHeight:    10.0,
}
err := client.DRC.CameraAim(gatewaySN, req)
```
控制相机瞄准指定目标。

#### CameraFocalLengthSet - 设置相机焦距
```go
err := client.DRC.CameraFocalLengthSet(gatewaySN, dji.CameraTypeZoom, 5.0)
```
设置变焦相机的焦距。

### 5. 云台控制

#### GimbalReset - 云台复位
```go
err := client.DRC.GimbalReset(gatewaySN, "0-0", 0)
```
云台复位到初始位置。参数：
- `payloadIndex`: 负载索引（如 "0-0"）
- `resetMode`: 复位模式

#### GimbalRotate - 云台旋转
```go
req := &dji.GimbalRotateRequest{
    PayloadIndex: "0-0",
    Pitch:        -30.0,  // 俯仰角度
    Roll:         0.0,    // 横滚角度
    Yaw:          45.0,   // 偏航角度
    PitchSpeed:   10.0,   // 俯仰速度
    RollSpeed:    0.0,    // 横滚速度
    YawSpeed:     10.0,   // 偏航速度
    Duration:     2.0,    // 持续时间(秒)
}
err := client.DRC.GimbalRotate(gatewaySN, req)
```
控制云台旋转到指定角度。

#### GimbalModeSet - 设置云台模式
```go
err := client.DRC.GimbalModeSet(gatewaySN, "0-0", dji.GimbalModeFree)
```
设置云台工作模式。

### 6. 负载控制

#### PayloadCommandSend - 发送负载指令
```go
err := client.DRC.PayloadCommandSend(gatewaySN, "0-0", "custom_command")
```
向PSDK负载发送自定义指令。

## DRC专用APIs

这些API通过 `thing/product/{sn}/drc/down` Topic发送。

### StickControl - 虚拟摇杆控制
```go
req := &dji.StickControlRequest{
    X: 0.5,  // 左右控制量(-1~1)
    Y: 0.3,  // 前后控制量(-1~1)
    H: 0.2,  // 高度控制量(-1~1)
    W: 0.0,  // 偏航控制量(-1~1)
}
err := client.DRC.StickControl(gatewaySN, req)
```
使用虚拟摇杆控制飞行器。

### DroneControl - 飞行器控制
```go
req := &dji.DroneControlRequest{
    Seq: 1,    // 序列号
    X:   0.0,  // X轴控制量
    Y:   0.0,  // Y轴控制量
    H:   0.0,  // 高度控制量
    W:   0.0,  // 偏航控制量
}
err := client.DRC.DroneControl(gatewaySN, req)
```
直接控制飞行器的飞行参数。

### DroneEmergencyStop - 飞行器紧急停止
```go
err := client.DRC.DroneEmergencyStop(gatewaySN)
```
紧急停止飞行器，立即悬停。

### HeartBeat - 心跳
```go
err := client.DRC.HeartBeat(gatewaySN)
```
发送心跳保持DRC连接。建议每秒发送一次。

### HSIInfoPush - HSI信息推送控制
```go
err := client.DRC.HSIInfoPush(gatewaySN, true)
```
启用或禁用HSI（水平态势指示器）信息推送。

### DelayInfoPush - 延迟信息推送控制
```go
err := client.DRC.DelayInfoPush(gatewaySN, true)
```
启用或禁用延迟信息推送。

### OSDInfoPush - OSD信息推送控制
```go
err := client.DRC.OSDInfoPush(gatewaySN, true)
```
启用或禁用OSD（屏幕显示）信息推送。

## Event APIs (事件接口)

这些事件通过 `thing/product/{sn}/events` Topic接收。

### SubscribeObstacleAvoidanceNotify - 订阅避障通知
```go
err := client.DRC.SubscribeObstacleAvoidanceNotify(gatewaySN, func(notify *dji.ObstacleAvoidanceNotify) {
    fmt.Printf("避障通知: 方向=%s, 距离=%.2f米\n", notify.Direction, notify.Distance)
})
```
接收飞行器避障事件通知。

### SubscribeFlyToPointProgress - 订阅飞向目标点进度
```go
err := client.DRC.SubscribeFlyToPointProgress(gatewaySN, func(progress *dji.FlyToPointProgress) {
    fmt.Printf("进度=%d%%, 当前位置=(%.6f, %.6f, %.2f)\n",
        progress.Progress,
        progress.CurrentLatitude, progress.CurrentLongitude, progress.CurrentHeight)
})
```
接收飞向目标点的进度更新。

### SubscribeTakeoffToPointProgress - 订阅一键起飞进度
```go
err := client.DRC.SubscribeTakeoffToPointProgress(gatewaySN, func(progress *dji.TakeoffToPointProgress) {
    fmt.Printf("起飞进度=%d%%\n", progress.Progress)
})
```
接收一键起飞的进度更新。

### SubscribeDRCStatusNotify - 订阅DRC状态通知
```go
err := client.DRC.SubscribeDRCStatusNotify(gatewaySN, func(notify *dji.DRCStatusNotify) {
    fmt.Printf("DRC状态: %d\n", notify.Status)
})
```
接收DRC连接状态变化通知。

### SubscribeJoystickInvalidNotify - 订阅摇杆失效通知
```go
err := client.DRC.SubscribeJoystickInvalidNotify(gatewaySN, func(notify *dji.JoystickInvalidNotify) {
    fmt.Printf("摇杆失效: %s\n", notify.Reason)
})
```
接收虚拟摇杆失效通知。

### SubscribeCameraPhotoTakeProgress - 订阅拍照进度
```go
err := client.DRC.SubscribeCameraPhotoTakeProgress(gatewaySN, func(progress *dji.CameraPhotoTakeProgress) {
    fmt.Printf("拍照进度: %d%%\n", progress.Progress)
})
```
接收拍照操作的进度更新。

### SubscribeDRCUp - 订阅DRC上行消息
```go
err := client.DRC.SubscribeDRCUp(gatewaySN, func(client mqtt.Client, msg mqtt.Message) {
    fmt.Printf("收到DRC上行消息: %s\n", string(msg.Payload()))
})
```
订阅所有DRC上行消息（原始MQTT消息）。

## 完整使用示例

```go
package main

import (
    "fmt"
    "log"
    "time"
    
    dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
    // 1. 创建客户端
    config := &dji.ClientConfig{
        Broker:   "tcp://localhost:1883",
        ClientID: "drc-client",
        Username: "admin",
        Password: "password",
    }
    
    client, err := dji.NewClient(config)
    if err != nil {
        log.Fatal(err)
    }
    
    // 2. 连接
    if err := client.Connect(); err != nil {
        log.Fatal(err)
    }
    defer client.Disconnect()
    
    gatewaySN := "your-gateway-sn"
    
    // 3. 订阅事件
    client.DRC.SubscribeDRCStatusNotify(gatewaySN, func(notify *dji.DRCStatusNotify) {
        fmt.Printf("DRC状态: %d\n", notify.Status)
    })
    
    client.DRC.SubscribeFlyToPointProgress(gatewaySN, func(progress *dji.FlyToPointProgress) {
        fmt.Printf("飞行进度: %d%%\n", progress.Progress)
    })
    
    // 4. 抢夺控制权
    if err := client.DRC.FlightAuthorityGrab(gatewaySN); err != nil {
        log.Fatal(err)
    }
    time.Sleep(2 * time.Second)
    
    // 5. 进入DRC模式
    if err := client.DRC.DRCModeEnter(gatewaySN, dji.DRCModeA); err != nil {
        log.Fatal(err)
    }
    time.Sleep(2 * time.Second)
    
    // 6. 一键起飞
    takeoffReq := &dji.TakeoffToPointRequest{
        TargetLatitude:  22.5431,
        TargetLongitude: 113.9520,
        TargetHeight:    50.0,
        SecurityHeight:  20.0,
        MaxSpeed:        5.0,
        RthAltitude:     100.0,
    }
    if err := client.DRC.TakeoffToPoint(gatewaySN, takeoffReq); err != nil {
        log.Fatal(err)
    }
    
    // 7. 等待起飞完成
    time.Sleep(30 * time.Second)
    
    // 8. 拍照
    client.DRC.CameraModeSet(gatewaySN, dji.CameraTypeWide, dji.CameraModePhoto)
    time.Sleep(1 * time.Second)
    client.DRC.CameraPhotoTake(gatewaySN, dji.CameraTypeWide)
    
    // 9. 退出DRC模式
    time.Sleep(5 * time.Second)
    client.DRC.DRCModeExit(gatewaySN)
}
```

## API列表总结

### Service APIs (23个)
1. FlightAuthorityGrab - 抢夺飞行控制权
2. PayloadAuthorityGrab - 抢夺负载控制权
3. DRCModeEnter - 进入DRC模式
4. DRCModeExit - 退出DRC模式
5. TakeoffToPoint - 一键起飞
6. FlyToPoint - 飞向目标点
7. CameraModeSet - 设置相机模式
8. CameraPhotoTake - 拍照
9. CameraRecordingStart - 开始录像
10. CameraRecordingStop - 停止录像
11. CameraAim - 相机瞄准
12. CameraFocalLengthSet - 设置相机焦距
13. GimbalReset - 云台复位
14. GimbalRotate - 云台旋转
15. GimbalModeSet - 设置云台模式
16. PayloadCommandSend - 发送负载指令

### DRC专用APIs (7个)
17. StickControl - 虚拟摇杆控制
18. DroneControl - 飞行器控制
19. DroneEmergencyStop - 飞行器紧急停止
20. HeartBeat - 心跳
21. HSIInfoPush - HSI信息推送控制
22. DelayInfoPush - 延迟信息推送控制
23. OSDInfoPush - OSD信息推送控制

### Event APIs (6个)
24. SubscribeObstacleAvoidanceNotify - 订阅避障通知
25. SubscribeFlyToPointProgress - 订阅飞向目标点进度
26. SubscribeTakeoffToPointProgress - 订阅一键起飞进度
27. SubscribeDRCStatusNotify - 订阅DRC状态通知
28. SubscribeJoystickInvalidNotify - 订阅摇杆失效通知
29. SubscribeCameraPhotoTakeProgress - 订阅拍照进度

**总计: 29个公开API方法**

## 注意事项

1. **控制权管理**: 在进行任何DRC操作前，必须先抢夺飞行控制权和负载控制权
2. **DRC模式**: 必须先进入DRC模式才能进行飞行控制
3. **心跳机制**: 建议每秒发送一次心跳以保持DRC连接
4. **事件订阅**: 建议在执行操作前先订阅相关事件，以便接收状态更新
5. **错误处理**: 所有API调用都应检查返回的错误
6. **Topic路径**: Service APIs使用 `services` Topic，DRC专用APIs使用 `drc/down` Topic
7. **序列号**: 所有API都需要提供正确的网关设备序列号(gatewaySN)

## 参考文档

- [DJI Dock 3 官方文档](https://developer.dji.com/doc/cloud-api-tutorial/cn/)
- [MQTT协议规范](https://mqtt.org/)
