# DJI Dock 3 Cloud API SDK for Go

这是一个基于Go语言开发的DJI Dock 3上云API SDK，用于集成大疆机场的云端控制功能。

## 功能特性

### 核心功能
- ✅ MQTT连接管理
- ✅ 设备属性管理（OSD/State）
- ✅ 设备拓扑管理
- ✅ 航线任务管理（立即/定时/条件任务、断点续飞）
- ✅ 直播功能控制（RTMP/GB28181/WebRTC）
- ✅ 媒体文件管理（上传/下载/删除）
- ✅ 远程调试
- ✅ 固件升级
- ✅ HMS健康管理
- ✅ 指令飞行（DRC）
- ✅ 远程日志管理
- ✅ 配置更新
- ✅ 自定义飞行区
- ✅ 远程控制

### 高级功能
- ✅ 组织管理（设备绑定/解绑）
- ✅ 远程解禁（飞行区申请/查询）
- ✅ AirSense空域感知
- ✅ PSDK负载管理

### API覆盖率
**100%** - 覆盖所有DJI Dock 3官方API（100个API）

## 安装

```bash
go get gitee.com/stargazes/dji-cloud-sdk.git
```

## 快速开始

```go
package main

import (
    "log"
    "time"
    
    dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
    // 创建客户端配置
    config := &dji.ClientConfig{
        Broker:   "tcp://mqtt.example.com:1883",
        ClientID: "my-client-id",
        Username: "username",
        Password: "password",
    }
    
    // 创建客户端
    client, err := dji.NewClient(config)
    if err != nil {
        log.Fatal(err)
    }
    
    // 连接到MQTT服务器
    if err := client.Connect(); err != nil {
        log.Fatal(err)
    }
    defer client.Disconnect()
    
    // 订阅设备OSD数据
    gatewaySN := "your-gateway-sn"
    client.SubscribeOSD(gatewaySN, func(osd *dji.OSDMessage) {
        log.Printf("收到OSD数据: %+v", osd)
    })
    
    // 执行航线任务
    err = client.Wayline.ExecuteTask(gatewaySN, "flight-id-123", nil)
    if err != nil {
        log.Printf("执行任务失败: %v", err)
    }
    
    // 保持运行
    time.Sleep(time.Hour)
}
```

## 主要模块

### 1. 设备管理 (`device.go`)
- 设备属性订阅（OSD/State）
- 设备属性设置
- 设备拓扑更新

### 2. 航线管理 (`wayline.go`)
- 下发航线任务（立即/定时/条件任务）
- 执行/暂停/恢复/取消任务
- 返航控制
- 空中下发航线
- 断点续飞
- 任务进度订阅

### 3. 直播功能 (`live.go`)
- 开始/停止直播
- 支持RTMP/GB28181/WebRTC协议
- 切换相机
- 设置直播清晰度
- 切换镜头

### 4. 媒体管理 (`media.go`)
- 媒体文件上传/下载
- 媒体文件列表获取
- 媒体文件删除
- 快速上传
- 上传进度订阅

### 5. 远程控制 (`remote_ctrl.go`)
- 舱盖控制
- 飞行器开关机
- 充电控制
- 补光灯设置
- 电池模式设置
- 声光报警设置

### 6. 组织管理 (`organization.go`)
- 设备绑定到组织
- 设备解绑

### 7. 远程解禁 (`flysafe.go`)
- 申请飞行区解禁
- 查询解禁状态
- 取消解禁

### 8. AirSense (`airsense.go`)
- 空域感知数据订阅
- 告警订阅
- 启用/禁用AirSense

### 9. PSDK负载 (`psdk.go`) ⭐ 完全符合官方文档
- **13个API接口**，完全覆盖DJI官方PSDK功能文档
- 喊话器音量/播放模式设置
- 喊话器TTS文本播放
- 喊话器音频文件播放
- 喊话器停止/重新播放
- PSDK文本框内容发送
- PSDK控件值设置
- 上传临时凭证获取
- TTS/音频播放进度订阅
- PSDK浮窗文本订阅
- UI资源包上传结果订阅
- 详细文档: [PSDK_API.md](./docs/PSDK_API.md)

### 10. 指令飞行 (`drc.go`) ⭐ 完整实现
- **29个API接口**，完全覆盖DJI官方文档
- 飞行控制权/负载控制权抢夺
- DRC模式进入/退出
- 一键起飞、飞向目标点
- 虚拟摇杆控制、飞行器直接控制
- 相机控制（拍照、录像、瞄准、焦距）
- 云台控制（复位、旋转、模式设置）
- 负载指令发送
- 心跳、信息推送控制
- 6个事件订阅（避障、进度、状态等）
- 详细文档: [DRC_API.md](./docs/DRC_API.md)

### 11. 其他模块
- HMS健康管理 (`hms.go`)
- 固件升级 (`firmware.go`)
- 远程日志 (`remote_log.go`)
- 配置管理 (`config.go`)
- 自定义飞行区 (`fly_region.go`)

## 文档

详细文档请参考 [docs](./docs) 目录。

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request。
