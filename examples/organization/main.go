package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	mqtt, err := dji.NewPahoMQTTClient(&dji.MQTTConfig{
		Broker:   "tcp://mqtt.example.com:1883",
		ClientID: "organization-client",
		Username: "username",
		Password: "password",
	})
	if err != nil {
		log.Fatalf("创建MQTT客户端失败: %v", err)
	}

	client, err := dji.NewClient(mqtt, nil)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()

	gatewaySN := "your-gateway-sn"

	log.Println("绑定机场到组织...")
	client.Organization.BindAirportToOrganization(gatewaySN, &dji.AirportOrganizationBindRequest{
		OrganizationID:    "org-123456",
		OrganizationName:  "测试组织",
		DeviceBindingCode: "binding-code-abc123",
		DeviceCallsign:    "机场-01",
	})
	time.Sleep(3 * time.Second)

	log.Println("查询设备绑定的组织信息...")
	client.Organization.GetAirportOrganization(gatewaySN)
	time.Sleep(3 * time.Second)

	log.Println("获取设备绑定状态...")
	client.Organization.GetAirportBindStatus(gatewaySN)

	log.Println("组织管理示例完成")
}
