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
		ClientID: "media-client",
		Username: "username",
		Password: "password",
	}

	client, err := dji.NewClient(config)
	if err != nil {
		log.Fatal(err)
	}

	if err := client.Connect(); err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect()

	gatewaySN := "your-gateway-sn"
	flightID := "flight-123"

	// 1. 订阅上传临时凭证响应
	client.Media.SubscribeUploadCredentials(gatewaySN, func(creds *dji.UploadCredentialsResponse) {
		log.Printf("收到上传凭证:")
		log.Printf("  Bucket: %s", creds.Bucket)
		log.Printf("  Region: %s", creds.Region)
		log.Printf("  Endpoint: %s", creds.Endpoint)
		log.Printf("  Provider: %s", creds.Provider)
		log.Printf("  ObjectKey: %s", creds.ObjectKey)
		log.Printf("  过期时间: %d", creds.ExpireTime)

		// 使用凭证上传文件到云存储
		// ... 上传逻辑 ...
	})

	// 2. 获取上传临时凭证
	log.Println("获取上传临时凭证...")
	credsReq := &dji.UploadCredentialsRequest{
		Bucket: "my-bucket",
		Region: "cn-hangzhou",
		Credentials: []dji.MediaFileInfo{
			{
				Fingerprint: "md5-hash-1",
				ObjectKey:   "media/2024/photo_001.jpg",
			},
			{
				Fingerprint: "md5-hash-2",
				ObjectKey:   "media/2024/photo_002.jpg",
			},
		},
	}

	if err := client.Media.GetUploadCredentials(gatewaySN, credsReq); err != nil {
		log.Printf("获取凭证失败: %v", err)
	}

	time.Sleep(2 * time.Second)

	// 3. 媒体文件上传优先级上报
	log.Println("上报媒体文件上传优先级...")
	priorityReq := &dji.MediaPriorityUploadRequest{
		FlightID: flightID,
		Files: []dji.MediaFileInfo{
			{
				Fingerprint: "md5-hash-1",
				ObjectKey:   "media/2024/photo_001.jpg",
			},
			{
				Fingerprint: "md5-hash-2",
				ObjectKey:   "media/2024/photo_002.jpg",
			},
		},
	}

	if err := client.Media.ReportMediaPriorityUpload(gatewaySN, priorityReq); err != nil {
		log.Printf("上报优先级失败: %v", err)
	}

	time.Sleep(1 * time.Second)

	// 4. 调整上传的文件为最高优先级
	log.Println("设置最高优先级上传...")
	highestReq := &dji.MediaHighestPriorityUploadRequest{
		FlightID: flightID,
		Files: []dji.MediaFileInfo{
			{
				Fingerprint: "md5-hash-1",
				ObjectKey:   "media/2024/photo_001.jpg",
			},
		},
	}

	if err := client.Media.SetMediaHighestPriorityUpload(gatewaySN, highestReq); err != nil {
		log.Printf("设置最高优先级失败: %v", err)
	}

	time.Sleep(5 * time.Second)

	// 5. 上传完成后，上报上传结果
	log.Println("上报上传结果...")
	resultReq := &dji.MediaUploadCallbackRequest{
		Result: dji.MediaUploadResult{
			Fingerprint: "md5-hash-1",
			ObjectKey:   "media/2024/photo_001.jpg",
			Status:      0, // 0:成功, 1:失败
		},
	}

	if err := client.Media.ReportMediaUploadResult(gatewaySN, resultReq); err != nil {
		log.Printf("上报结果失败: %v", err)
	}

	log.Println("媒体管理示例完成")
	time.Sleep(2 * time.Second)
}
