package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	// 创建客户端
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

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()

	gatewaySN := "your-gateway-sn"

	// 订阅任务进度
	err = client.Wayline.SubscribeTaskProgress(gatewaySN, func(progress *dji.TaskProgressEvent) {
		log.Printf("任务进度: 状态=%s, 进度=%d%%, 当前步骤=%d",
			progress.Output.Status,
			progress.Output.Progress.Percent,
			progress.Output.Progress.CurrentStep)

		if progress.Output.Ext.FlightID != "" {
			log.Printf("  任务ID: %s", progress.Output.Ext.FlightID)
			log.Printf("  当前航点: %d", progress.Output.Ext.CurrentWaypointIndex)
			log.Printf("  媒体文件数: %d", progress.Output.Ext.MediaCount)
		}
	})
	if err != nil {
		log.Fatalf("订阅任务进度失败: %v", err)
	}

	// 下发航线任务
	taskReq := &dji.FlightTaskPrepareRequest{
		FlightID:    "flight-" + dji.GenerateUUID(),
		ExecuteTime: time.Now().Add(5 * time.Minute).UnixMilli(), // 5分钟后执行
		TaskType:    dji.TaskTypeScheduled,
		File: &dji.WaylineFile{
			URL:         "https://example.com/wayline.kmz",
			Fingerprint: "md5-hash-of-file",
		},
		RTHAltitude:           100,
		RTHMode:               dji.RTHModeFixed,
		OutOfControlAction:    dji.OutOfControlActionRTH,
		ExitWaylineWhenRCLost: 0,
		WaylinePrecisionType:  dji.WaylinePrecisionRTK,
	}

	log.Println("下发航线任务...")
	if err := client.Wayline.PrepareTask(gatewaySN, taskReq); err != nil {
		log.Fatalf("下发任务失败: %v", err)
	}

	log.Println("任务已下发，等待5秒后执行任务...")
	time.Sleep(5 * time.Second)

	// 执行任务
	log.Println("执行任务...")
	if err := client.Wayline.ExecuteTask(gatewaySN, taskReq.FlightID, nil); err != nil {
		log.Fatalf("执行任务失败: %v", err)
	}

	log.Println("任务已开始执行，监听进度...")

	// 等待一段时间后暂停任务
	time.Sleep(30 * time.Second)
	log.Println("暂停任务...")
	if err := client.Wayline.PauseTask(gatewaySN); err != nil {
		log.Printf("暂停任务失败: %v", err)
	}

	// 等待10秒后恢复任务
	time.Sleep(10 * time.Second)
	log.Println("恢复任务...")
	if err := client.Wayline.RecoveryTask(gatewaySN); err != nil {
		log.Printf("恢复任务失败: %v", err)
	}

	// 保持运行
	select {}
}
