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
	config := &dji.ClientConfig{
		Broker:   "tcp://localhost:1883",
		ClientID: "dji-drc-example",
		Username: "admin",
		Password: "password",
		Timeout:  30 * time.Second,
	}

	client, err := dji.NewClient(config)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	// 注册回调（Connect会自动通配订阅）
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

	client.DRC.PayloadAuthorityGrab(gatewaySN)
	time.Sleep(2 * time.Second)

	client.DRC.DRCModeEnter(gatewaySN, dji.DRCModeA)
	time.Sleep(2 * time.Second)

	client.DRC.TakeoffToPoint(gatewaySN, &dji.TakeoffToPointRequest{
		TargetLatitude: 22.5431, TargetLongitude: 113.9520,
		TargetHeight: 50, SecurityHeight: 20, MaxSpeed: 5, RthAltitude: 100,
	})
	time.Sleep(5 * time.Second)

	client.DRC.FlyToPoint(gatewaySN, &dji.FlyToPointRequest{
		TargetLatitude: 22.5435, TargetLongitude: 113.9525,
		TargetHeight: 60, MaxSpeed: 8,
	})
	time.Sleep(3 * time.Second)

	client.DRC.StickControl(gatewaySN, &dji.StickControlRequest{X: 0.5, Y: 0.3, H: 0.2})
	time.Sleep(2 * time.Second)

	client.DRC.CameraModeSet(gatewaySN, dji.CameraTypeWide, dji.CameraModePhoto)
	time.Sleep(2 * time.Second)
	client.DRC.CameraPhotoTake(gatewaySN, dji.CameraTypeWide)
	time.Sleep(3 * time.Second)
	client.DRC.CameraModeSet(gatewaySN, dji.CameraTypeWide, dji.CameraModeVideo)
	time.Sleep(2 * time.Second)
	client.DRC.CameraRecordingStart(gatewaySN, dji.CameraTypeWide)
	time.Sleep(5 * time.Second)
	client.DRC.CameraRecordingStop(gatewaySN, dji.CameraTypeWide)
	time.Sleep(2 * time.Second)

	client.DRC.GimbalReset(gatewaySN, "0-0", 0)
	time.Sleep(2 * time.Second)

	client.DRC.GimbalRotate(gatewaySN, &dji.GimbalRotateRequest{
		PayloadIndex: "0-0", Pitch: -30, Yaw: 45,
		PitchSpeed: 10, YawSpeed: 10, Duration: 2,
	})
	time.Sleep(3 * time.Second)

	client.DRC.HSIInfoPush(gatewaySN, true)
	client.DRC.DelayInfoPush(gatewaySN, true)
	client.DRC.OSDInfoPush(gatewaySN, true)
	client.DRC.HeartBeat(gatewaySN)

	client.DRC.DRCModeExit(gatewaySN)

	fmt.Println("\n所有DRC功能演示完成！按 Ctrl+C 退出...")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	fmt.Println("\n正在断开连接...")
}
