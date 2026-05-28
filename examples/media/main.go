package main

import (
	"encoding/json"
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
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

	// 注册回调（Connect会自动通配订阅）
	client.OnRequestsReply(func(gatewaySN string, msg *dji.RequestReply) {
		if msg.Method == "storage_config_get" {
			dataBytes, _ := json.Marshal(msg.Data)
			var resp dji.StorageConfigResponse
			json.Unmarshal(dataBytes, &resp)
			log.Printf("收到上传凭证 (网关=%s): Bucket=%s, Region=%s", gatewaySN, resp.Output.Bucket, resp.Output.Region)
		}
	})

	if err := client.Connect(); err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect()

	gatewaySN := "your-gateway-sn"
	flightID := "flight-123"

	client.Media.GetStorageConfig(gatewaySN)
	time.Sleep(2 * time.Second)

	client.Media.ReportHighestPriorityUpload(gatewaySN, flightID)
	time.Sleep(1 * time.Second)

	client.Media.SetUploadPrioritize(gatewaySN, flightID)
	time.Sleep(5 * time.Second)

	client.Media.ReportFileUploadCallback(gatewaySN, &dji.FileInfo{
		ObjectKey: "b4cfaae6-bd9d-4cd0-8472-63b608c3c581/photo_001.jpg",
		Name:      "photo_001.jpg",
		Ext:       dji.FileExt{FlightID: flightID, IsOriginal: true},
		Metadata: dji.FileMetadata{
			CreateTime:    "2024-01-10 16:04:20",
			GimbalYawDegree: -91.40,
			AbsoluteAltitude: 56.311,
			RelativeAltitude: 41.124,
			ShootPosition: dji.ShootPosition{Lat: 22.907809968, Lng: 113.703482143},
		},
	})

	log.Println("媒体管理示例完成")
	time.Sleep(2 * time.Second)
}
