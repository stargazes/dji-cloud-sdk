package main

import (
	"log"
	"time"

	dji "github.com/yourusername/dji-dock3-sdk"
)

func main() {
	// 创建客户端配置
	config := &dji.ClientConfig{
		Broker:   "tcp://mqtt.example.com:1883",
		ClientID: "my-client-id",
		Username: "username",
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

	log.Println("成功连接到MQTT服务器")

	// 设备序列号
	gatewaySN := "your-gateway-sn"

	// 订阅设备OSD数据
	err = client.Device.SubscribeOSD(gatewaySN, func(osd *dji.OSDMessage) {
		log.Printf("收到OSD数据: Gateway=%s, Timestamp=%d", osd.Gateway, osd.Timestamp)
		
		// 获取特定属性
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
	if err != nil {
		log.Fatalf("订阅OSD失败: %v", err)
	}

	// 订阅设备State数据
	err = client.Device.SubscribeState(gatewaySN, func(state *dji.StateMessage) {
		log.Printf("收到State数据: Gateway=%s, Timestamp=%d", state.Gateway, state.Timestamp)
	})
	if err != nil {
		log.Fatalf("订阅State失败: %v", err)
	}

	log.Println("已订阅设备数据，等待消息...")

	// 保持运行
	select {}
}
