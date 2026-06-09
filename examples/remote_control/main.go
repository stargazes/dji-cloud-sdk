package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	mqtt, err := dji.NewPahoMQTTClient(&dji.MQTTConfig{
		Broker:   "tcp://localhost:1883",
		ClientID: "remote-control-example",
		Username: "admin",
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

	log.Println("已连接到MQTT服务器")

	gatewaySN := "your-gateway-sn"
	payloadIndex := "99-0-0" // M4TD相机

	// 夜景模式功能
	log.Println("\n=== 夜景模式功能 ===")
	client.RemoteControl.SetNightMode(gatewaySN, payloadIndex, dji.NightModeAuto)
	time.Sleep(1 * time.Second)

	// 探照灯控制
	log.Println("\n=== 探照灯控制 ===")
	psdkIndex := 1
	client.RemoteControl.SetSearchlightBrightness(gatewaySN, psdkIndex, 0, 80)
	time.Sleep(2 * time.Second)

	// 喊话器控制
	log.Println("\n=== 喊话器控制 ===")
	speakerIndex := 2
	client.RemoteControl.SetSpeakerTTS(gatewaySN, speakerIndex, 80, dji.TTSTypeFemale, dji.TTSLanguageChinese, 50)
	time.Sleep(2 * time.Second)

	// 飞行器控制
	log.Println("\n=== 飞行器控制 ===")
	client.RemoteControl.SetNightLightsState(gatewaySN, 1)
	time.Sleep(1 * time.Second)

	// 订阅DRC上行消息（点对点Topic）
	log.Println("\n=== 订阅DRC上行消息 ===")
	handler := func(msg *dji.Message) {
		log.Printf("收到DRC上行消息: %s", string(msg.Payload))
	}
	if err := client.RemoteControl.SubscribeDRCUp(gatewaySN, handler); err != nil {
		log.Printf("订阅DRC上行消息失败: %v", err)
	} else {
		log.Println("✓ 已订阅DRC上行消息")
	}

	log.Println("\n=== 远程控制示例完成 ===")
	select {}
}
