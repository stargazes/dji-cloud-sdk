package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	mqtt, err := dji.NewPahoMQTTClient(&dji.MQTTConfig{
		Broker:   "tcp://localhost:1883",
		ClientID: "psdk-client",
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

	client.OnEvent(dji.EventMethodSpeakerTTSPlayProgress, func(gatewaySN string, data []byte) {
		var p dji.SpeakerTTSPlayProgress
		json.Unmarshal(data, &p)
		fmt.Printf("TTS播放进度: 网关=%s, 进度=%d%%\n", gatewaySN, p.Output.Progress.Percent)
	})
	client.OnEvent(dji.EventMethodSpeakerAudioPlayProgress, func(gatewaySN string, data []byte) {
		var p dji.SpeakerAudioPlayProgress
		json.Unmarshal(data, &p)
		fmt.Printf("音频播放进度: 网关=%s, 进度=%d%%\n", gatewaySN, p.Output.Progress.Percent)
	})

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()
	fmt.Println("已连接到MQTT服务器")

	fmt.Println("\n开始演示PSDK功能...")
	time.Sleep(1 * time.Second)

	fmt.Println("\n所有PSDK功能演示完成！按 Ctrl+C 退出...")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	fmt.Println("\n正在断开连接...")
}
