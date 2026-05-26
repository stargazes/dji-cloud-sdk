package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	// 创建客户端
	config := &dji.ClientConfig{
		Broker:   "tcp://106.14.12.40:1883",
		ClientID: "platform_001",
		Username: "platform",
		Password: "123456",
		Timeout:  30 * time.Second,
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
	droneSN := "your-drone-sn"

	// 构建视频流ID
	// 格式: {sn}/{camera_index}/{video_index}
	// camera_index格式: {type-subtype-gimbalindex}
	videoID := dji.BuildVideoID(droneSN, 39, 0, 7, 0)
	log.Printf("视频流ID: %s", videoID)

	// 方式1: 使用RTMP直播
	rtmpURL := dji.BuildRTMPURL("192.168.1.100", 1935, "live", "stream1")
	log.Printf("RTMP URL: %s", rtmpURL)

	liveReq := &dji.StartLiveRequest{
		URLType:      dji.LiveURLTypeRTMP,
		URL:          rtmpURL,
		VideoID:      videoID,
		VideoQuality: dji.LiveQualityHD,
	}

	log.Println("开始RTMP直播...")
	if err := client.Live.StartLive(gatewaySN, liveReq); err != nil {
		log.Fatalf("开始直播失败: %v", err)
	}

	log.Println("直播已开始，等待30秒...")
	time.Sleep(30 * time.Second)

	// 切换到超清
	log.Println("切换到超清...")
	if err := client.Live.SetLiveQuality(gatewaySN, videoID, dji.LiveQualityUHD); err != nil {
		log.Printf("设置清晰度失败: %v", err)
	}

	time.Sleep(10 * time.Second)

	// 切换镜头到变焦
	log.Println("切换到变焦镜头...")
	if err := client.Live.ChangeLiveLens(gatewaySN, dji.VideoTypeZoom); err != nil {
		log.Printf("切换镜头失败: %v", err)
	}

	time.Sleep(20 * time.Second)

	// 停止直播
	log.Println("停止直播...")
	if err := client.Live.StopLive(gatewaySN, videoID); err != nil {
		log.Printf("停止直播失败: %v", err)
	}

	log.Println("直播已停止")

	// 方式2: 使用WebRTC直播
	time.Sleep(5 * time.Second)
	webrtcURL := dji.BuildWebRTCURL("192.168.1.100", 8080, "live", "stream2")
	log.Printf("WebRTC URL: %s", webrtcURL)

	webrtcReq := &dji.StartLiveRequest{
		URLType:      dji.LiveURLTypeWebRTC,
		URL:          webrtcURL,
		VideoID:      videoID,
		VideoQuality: dji.LiveQualityHD,
	}

	log.Println("开始WebRTC直播...")
	if err := client.Live.StartLive(gatewaySN, webrtcReq); err != nil {
		log.Fatalf("开始WebRTC直播失败: %v", err)
	}

	log.Println("WebRTC直播已开始，保持运行...")
	time.Sleep(60 * time.Second)

	// 停止直播
	if err := client.Live.StopLive(gatewaySN, videoID); err != nil {
		log.Printf("停止直播失败: %v", err)
	}

	log.Println("完成")
}
