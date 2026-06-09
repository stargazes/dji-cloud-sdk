package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	mqtt, err := dji.NewPahoMQTTClient(&dji.MQTTConfig{
		Broker:   "tcp://localhost:1883",
		ClientID: "dji-drc-example",
		Username: "admin",
		Password: "password",
	})
	if err != nil {
		log.Fatalf("创建MQTT客户端失败: %v", err)
	}

	client, err := dji.NewClient(mqtt, nil)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	client.OnEvent(dji.EventMethodDRCStatusNotify, func(gatewaySN string, data []byte) {
		var notify dji.DRCStatusNotify
		json.Unmarshal(data, &notify)
		fmt.Printf("DRC状态通知: 网关=%s, 状态=%d\n", gatewaySN, notify.Status)
	})
	client.OnEvent(dji.EventMethodObstacleAvoidanceNotify, func(gatewaySN string, data []byte) {
		var notify dji.ObstacleAvoidanceNotify
		json.Unmarshal(data, &notify)
		fmt.Printf("避障通知: 网关=%s, 方向=%s, 距离=%.2f米\n", gatewaySN, notify.Direction, notify.Distance)
	})
	client.OnEvent(dji.EventMethodFlyToPointProgress, func(gatewaySN string, data []byte) {
		var p dji.FlyToPointProgress
		json.Unmarshal(data, &p)
		fmt.Printf("飞向目标点进度: 网关=%s, 进度=%d%%\n", gatewaySN, p.Progress)
	})
	client.OnEvent(dji.EventMethodTakeoffToPointProgress, func(gatewaySN string, data []byte) {
		var p dji.TakeoffToPointProgress
		json.Unmarshal(data, &p)
		fmt.Printf("一键起飞进度: 网关=%s, 进度=%d%%\n", gatewaySN, p.Progress)
	})
	client.OnEvent(dji.EventMethodJoystickInvalidNotify, func(gatewaySN string, data []byte) {
		var notify dji.JoystickInvalidNotify
		json.Unmarshal(data, &notify)
		fmt.Printf("摇杆失效: 网关=%s, 原因=%s\n", gatewaySN, notify.Reason)
	})
	client.OnEvent(dji.EventMethodCameraPhotoTakeProgress, func(gatewaySN string, data []byte) {
		var p dji.CameraPhotoTakeProgress
		json.Unmarshal(data, &p)
		fmt.Printf("拍照进度: 网关=%s, 进度=%d%%\n", gatewaySN, p.Progress)
	})

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()
	fmt.Println("已连接到MQTT服务器")

	gatewaySN := "your-gateway-sn"

	fmt.Println("\n开始演示DRC功能...")
	client.DRC.FlightAuthorityGrab(gatewaySN)
	time.Sleep(2 * time.Second)

	client.DRC.DRCModeEnter(gatewaySN, dji.DRCModeA)
	time.Sleep(2 * time.Second)

	client.DRC.TakeoffToPoint(gatewaySN, &dji.TakeoffToPointRequest{
		TargetLatitude: 22.5431, TargetLongitude: 113.9520,
		TargetHeight: 50, SecurityHeight: 20, MaxSpeed: 5,
	})
	time.Sleep(3 * time.Second)

	client.DRC.DRCModeExit(gatewaySN)

	fmt.Println("\n所有DRC功能演示完成！按 Ctrl+C 退出...")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	fmt.Println("\n正在断开连接...")
}
