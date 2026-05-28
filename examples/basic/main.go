package main

import (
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
	client.OnOSD(func(gatewaySN string, osd *dji.OSDMessage) {
		log.Printf("收到OSD数据: Gateway=%s, Timestamp=%d", gatewaySN, osd.Timestamp)
		if lat, ok := dji.GetDeviceProperty(osd.Data, dji.DevicePropertyKeys.Latitude); ok {
			log.Printf("  纬度: %v", lat)
		}
		if lon, ok := dji.GetDeviceProperty(osd.Data, dji.DevicePropertyKeys.Longitude); ok {
			log.Printf("  经度: %v", lon)
		}
		if temp, ok := dji.GetDeviceProperty(osd.Data, dji.DevicePropertyKeys.Temperature); ok {
			log.Printf("  温度: %v°C", temp)
		}
	})

	client.OnState(func(gatewaySN string, state *dji.StateMessage) {
		log.Printf("收到State数据: Gateway=%s, Timestamp=%d", gatewaySN, state.Timestamp)
	})

	if err := client.Connect(); err != nil {
		log.Fatalf("连接MQTT服务器失败: %v", err)
	}
	defer client.Disconnect()

	log.Println("成功连接到MQTT服务器")
	log.Println("已注册设备数据回调，等待消息...")
	select {}
}
