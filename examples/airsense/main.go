package main

import (
	"encoding/json"
	"log"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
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

	// 注册回调（Connect会自动通配订阅）
	client.OnEvent(dji.EventMethodAirSenseData, func(gatewaySN string, data []byte) {
		var airSenseData dji.AirSenseData
		if err := json.Unmarshal(data, &airSenseData); err != nil {
			log.Printf("解析AirSense数据失败: %v", err)
			return
		}
		log.Printf("AirSense数据: 网关=%s, 检测到%d架飞行器", gatewaySN, len(airSenseData.Aircrafts))
		for i, ac := range airSenseData.Aircrafts {
			log.Printf("  飞行器%d: ICAO=%s, 距离=%.1fm, 威胁等级=%d", i+1, ac.ICAO, ac.Distance, ac.ThreatLevel)
		}
	})

	client.OnEvent(dji.EventMethodAirSenseAlert, func(gatewaySN string, data []byte) {
		var alert dji.AirSenseAlert
		if err := json.Unmarshal(data, &alert); err != nil {
			log.Printf("解析AirSense告警失败: %v", err)
			return
		}
		log.Printf("AirSense告警: 网关=%s, 类型=%d, 等级=%d, 距离=%.1fm",
			gatewaySN, alert.AlertType, alert.AlertLevel, alert.Target.Distance)
	})

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()

	gatewaySN := "your-gateway-sn"
	log.Println("启用AirSense...")
	client.AirSense.EnableAirSense(gatewaySN, true)
	log.Println("AirSense监控运行中，按Ctrl+C退出...")
	select {}
}
