package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	mqtt, err := dji.NewPahoMQTTClient(&dji.MQTTConfig{
		Broker:   "tcp://106.14.12.40:1883",
		ClientID: "platform_001",
		Username: "platform",
		Password: "123456",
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
	droneSN := "your-drone-sn"

	videoID := dji.BuildVideoID(droneSN, 39, 0, 7, 0)
	rtmpURL := dji.BuildRTMPURL("192.168.1.100", 1935, "live", "stream1")

	log.Println("开始RTMP直播...")
	client.Live.StartLive(gatewaySN, &dji.StartLiveRequest{
		URLType: dji.LiveURLTypeRTMP, URL: rtmpURL, VideoID: videoID, VideoQuality: dji.LiveQualityHD,
	})

	log.Println("直播已开始，等待30秒...")
	time.Sleep(30 * time.Second)

	log.Println("切换到超清...")
	client.Live.SetLiveQuality(gatewaySN, videoID, dji.LiveQualityUHD)
	time.Sleep(10 * time.Second)

	log.Println("切换到变焦镜头...")
	client.Live.ChangeLiveLens(gatewaySN, dji.VideoTypeZoom)
	time.Sleep(20 * time.Second)

	log.Println("停止直播...")
	client.Live.StopLive(gatewaySN, videoID)
	log.Println("完成")
}
