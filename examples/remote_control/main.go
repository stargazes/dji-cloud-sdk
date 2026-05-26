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

	// 打开舱盖
	log.Println("打开舱盖...")
	if err := client.RemoteCtrl.OpenCover(gatewaySN); err != nil {
		log.Printf("打开舱盖失败: %v", err)
	}
	time.Sleep(5 * time.Second)

	// 打开补光灯
	log.Println("打开补光灯...")
	if err := client.RemoteCtrl.SetSupplementLight(gatewaySN, true); err != nil {
		log.Printf("打开补光灯失败: %v", err)
	}
	time.Sleep(2 * time.Second)

	// 飞行器开机
	log.Println("飞行器开机...")
	if err := client.RemoteCtrl.DroneOpen(gatewaySN); err != nil {
		log.Printf("飞行器开机失败: %v", err)
	}
	time.Sleep(10 * time.Second)

	// 开始充电
	log.Println("开始充电...")
	if err := client.RemoteCtrl.ChargeOpen(gatewaySN); err != nil {
		log.Printf("开始充电失败: %v", err)
	}
	time.Sleep(30 * time.Second)

	// 停止充电
	log.Println("停止充电...")
	if err := client.RemoteCtrl.ChargeClose(gatewaySN); err != nil {
		log.Printf("停止充电失败: %v", err)
	}
	time.Sleep(2 * time.Second)

	// 飞行器关机
	log.Println("飞行器关机...")
	if err := client.RemoteCtrl.DroneClose(gatewaySN); err != nil {
		log.Printf("飞行器关机失败: %v", err)
	}
	time.Sleep(5 * time.Second)

	// 关闭补光灯
	log.Println("关闭补光灯...")
	if err := client.RemoteCtrl.SetSupplementLight(gatewaySN, false); err != nil {
		log.Printf("关闭补光灯失败: %v", err)
	}
	time.Sleep(2 * time.Second)

	// 关闭舱盖
	log.Println("关闭舱盖...")
	if err := client.RemoteCtrl.CloseCover(gatewaySN); err != nil {
		log.Printf("关闭舱盖失败: %v", err)
	}

	// 设置电池运行模式为待命模式
	log.Println("设置电池为待命模式...")
	if err := client.RemoteCtrl.SetBatteryStoreMode(gatewaySN, 2); err != nil {
		log.Printf("设置电池模式失败: %v", err)
	}

	log.Println("完成")
}
