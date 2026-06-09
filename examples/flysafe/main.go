package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	mqtt, err := dji.NewPahoMQTTClient(&dji.MQTTConfig{
		Broker:   "tcp://mqtt.example.com:1883",
		ClientID: "flysafe-client",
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
	licenseID := "license-" + dji.GenerateUUID()

	log.Println("更新解禁证书...")
	licenses := []dji.UnlockLicense{{LicenseID: licenseID, LicenseData: "base64_encoded_license_data_here"}}
	client.FlySafe.UpdateUnlockLicense(gatewaySN, licenses)
	time.Sleep(2 * time.Second)

	log.Println("启用解禁证书...")
	client.FlySafe.SwitchUnlockLicense(gatewaySN, licenseID, true)
	time.Sleep(2 * time.Second)

	log.Println("获取解禁证书列表...")
	client.FlySafe.GetUnlockLicenseList(gatewaySN)
	time.Sleep(2 * time.Second)

	log.Println("远程解禁示例完成")
}
