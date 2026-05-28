package main

import (
	"crypto/md5"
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
	config := &dji.ClientConfig{
		Broker:   "tcp://localhost:1883",
		ClientID: "psdk-client",
		Username: "admin",
		Password: "password",
	}

	client, err := dji.NewClient(config)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	// 注册回调（Connect会自动通配订阅）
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
	client.OnEvent(dji.EventMethodPSDKFloatingWindowText, func(gatewaySN string, data []byte) {
		var text dji.PSDKFloatingWindowText
		json.Unmarshal(data, &text)
		fmt.Printf("PSDK浮窗文本: 网关=%s, 内容=%s\n", gatewaySN, text.Value)
	})
	client.OnEvent(dji.EventMethodPSDKUIResourceUploadResult, func(gatewaySN string, data []byte) {
		var result dji.PSDKUIResourceUploadResult
		json.Unmarshal(data, &result)
		fmt.Printf("UI资源上传结果: 网关=%s, ObjectKey=%s\n", gatewaySN, result.ObjectKey)
	})

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()
	fmt.Println("已连接到MQTT服务器")

	gatewaySN := "your-gateway-sn"
	psdkIndex := 2

	fmt.Println("\n开始演示PSDK功能...")

	client.PSDK.SetSpeakerPlayVolume(gatewaySN, psdkIndex, 80)
	time.Sleep(1 * time.Second)

	client.PSDK.SetSpeakerPlayMode(gatewaySN, psdkIndex, dji.PlayModeSingle)
	time.Sleep(1 * time.Second)

	ttsText := "欢迎使用DJI Dock 3喊话器功能"
	client.PSDK.StartSpeakerTTSPlay(gatewaySN, psdkIndex, &dji.TTSData{
		Name: "welcome", Text: ttsText, MD5: fmt.Sprintf("%x", md5.Sum([]byte(ttsText))),
	})
	time.Sleep(5 * time.Second)

	client.PSDK.StopSpeakerPlay(gatewaySN, psdkIndex)
	time.Sleep(2 * time.Second)

	client.PSDK.SetPSDKInputBoxText(gatewaySN, psdkIndex, "Hello PSDK!")
	time.Sleep(2 * time.Second)

	client.PSDK.SetPSDKWidgetValue(gatewaySN, psdkIndex, 1, 60)
	time.Sleep(2 * time.Second)

	client.PSDK.GetStorageConfig(gatewaySN, dji.StorageModuleMedia)
	time.Sleep(2 * time.Second)

	client.PSDK.GetStorageConfig(gatewaySN, dji.StorageModulePSDK)
	time.Sleep(2 * time.Second)

	fmt.Println("\n所有PSDK功能演示完成！按 Ctrl+C 退出...")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	fmt.Println("\n正在断开连接...")
}
