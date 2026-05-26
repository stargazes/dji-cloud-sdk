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
		ClientID: "organization-client",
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

	// 示例1: 绑定设备到组织
	log.Println("绑定设备到组织...")

	bindReq := &dji.BindDevicesRequest{
		BindDevices: []dji.BindDevice{
			{
				SN:                "dock-sn-123456",
				DeviceCallsign:    "机场-01",
				DeviceModelKey:    "3-1-0", // DJI Dock 3
				OrganizationID:    "org-123",
				DeviceBindingCode: "binding-code-123",
			},
			{
				SN:                "drone-sn-789012",
				DeviceCallsign:    "飞行器-01",
				DeviceModelKey:    "0-67-0", // M3E/M3T
				OrganizationID:    "org-123",
				DeviceBindingCode: "binding-code-456",
			},
		},
	}

	if err := client.Organization.BindDevices(gatewaySN, bindReq); err != nil {
		log.Printf("绑定设备失败: %v", err)
	} else {
		log.Println("设备绑定请求已发送")
		log.Println("  - 机场: dock-sn-123456")
		log.Println("  - 飞行器: drone-sn-789012")
	}

	time.Sleep(5 * time.Second)

	// 示例2: 解绑设备
	log.Println("解绑设备...")

	deviceSNs := []string{
		"dock-sn-123456",
		"drone-sn-789012",
	}

	if err := client.Organization.UnbindDevices(gatewaySN, deviceSNs); err != nil {
		log.Printf("解绑设备失败: %v", err)
	} else {
		log.Println("设备解绑请求已发送")
	}

	log.Println("组织管理示例完成")
	time.Sleep(2 * time.Second)
}
