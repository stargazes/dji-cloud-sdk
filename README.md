# DJI Dock 3 Cloud API SDK for Go

这是一个基于Go语言开发的DJI Dock 3上云API SDK，用于集成大疆机场的云端控制功能。

## 功能特性

- ✅ MQTT连接管理
- ✅ 设备属性管理（OSD/State）
- ✅ 设备拓扑管理
- ✅ 航线任务管理
- ✅ 直播功能控制
- ✅ 媒体文件管理
- ✅ 远程调试
- ✅ 固件升级
- ✅ HMS健康管理
- ✅ 指令飞行（DRC）
- ✅ 远程日志管理
- ✅ 配置更新
- ✅ 自定义飞行区
- ✅ 远程控制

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

### 1. 设备管理
- 设备属性订阅（OSD/State）
- 设备属性设置
- 设备拓扑更新

### 2. 航线管理
- 下发航线任务
- 执行任务
- 暂停/恢复/取消任务
- 返航控制
- 空中下发航线

### 3. 直播功能
- 开始/停止直播
- 切换相机
- 设置直播清晰度
- 切换镜头

### 4. 媒体管理
- 媒体文件上传
- 媒体文件下载

### 5. 远程控制
- 指令飞行（DRC）
- 远程调试命令

## 文档

详细文档请参考 [docs](./docs) 目录。

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request。
