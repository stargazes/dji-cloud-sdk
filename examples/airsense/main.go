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
		ClientID: "airsense-client",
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

	// 订阅AirSense数据
	err = client.AirSense.SubscribeAirSenseData(gatewaySN, func(data *dji.AirSenseData) {
		log.Printf("AirSense数据: 时间=%d, 检测到%d架飞行器",
			data.Timestamp, len(data.Aircrafts))

		for i, aircraft := range data.Aircrafts {
			log.Printf("  飞行器%d:", i+1)
			log.Printf("    ICAO: %s", aircraft.ICAO)
			log.Printf("    呼号: %s", aircraft.CallSign)
			log.Printf("    位置: 纬度=%.6f, 经度=%.6f, 高度=%.1fm",
				aircraft.Latitude, aircraft.Longitude, aircraft.Altitude)
			log.Printf("    距离: %.1fm", aircraft.Distance)
			log.Printf("    航向: %.1f°, 速度: %.1fm/s",
				aircraft.Heading, aircraft.Speed)

			// 威胁等级
			var threatLevel string
			switch aircraft.ThreatLevel {
			case dji.ThreatLevelNone:
				threatLevel = "无威胁"
			case dji.ThreatLevelLow:
				threatLevel = "低威胁"
			case dji.ThreatLevelMedium:
				threatLevel = "中威胁"
			case dji.ThreatLevelHigh:
				threatLevel = "高威胁"
			}
			log.Printf("    威胁等级: %s", threatLevel)
		}
	})
	if err != nil {
		log.Fatalf("订阅AirSense数据失败: %v", err)
	}

	// 订阅AirSense告警
	err = client.AirSense.SubscribeAirSenseAlert(gatewaySN, func(alert *dji.AirSenseAlert) {
		log.Println("⚠️  AirSense告警!")

		// 告警类型
		var alertType string
		switch alert.AlertType {
		case dji.AlertTypeApproach:
			alertType = "接近告警"
		case dji.AlertTypeCollision:
			alertType = "碰撞告警"
		}

		// 告警等级
		var alertLevel string
		switch alert.AlertLevel {
		case 1:
			alertLevel = "低"
		case 2:
			alertLevel = "中"
		case 3:
			alertLevel = "高"
		}

		log.Printf("  类型: %s", alertType)
		log.Printf("  等级: %s", alertLevel)
		log.Printf("  目标ICAO: %s", alert.Target.ICAO)
		log.Printf("  目标距离: %.1fm", alert.Target.Distance)
		log.Printf("  时间: %d", alert.Timestamp)

		// 根据告警等级采取行动
		if alert.AlertLevel >= 2 {
			log.Println("  ⚠️  建议采取规避措施!")
		}
	})
	if err != nil {
		log.Fatalf("订阅AirSense告警失败: %v", err)
	}

	// 启用AirSense
	log.Println("启用AirSense...")
	if err := client.AirSense.EnableAirSense(gatewaySN, true); err != nil {
		log.Printf("启用AirSense失败: %v", err)
	} else {
		log.Println("AirSense已启用")
	}

	log.Println("AirSense监控运行中，按Ctrl+C退出...")

	// 保持运行
	select {}
}
