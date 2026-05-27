package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	// 创建客户端配置
	config := &dji.ClientConfig{
		Broker:   "tcp://localhost:1883", // MQTT服务器地址
		ClientID: "dji-drc-example",
		Username: "admin",
		Password: "password",
		Timeout:  30 * time.Second,
	}

	// 创建客户端
	client, err := dji.NewClient(config)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	// 连接到MQTT服务器
	if err := client.Connect(); err != nil {
		log.Fatalf("连接MQTT服务器失败: %v", err)
	}
	defer client.Disconnect()

	fmt.Println("已连接到MQTT服务器")

	// 设备序列号（替换为实际的设备序列号）
	gatewaySN := "your-gateway-sn"

	// ==================== 订阅DRC事件 ====================
	fmt.Println("\n订阅DRC事件...")

	// 订阅DRC状态通知
	err = client.DRC.SubscribeDRCStatusNotify(gatewaySN, func(notify *dji.DRCStatusNotify) {
		fmt.Printf("DRC状态通知: 状态=%d\n", notify.Status)
	})
	if err != nil {
		log.Printf("订阅DRC状态通知失败: %v", err)
	}

	// 订阅避障通知
	err = client.DRC.SubscribeObstacleAvoidanceNotify(gatewaySN, func(notify *dji.ObstacleAvoidanceNotify) {
		fmt.Printf("避障通知: 方向=%s, 距离=%.2f米\n", notify.Direction, notify.Distance)
	})
	if err != nil {
		log.Printf("订阅避障通知失败: %v", err)
	}

	// 订阅飞向目标点进度
	err = client.DRC.SubscribeFlyToPointProgress(gatewaySN, func(progress *dji.FlyToPointProgress) {
		fmt.Printf("飞向目标点进度: 状态=%d, 进度=%d%%, 当前位置=(%.6f, %.6f, %.2f)\n",
			progress.Status, progress.Progress,
			progress.CurrentLatitude, progress.CurrentLongitude, progress.CurrentHeight)
	})
	if err != nil {
		log.Printf("订阅飞向目标点进度失败: %v", err)
	}

	// 订阅一键起飞进度
	err = client.DRC.SubscribeTakeoffToPointProgress(gatewaySN, func(progress *dji.TakeoffToPointProgress) {
		fmt.Printf("一键起飞进度: 状态=%d, 进度=%d%%, 当前位置=(%.6f, %.6f, %.2f)\n",
			progress.Status, progress.Progress,
			progress.CurrentLatitude, progress.CurrentLongitude, progress.CurrentHeight)
	})
	if err != nil {
		log.Printf("订阅一键起飞进度失败: %v", err)
	}

	// 订阅摇杆失效通知
	err = client.DRC.SubscribeJoystickInvalidNotify(gatewaySN, func(notify *dji.JoystickInvalidNotify) {
		fmt.Printf("摇杆失效通知: 原因=%s\n", notify.Reason)
	})
	if err != nil {
		log.Printf("订阅摇杆失效通知失败: %v", err)
	}

	// 订阅拍照进度
	err = client.DRC.SubscribeCameraPhotoTakeProgress(gatewaySN, func(progress *dji.CameraPhotoTakeProgress) {
		fmt.Printf("拍照进度: 相机类型=%s, 状态=%d, 进度=%d%%\n",
			progress.CameraType, progress.Status, progress.Progress)
	})
	if err != nil {
		log.Printf("订阅拍照进度失败: %v", err)
	}

	// ==================== 演示DRC功能 ====================
	fmt.Println("\n开始演示DRC功能...")

	// 1. 抢夺飞行控制权
	fmt.Println("\n1. 抢夺飞行控制权...")
	if err := client.DRC.FlightAuthorityGrab(gatewaySN); err != nil {
		log.Printf("抢夺飞行控制权失败: %v", err)
	} else {
		fmt.Println("已发送飞行控制权抢夺请求")
	}
	time.Sleep(2 * time.Second)

	// 2. 抢夺负载控制权
	fmt.Println("\n2. 抢夺负载控制权...")
	if err := client.DRC.PayloadAuthorityGrab(gatewaySN); err != nil {
		log.Printf("抢夺负载控制权失败: %v", err)
	} else {
		fmt.Println("已发送负载控制权抢夺请求")
	}
	time.Sleep(2 * time.Second)

	// 3. 进入DRC模式
	fmt.Println("\n3. 进入DRC模式...")
	if err := client.DRC.DRCModeEnter(gatewaySN, dji.DRCModeA); err != nil {
		log.Printf("进入DRC模式失败: %v", err)
	} else {
		fmt.Println("已发送进入DRC模式请求")
	}
	time.Sleep(2 * time.Second)

	// 4. 一键起飞到目标点
	fmt.Println("\n4. 一键起飞到目标点...")
	takeoffReq := &dji.TakeoffToPointRequest{
		TargetLatitude:  22.5431,  // 目标纬度
		TargetLongitude: 113.9520, // 目标经度
		TargetHeight:    50.0,     // 目标高度50米
		SecurityHeight:  20.0,     // 安全起飞高度20米
		MaxSpeed:        5.0,      // 最大速度5m/s
		RthAltitude:     100.0,    // 返航高度100米
	}
	if err := client.DRC.TakeoffToPoint(gatewaySN, takeoffReq); err != nil {
		log.Printf("一键起飞失败: %v", err)
	} else {
		fmt.Println("已发送一键起飞请求")
	}
	time.Sleep(5 * time.Second)

	// 5. 飞向目标点
	fmt.Println("\n5. 飞向目标点...")
	flyReq := &dji.FlyToPointRequest{
		TargetLatitude:  22.5435,  // 目标纬度
		TargetLongitude: 113.9525, // 目标经度
		TargetHeight:    60.0,     // 目标高度60米
		MaxSpeed:        8.0,      // 最大速度8m/s
	}
	if err := client.DRC.FlyToPoint(gatewaySN, flyReq); err != nil {
		log.Printf("飞向目标点失败: %v", err)
	} else {
		fmt.Println("已发送飞向目标点请求")
	}
	time.Sleep(3 * time.Second)

	// 6. 虚拟摇杆控制
	fmt.Println("\n6. 虚拟摇杆控制...")
	stickReq := &dji.StickControlRequest{
		X: 0.5, // 向右
		Y: 0.3, // 向前
		H: 0.2, // 上升
		W: 0.0, // 不旋转
	}
	if err := client.DRC.StickControl(gatewaySN, stickReq); err != nil {
		log.Printf("虚拟摇杆控制失败: %v", err)
	} else {
		fmt.Println("已发送虚拟摇杆控制指令")
	}
	time.Sleep(2 * time.Second)

	// 7. 飞行器控制
	fmt.Println("\n7. 飞行器控制...")
	droneReq := &dji.DroneControlRequest{
		Seq: 1,
		X:   0.0,
		Y:   0.0,
		H:   0.0,
		W:   0.0,
	}
	if err := client.DRC.DroneControl(gatewaySN, droneReq); err != nil {
		log.Printf("飞行器控制失败: %v", err)
	} else {
		fmt.Println("已发送飞行器控制指令")
	}
	time.Sleep(2 * time.Second)

	// 8. 相机控制 - 设置拍照模式
	fmt.Println("\n8. 设置相机为拍照模式...")
	if err := client.DRC.CameraModeSet(gatewaySN, dji.CameraTypeWide, dji.CameraModePhoto); err != nil {
		log.Printf("设置相机模式失败: %v", err)
	} else {
		fmt.Println("已发送设置相机模式请求")
	}
	time.Sleep(2 * time.Second)

	// 9. 拍照
	fmt.Println("\n9. 拍照...")
	if err := client.DRC.CameraPhotoTake(gatewaySN, dji.CameraTypeWide); err != nil {
		log.Printf("拍照失败: %v", err)
	} else {
		fmt.Println("已发送拍照请求")
	}
	time.Sleep(3 * time.Second)

	// 10. 设置相机为录像模式
	fmt.Println("\n10. 设置相机为录像模式...")
	if err := client.DRC.CameraModeSet(gatewaySN, dji.CameraTypeWide, dji.CameraModeVideo); err != nil {
		log.Printf("设置相机模式失败: %v", err)
	} else {
		fmt.Println("已发送设置相机模式请求")
	}
	time.Sleep(2 * time.Second)

	// 11. 开始录像
	fmt.Println("\n11. 开始录像...")
	if err := client.DRC.CameraRecordingStart(gatewaySN, dji.CameraTypeWide); err != nil {
		log.Printf("开始录像失败: %v", err)
	} else {
		fmt.Println("已发送开始录像请求")
	}
	time.Sleep(5 * time.Second)

	// 12. 停止录像
	fmt.Println("\n12. 停止录像...")
	if err := client.DRC.CameraRecordingStop(gatewaySN, dji.CameraTypeWide); err != nil {
		log.Printf("停止录像失败: %v", err)
	} else {
		fmt.Println("已发送停止录像请求")
	}
	time.Sleep(2 * time.Second)

	// 13. 相机瞄准
	fmt.Println("\n13. 相机瞄准...")
	aimReq := &dji.CameraAimRequest{
		CameraType:      dji.CameraTypeWide,
		Locked:          1,
		X:               0.5,
		Y:               0.5,
		TargetLatitude:  22.5432,
		TargetLongitude: 113.9522,
		TargetHeight:    10.0,
	}
	if err := client.DRC.CameraAim(gatewaySN, aimReq); err != nil {
		log.Printf("相机瞄准失败: %v", err)
	} else {
		fmt.Println("已发送相机瞄准请求")
	}
	time.Sleep(2 * time.Second)

	// 14. 设置相机焦距
	fmt.Println("\n14. 设置相机焦距...")
	if err := client.DRC.CameraFocalLengthSet(gatewaySN, dji.CameraTypeZoom, 5.0); err != nil {
		log.Printf("设置相机焦距失败: %v", err)
	} else {
		fmt.Println("已发送设置相机焦距请求")
	}
	time.Sleep(2 * time.Second)

	// 15. 云台复位
	fmt.Println("\n15. 云台复位...")
	if err := client.DRC.GimbalReset(gatewaySN, "0-0", 0); err != nil {
		log.Printf("云台复位失败: %v", err)
	} else {
		fmt.Println("已发送云台复位请求")
	}
	time.Sleep(2 * time.Second)

	// 16. 云台旋转
	fmt.Println("\n16. 云台旋转...")
	gimbalReq := &dji.GimbalRotateRequest{
		PayloadIndex: "0-0",
		Pitch:        -30.0,
		Roll:         0.0,
		Yaw:          45.0,
		PitchSpeed:   10.0,
		RollSpeed:    0.0,
		YawSpeed:     10.0,
		Duration:     2.0,
	}
	if err := client.DRC.GimbalRotate(gatewaySN, gimbalReq); err != nil {
		log.Printf("云台旋转失败: %v", err)
	} else {
		fmt.Println("已发送云台旋转请求")
	}
	time.Sleep(3 * time.Second)

	// 17. 设置云台模式
	fmt.Println("\n17. 设置云台模式...")
	if err := client.DRC.GimbalModeSet(gatewaySN, "0-0", dji.GimbalModeFree); err != nil {
		log.Printf("设置云台模式失败: %v", err)
	} else {
		fmt.Println("已发送设置云台模式请求")
	}
	time.Sleep(2 * time.Second)

	// 18. 启用HSI信息推送
	fmt.Println("\n18. 启用HSI信息推送...")
	if err := client.DRC.HSIInfoPush(gatewaySN, true); err != nil {
		log.Printf("启用HSI信息推送失败: %v", err)
	} else {
		fmt.Println("已发送启用HSI信息推送请求")
	}
	time.Sleep(1 * time.Second)

	// 19. 启用延迟信息推送
	fmt.Println("\n19. 启用延迟信息推送...")
	if err := client.DRC.DelayInfoPush(gatewaySN, true); err != nil {
		log.Printf("启用延迟信息推送失败: %v", err)
	} else {
		fmt.Println("已发送启用延迟信息推送请求")
	}
	time.Sleep(1 * time.Second)

	// 20. 启用OSD信息推送
	fmt.Println("\n20. 启用OSD信息推送...")
	if err := client.DRC.OSDInfoPush(gatewaySN, true); err != nil {
		log.Printf("启用OSD信息推送失败: %v", err)
	} else {
		fmt.Println("已发送启用OSD信息推送请求")
	}
	time.Sleep(1 * time.Second)

	// 21. 发送心跳
	fmt.Println("\n21. 发送心跳...")
	if err := client.DRC.HeartBeat(gatewaySN); err != nil {
		log.Printf("发送心跳失败: %v", err)
	} else {
		fmt.Println("已发送心跳")
	}
	time.Sleep(1 * time.Second)

	// 22. 发送负载指令
	fmt.Println("\n22. 发送负载指令...")
	if err := client.DRC.PayloadCommandSend(gatewaySN, "0-0", "custom_command"); err != nil {
		log.Printf("发送负载指令失败: %v", err)
	} else {
		fmt.Println("已发送负载指令")
	}
	time.Sleep(2 * time.Second)

	// 23. 退出DRC模式
	fmt.Println("\n23. 退出DRC模式...")
	if err := client.DRC.DRCModeExit(gatewaySN); err != nil {
		log.Printf("退出DRC模式失败: %v", err)
	} else {
		fmt.Println("已发送退出DRC模式请求")
	}

	fmt.Println("\n所有DRC功能演示完成！")
	fmt.Println("按 Ctrl+C 退出...")

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n正在断开连接...")
}
