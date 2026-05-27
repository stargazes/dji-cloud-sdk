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
	licenseID := "license-" + dji.GenerateUUID()

	// 示例1: 更新解禁证书
	log.Println("更新解禁证书...")
	licenses := []dji.UnlockLicense{
		{
			LicenseID:   licenseID,
			LicenseData: "base64_encoded_license_data_here", // 实际使用时需要Base64编码的证书数据
		},
	}

	if err := client.FlySafe.UpdateUnlockLicense(gatewaySN, licenses); err != nil {
		log.Printf("更新解禁证书失败: %v", err)
	} else {
		log.Println("解禁证书更新成功")
	}

	time.Sleep(2 * time.Second)

	// 示例2: 启用解禁证书
	log.Println("启用解禁证书...")
	if err := client.FlySafe.SwitchUnlockLicense(gatewaySN, licenseID, true); err != nil {
		log.Printf("启用解禁证书失败: %v", err)
	} else {
		log.Println("解禁证书已启用")
	}

	time.Sleep(2 * time.Second)

	// 示例3: 获取解禁证书列表
	log.Println("获取解禁证书列表...")
	if err := client.FlySafe.GetUnlockLicenseList(gatewaySN); err != nil {
		log.Printf("获取解禁证书列表失败: %v", err)
	} else {
		log.Println("解禁证书列表请求已发送")
	}

	time.Sleep(2 * time.Second)

	// 示例4: 禁用解禁证书
	log.Println("禁用解禁证书...")
	if err := client.FlySafe.SwitchUnlockLicense(gatewaySN, licenseID, false); err != nil {
		log.Printf("禁用解禁证书失败: %v", err)
	} else {
		log.Println("解禁证书已禁用")
	}

	log.Println("远程解禁示例完成")
	time.Sleep(2 * time.Second)
}
