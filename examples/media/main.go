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
	client.Media.SubscribeStorageConfig(gatewaySN, func(resp *dji.StorageConfigResponse) {
		if resp.Result != 0 {
			log.Printf("获取凭证失败，错误码: %d", resp.Result)
			return
		}

		log.Printf("收到上传凭证:")
		log.Printf("  Bucket: %s", resp.Output.Bucket)
		log.Printf("  Region: %s", resp.Output.Region)
		log.Printf("  Endpoint: %s", resp.Output.Endpoint)
		log.Printf("  Provider: %s", resp.Output.Provider)
		log.Printf("  ObjectKeyPrefix: %s", resp.Output.ObjectKeyPrefix)
		log.Printf("  AccessKeyID: %s", resp.Output.Credentials.AccessKeyID)
		log.Printf("  过期时间: %d秒", resp.Output.Credentials.Expire)

		// 使用凭证上传文件到云存储（OSS/S3等）
		// uploadToCloud(resp.Output, fileData)
	})

	// 2. 获取上传临时凭证
	log.Println("获取上传临时凭证...")
	if err := client.Media.GetStorageConfig(gatewaySN); err != nil {
		log.Printf("获取凭证失败: %v", err)
	}

	time.Sleep(2 * time.Second)

	// 3. 媒体文件上传优先级上报
	log.Println("上报媒体文件上传优先级...")
	if err := client.Media.ReportHighestPriorityUpload(gatewaySN, flightID); err != nil {
		log.Printf("上报优先级失败: %v", err)
	}

	time.Sleep(1 * time.Second)

	// 4. 调整上传的文件为最高优先级
	log.Println("设置最高优先级上传...")
	if err := client.Media.SetUploadPrioritize(gatewaySN, flightID); err != nil {
		log.Printf("设置最高优先级失败: %v", err)
	}

	time.Sleep(5 * time.Second)

	// 5. 上传完成后，上报上传结果
	log.Println("上报上传结果...")
	fileInfo := &dji.FileInfo{
		ObjectKey: "b4cfaae6-bd9d-4cd0-8472-63b608c3c581/photo_001.jpg",
		Path:      "media/2024/01",
		Name:      "photo_001.jpg",
		Ext: dji.FileExt{
			FlightID:        flightID,
			DroneModelKey:   "0-67-0",
			PayloadModelKey: "52-0-0",
			IsOriginal:      true,
		},
		Metadata: dji.FileMetadata{
			GimbalYawDegree:  -91.40,
			AbsoluteAltitude: 56.311,
			RelativeAltitude: 41.124,
			CreateTime:       "2024-01-10 16:04:20",
			ShootPosition: dji.ShootPosition{
				Lat: 22.907809968,
				Lng: 113.703482143,
			},
		},
	}

	if err := client.Media.ReportFileUploadCallback(gatewaySN, fileInfo); err != nil {
		log.Printf("上报结果失败: %v", err)
	}

	log.Println("媒体管理示例完成")
	time.Sleep(2 * time.Second)
}
