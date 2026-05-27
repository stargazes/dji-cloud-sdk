package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

// 完整功能演示示例
func main() {
	// 创建客户端
	config := &dji.ClientConfig{
		Broker:   "tcp://mqtt.example.com:1883",
		ClientID: "complete-demo",
		Username: "username",
		Password: "password",
	}

	client, err := dji.NewClient(config)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()

	log.Println("========================================")
	log.Println("DJI Dock 3 SDK 完整功能演示")
	log.Println("========================================")

	gatewaySN := "your-gateway-sn"
	droneSN := "your-drone-sn"

	// 1. 设备监控
	log.Println("\n1. 设备监控")
	log.Println("----------------------------------------")

	client.Device.SubscribeOSD(gatewaySN, func(osd *dji.OSDMessage) {
		if lat, ok := dji.GetDeviceProperty(osd.Data, "latitude"); ok {
			log.Printf("  机场位置: 纬度=%.6f", lat)
		}
		if temp, ok := dji.GetDeviceProperty(osd.Data, "temperature"); ok {
			log.Printf("  舱内温度: %.1f°C", temp)
		}
	})

	client.HMS.SubscribeHMS(gatewaySN, func(hms *dji.HMSMessage) {
		log.Printf("  HMS告警: 共%d条", len(hms.Data))
		for _, info := range hms.Data {
			log.Printf("    - 等级=%d, 错误码=%d", info.Level, info.Key)
		}
	})

	time.Sleep(3 * time.Second)

	// 2. 远程控制
	log.Println("\n2. 远程控制")
	log.Println("----------------------------------------")

	log.Println("  打开舱盖...")
	client.RemoteCtrl.OpenCover(gatewaySN)
	time.Sleep(2 * time.Second)

	log.Println("  打开补光灯...")
	client.RemoteCtrl.SetSupplementLight(gatewaySN, true)
	time.Sleep(1 * time.Second)

	log.Println("  飞行器开机...")
	client.RemoteCtrl.DroneOpen(gatewaySN)
	time.Sleep(3 * time.Second)

	// 3. 直播功能
	log.Println("\n3. 直播功能")
	log.Println("----------------------------------------")

	videoID := dji.BuildVideoID(droneSN, 39, 0, 7, 0)
	rtmpURL := dji.BuildRTMPURL("192.168.1.100", 1935, "live", "stream1")

	log.Printf("  视频流ID: %s", videoID)
	log.Printf("  RTMP URL: %s", rtmpURL)

	liveReq := &dji.StartLiveRequest{
		URLType:      dji.LiveURLTypeRTMP,
		URL:          rtmpURL,
		VideoID:      videoID,
		VideoQuality: dji.LiveQualityHD,
	}

	log.Println("  开始直播...")
	client.Live.StartLive(gatewaySN, liveReq)
	time.Sleep(5 * time.Second)

	log.Println("  切换到超清...")
	client.Live.SetLiveQuality(gatewaySN, videoID, dji.LiveQualityUHD)
	time.Sleep(3 * time.Second)

	log.Println("  停止直播...")
	client.Live.StopLive(gatewaySN, videoID)
	time.Sleep(2 * time.Second)

	// 4. 航线任务
	log.Println("\n4. 航线任务")
	log.Println("----------------------------------------")

	// 订阅任务进度
	client.Wayline.SubscribeTaskProgress(gatewaySN, func(progress *dji.TaskProgressEvent) {
		log.Printf("  任务进度: %d%%, 状态=%s",
			progress.Output.Progress.Percent,
			progress.Output.Status)
	})

	// 下发任务
	taskReq := &dji.FlightTaskPrepareRequest{
		FlightID:    "flight-" + dji.GenerateUUID(),
		ExecuteTime: time.Now().Add(1 * time.Minute).UnixMilli(),
		TaskType:    dji.TaskTypeScheduled,
		File: &dji.WaylineFile{
			URL:         "https://example.com/wayline.kmz",
			Fingerprint: "md5-hash",
		},
		RTHAltitude:           100,
		RTHMode:               dji.RTHModeFixed,
		OutOfControlAction:    dji.OutOfControlActionRTH,
		ExitWaylineWhenRCLost: 0,
		WaylinePrecisionType:  dji.WaylinePrecisionRTK,
	}

	log.Println("  下发航线任务...")
	client.Wayline.PrepareTask(gatewaySN, taskReq)
	time.Sleep(2 * time.Second)

	log.Println("  执行任务...")
	client.Wayline.ExecuteTask(gatewaySN, taskReq.FlightID, nil)
	time.Sleep(5 * time.Second)

	// 5. 媒体管理
	log.Println("\n5. 媒体管理")
	log.Println("----------------------------------------")

	log.Println("  上报媒体文件上传优先级...")
	client.Media.ReportHighestPriorityUpload(gatewaySN, taskReq.FlightID)
	
	log.Println("  设置上传优先级...")
	client.Media.SetUploadPrioritize(gatewaySN, taskReq.FlightID)
	
	log.Println("  获取存储配置...")
	client.Media.GetStorageConfig(gatewaySN)
	time.Sleep(2 * time.Second)

	// 6. AirSense
	log.Println("\n6. AirSense空域感知")
	log.Println("----------------------------------------")

	client.AirSense.SubscribeAirSenseAlert(gatewaySN, func(alert *dji.AirSenseAlert) {
		log.Printf("  ⚠️  AirSense告警: 类型=%d, 等级=%d, 距离=%.1fm",
			alert.AlertType, alert.AlertLevel, alert.Target.Distance)
	})

	log.Println("  启用AirSense...")
	client.AirSense.EnableAirSense(gatewaySN, true)
	time.Sleep(2 * time.Second)

	// 7. 固件升级
	log.Println("\n7. 固件升级")
	log.Println("----------------------------------------")

	firmwareReq := &dji.FirmwareUpgradeRequest{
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

	log.Println("  升级固件...")
	client.Firmware.UpgradeFirmware(gatewaySN, firmwareReq)
	time.Sleep(2 * time.Second)

	// 8. 配置管理
	log.Println("\n8. 配置管理")
	log.Println("----------------------------------------")

	log.Println("  更新NTP配置...")
	client.Config.UpdateNTPConfig(gatewaySN, "ntp.aliyun.com")
	time.Sleep(2 * time.Second)

	// 9. 远程解禁
	log.Println("\n9. 远程解禁")
	log.Println("----------------------------------------")

	licenseID := "license-" + dji.GenerateUUID()
	licenses := []dji.UnlockLicense{
		{
			LicenseID:   licenseID,
			LicenseData: "base64_encoded_license_data",
		},
	}

	log.Println("  更新解禁证书...")
	client.FlySafe.UpdateUnlockLicense(gatewaySN, licenses)
	
	log.Println("  启用解禁证书...")
	client.FlySafe.SwitchUnlockLicense(gatewaySN, licenseID, true)
	
	log.Println("  获取解禁证书列表...")
	client.FlySafe.GetUnlockLicenseList(gatewaySN)
	time.Sleep(2 * time.Second)

	// 10. 清理
	log.Println("\n10. 清理")
	log.Println("----------------------------------------")

	log.Println("  飞行器关机...")
	client.RemoteCtrl.DroneClose(gatewaySN)
	time.Sleep(2 * time.Second)

	log.Println("  关闭补光灯...")
	client.RemoteCtrl.SetSupplementLight(gatewaySN, false)
	time.Sleep(1 * time.Second)

	log.Println("  关闭舱盖...")
	client.RemoteCtrl.CloseCover(gatewaySN)
	time.Sleep(2 * time.Second)

	log.Println("\n========================================")
	log.Println("完整功能演示完成！")
	log.Println("========================================")
	log.Println("\n所有功能模块:")
	log.Println("  ✅ 设备监控 (OSD/State/HMS)")
	log.Println("  ✅ 远程控制 (舱盖/充电/补光灯)")
	log.Println("  ✅ 直播功能 (RTMP/WebRTC)")
	log.Println("  ✅ 航线管理 (下发/执行/控制)")
	log.Println("  ✅ 媒体管理 (上传/下载/列表)")
	log.Println("  ✅ AirSense (空域感知)")
	log.Println("  ✅ 固件升级")
	log.Println("  ✅ 配置管理")
	log.Println("  ✅ 远程解禁")
	log.Println("  ✅ PSDK支持")
	log.Println("  ✅ 组织管理")
}
