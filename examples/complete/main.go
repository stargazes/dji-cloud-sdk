package main

import (
	"encoding/json"
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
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

	// 注册回调（Connect 时会自动通配订阅）
	client.OnOSD(func(gatewaySN string, osd *dji.OSDMessage) {
		if lat, ok := dji.GetDeviceProperty(osd.Data, "latitude"); ok {
			log.Printf("机场位置: 网关=%s, 纬度=%.6f", gatewaySN, lat)
		}
		if temp, ok := dji.GetDeviceProperty(osd.Data, "temperature"); ok {
			log.Printf("舱内温度: 网关=%s, %.1f°C", gatewaySN, temp)
		}
	})

	client.OnEvent(dji.EventMethodHMS, func(gatewaySN string, data []byte) {
		var hmsMsg dji.HMSMessage
		json.Unmarshal(data, &hmsMsg)
		log.Printf("HMS告警: 网关=%s, 共%d条", gatewaySN, len(hmsMsg.Data))
	})

	client.OnEvent(dji.EventMethodFlightTaskProgress, func(gatewaySN string, data []byte) {
		var progress dji.TaskProgressEvent
		json.Unmarshal(data, &progress)
		log.Printf("任务进度: 网关=%s, %d%%, 状态=%s",
			gatewaySN, progress.Output.Progress.Percent, progress.Output.Status)
	})

	client.OnEvent(dji.EventMethodAirSenseAlert, func(gatewaySN string, data []byte) {
		var alert dji.AirSenseAlert
		json.Unmarshal(data, &alert)
		log.Printf("AirSense告警: 网关=%s, 等级=%d, 距离=%.1fm",
			gatewaySN, alert.AlertLevel, alert.Target.Distance)
	})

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
	time.Sleep(3 * time.Second)

	// 2. 远程控制
	log.Println("\n2. 远程控制")
	client.RemoteCtrl.OpenCover(gatewaySN)
	time.Sleep(2 * time.Second)
	client.RemoteCtrl.DroneOpen(gatewaySN)
	time.Sleep(3 * time.Second)

	// 3. 直播功能
	log.Println("\n3. 直播功能")
	videoID := dji.BuildVideoID(droneSN, 39, 0, 7, 0)
	rtmpURL := dji.BuildRTMPURL("192.168.1.100", 1935, "live", "stream1")
	client.Live.StartLive(gatewaySN, &dji.StartLiveRequest{
		URLType: dji.LiveURLTypeRTMP, URL: rtmpURL, VideoID: videoID, VideoQuality: dji.LiveQualityHD,
	})
	time.Sleep(5 * time.Second)
	client.Live.StopLive(gatewaySN, videoID)
	time.Sleep(2 * time.Second)

	// 4. 航线任务
	log.Println("\n4. 航线任务")
	taskReq := &dji.FlightTaskPrepareRequest{
		FlightID:    "flight-" + dji.GenerateUUID(),
		ExecuteTime: time.Now().Add(1 * time.Minute).UnixMilli(),
		TaskType:    dji.TaskTypeScheduled,
		File:        &dji.WaylineFile{URL: "https://example.com/wayline.kmz", Fingerprint: "md5-hash"},
		RTHAltitude: 100, RTHMode: dji.RTHModeFixed,
		OutOfControlAction:   dji.OutOfControlActionRTH,
		WaylinePrecisionType: dji.WaylinePrecisionRTK,
	}
	client.Wayline.PrepareTask(gatewaySN, taskReq)
	time.Sleep(2 * time.Second)
	client.Wayline.ExecuteTask(gatewaySN, taskReq.FlightID, nil)
	time.Sleep(5 * time.Second)

	// 5. 媒体管理
	log.Println("\n5. 媒体管理")
	client.Media.ReportHighestPriorityUpload(gatewaySN, taskReq.FlightID)
	client.Media.SetUploadPrioritize(gatewaySN, taskReq.FlightID)
	client.Media.GetStorageConfig(gatewaySN)
	time.Sleep(2 * time.Second)

	// 6. AirSense
	log.Println("\n6. AirSense空域感知")
	client.AirSense.EnableAirSense(gatewaySN, true)
	time.Sleep(2 * time.Second)

	// 7. 固件升级
	log.Println("\n7. 固件升级")
	client.Firmware.UpgradeFirmware(gatewaySN, &dji.FirmwareUpgradeRequest{
		Devices: []dji.FirmwareDevice{{
			SN: droneSN, DeviceModelKey: "0-67-0", FirmwareVersion: "01.02.03.04",
			File: &dji.FirmwareFile{URL: "https://example.com/firmware.bin", Fingerprint: "md5-hash", Size: 1024000},
		}},
	})
	time.Sleep(2 * time.Second)

	// 8. 配置管理
	log.Println("\n8. 配置管理")
	client.Config.UpdateNTPConfig(gatewaySN, "ntp.aliyun.com")
	time.Sleep(2 * time.Second)

	// 9. 清理
	log.Println("\n9. 清理")
	client.RemoteCtrl.DroneClose(gatewaySN)
	time.Sleep(2 * time.Second)
	client.RemoteCtrl.CloseCover(gatewaySN)
	time.Sleep(2 * time.Second)

	log.Println("\n完整功能演示完成！")
}
