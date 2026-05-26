package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	// 创建客户端
	config := &dji.ClientConfig{
		Broker:   "tcp://mqtt.example.com:1883",
		ClientID: "flysafe-client",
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

	gatewaySN := "your-gateway-sn"
	flightID := "flight-" + dji.GenerateUUID()

	// 订阅解禁状态更新
	err = client.FlySafe.SubscribeUnlockStatus(gatewaySN, func(status *dji.UnlockStatus) {
		log.Printf("解禁状态更新: 任务ID=%s", status.FlightID)

		switch status.Status {
		case dji.UnlockStatusPending:
			log.Println("  状态: 待审核")
		case dji.UnlockStatusApproved:
			log.Printf("  状态: 已批准, 批准时间=%d, 过期时间=%d",
				status.ApproveTime, status.ExpireTime)
		case dji.UnlockStatusRejected:
			log.Printf("  状态: 已拒绝, 原因=%s", status.Reason)
		case dji.UnlockStatusExpired:
			log.Println("  状态: 已过期")
		}
	})
	if err != nil {
		log.Fatalf("订阅解禁状态失败: %v", err)
	}

	// 示例1: 申请解禁
	log.Println("申请限飞区解禁...")
	unlockReq := &dji.UnlockRequest{
		FlightID: flightID,
		UnlockAreas: []dji.UnlockArea{
			{
				AreaID:    "area-001",
				Latitude:  39.9042, // 北京天安门附近（示例）
				Longitude: 116.4074,
				Radius:    500, // 半径500米
				Height:    120, // 高度120米
				BeginTime: time.Now().UnixMilli(),
				EndTime:   time.Now().Add(2 * time.Hour).UnixMilli(),
			},
		},
	}

	if err := client.FlySafe.RequestUnlock(gatewaySN, unlockReq); err != nil {
		log.Printf("申请解禁失败: %v", err)
	} else {
		log.Println("解禁申请已提交，等待审核...")
	}

	// 等待一段时间
	time.Sleep(5 * time.Second)

	// 示例2: 查询解禁状态
	log.Println("查询解禁状态...")
	if err := client.FlySafe.QueryUnlockStatus(gatewaySN, flightID); err != nil {
		log.Printf("查询解禁状态失败: %v", err)
	}

	time.Sleep(5 * time.Second)

	// 示例3: 取消解禁（如果需要）
	log.Println("取消解禁申请...")
	if err := client.FlySafe.CancelUnlock(gatewaySN, flightID); err != nil {
		log.Printf("取消解禁失败: %v", err)
	} else {
		log.Println("解禁已取消")
	}

	log.Println("远程解禁示例完成")
	time.Sleep(5 * time.Second)
}
