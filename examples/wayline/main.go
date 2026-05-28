package main

import (
	"encoding/json"
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	config := &dji.ClientConfig{
		Broker:   "tcp://106.14.12.40:1883",
		ClientID: "platform_001",
		Username: "platform",
		Password: "123456",
		Timeout:  30 * time.Second,
	}

	client, err := dji.NewClient(config)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	// 注册回调（Connect会自动通配订阅）
	client.OnEvent(dji.EventMethodFlightTaskProgress, func(gatewaySN string, data []byte) {
		var progress dji.TaskProgressEvent
		if err := json.Unmarshal(data, &progress); err != nil {
			log.Printf("解析任务进度失败: %v", err)
			return
		}
		log.Printf("任务进度: 网关=%s, 状态=%s, 进度=%d%%, 步骤=%d",
			gatewaySN, progress.Output.Status,
			progress.Output.Progress.Percent,
			progress.Output.Progress.CurrentStep)
		if progress.Output.Ext.FlightID != "" {
			log.Printf("  任务ID: %s, 航点=%d, 媒体数=%d",
				progress.Output.Ext.FlightID,
				progress.Output.Ext.CurrentWaypointIndex,
				progress.Output.Ext.MediaCount)
		}
	})

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()

	gatewaySN := "your-gateway-sn"
	taskReq := &dji.FlightTaskPrepareRequest{
		FlightID:    "flight-" + dji.GenerateUUID(),
		ExecuteTime: time.Now().Add(5 * time.Minute).UnixMilli(),
		TaskType:    dji.TaskTypeScheduled,
		File: &dji.WaylineFile{
			URL: "https://example.com/wayline.kmz", Fingerprint: "md5-hash-of-file",
		},
		RTHAltitude: 100, RTHMode: dji.RTHModeFixed,
		OutOfControlAction: dji.OutOfControlActionRTH,
	}

	log.Println("下发航线任务...")
	client.Wayline.PrepareTask(gatewaySN, taskReq)
	time.Sleep(5 * time.Second)

	log.Println("执行任务...")
	client.Wayline.ExecuteTask(gatewaySN, taskReq.FlightID, nil)
	log.Println("任务已开始执行，监听进度...")

	time.Sleep(30 * time.Second)
	log.Println("暂停任务...")
	client.Wayline.PauseTask(gatewaySN)

	time.Sleep(10 * time.Second)
	log.Println("恢复任务...")
	client.Wayline.RecoveryTask(gatewaySN)

	select {}
}
