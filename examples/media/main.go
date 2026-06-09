package main

import (
	"encoding/json"
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	mqtt, err := dji.NewPahoMQTTClient(&dji.MQTTConfig{
		Broker:   "tcp://mqtt.example.com:1883",
		ClientID: "media-client",
		Username: "username",
		Password: "password",
	})
	if err != nil {
		log.Fatal(err)
	}

	client, err := dji.NewClient(mqtt, nil)
	if err != nil {
		log.Fatal(err)
	}

	client.OnRequestsReply(func(gatewaySN string, msg *dji.RequestReply) {
		if msg.Method == "storage_config_get" {
			dataBytes, _ := json.Marshal(msg.Data)
			var resp dji.StorageConfigResponse
			json.Unmarshal(dataBytes, &resp)
			log.Printf("收到上传凭证: 网关=%s, Bucket=%s", gatewaySN, resp.Output.Bucket)
		}
	})

	if err := client.Connect(); err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect()

	gatewaySN := "your-gateway-sn"

	client.Media.GetStorageConfig(gatewaySN)
	time.Sleep(2 * time.Second)

	log.Println("媒体管理示例完成")
}
