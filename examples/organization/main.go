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

	// 示例1: 绑定机场到组织
	log.Println("绑定机场到组织...")

	bindReq := &dji.AirportOrganizationBindRequest{
		OrganizationID:    "org-123456",
		OrganizationName:  "测试组织",
		DeviceBindingCode: "binding-code-abc123",
		DeviceCallsign:    "机场-01",
	}

	if err := client.Organization.BindAirportToOrganization(gatewaySN, bindReq); err != nil {
		log.Printf("绑定机场失败: %v", err)
	} else {
		log.Println("机场绑定请求已发送")
		log.Printf("  - 组织ID: %s", bindReq.OrganizationID)
		log.Printf("  - 组织名称: %s", bindReq.OrganizationName)
		log.Printf("  - 设备呼号: %s", bindReq.DeviceCallsign)
	}

	time.Sleep(3 * time.Second)

	// 示例2: 查询设备绑定对应的组织信息
	log.Println("查询设备绑定的组织信息...")

	if err := client.Organization.GetAirportOrganization(gatewaySN); err != nil {
		log.Printf("查询组织信息失败: %v", err)
	} else {
		log.Println("组织信息查询请求已发送")
	}

	time.Sleep(3 * time.Second)

	// 示例3: 获取设备绑定状态
	log.Println("获取设备绑定状态...")

	if err := client.Organization.GetAirportBindStatus(gatewaySN); err != nil {
		log.Printf("获取绑定状态失败: %v", err)
	} else {
		log.Println("绑定状态查询请求已发送")
	}

	log.Println("组织管理示例完成")
	time.Sleep(2 * time.Second)
}
