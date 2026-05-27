package main

import (
	"crypto/md5"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	// 创建客户端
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

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()

	fmt.Println("已连接到MQTT服务器")

	gatewaySN := "your-gateway-sn"
	psdkIndex := 2 // PSDK负载设备索引

	// ==================== 订阅事件 ====================
	fmt.Println("\n订阅PSDK事件...")

	// 订阅TTS播放进度
	err = client.PSDK.SubscribeSpeakerTTSPlayProgress(gatewaySN, func(progress *dji.SpeakerTTSPlayProgress) {
		fmt.Printf("TTS播放进度: 状态=%s, 进度=%d%%, 步骤=%s\n",
			progress.Output.Status,
			progress.Output.Progress.Percent,
			progress.Output.Progress.StepKey)
	})
	if err != nil {
		log.Printf("订阅TTS播放进度失败: %v", err)
	}

	// 订阅音频播放进度
	err = client.PSDK.SubscribeSpeakerAudioPlayProgress(gatewaySN, func(progress *dji.SpeakerAudioPlayProgress) {
		fmt.Printf("音频播放进度: 状态=%s, 进度=%d%%, 步骤=%s\n",
			progress.Output.Status,
			progress.Output.Progress.Percent,
			progress.Output.Progress.StepKey)
	})
	if err != nil {
		log.Printf("订阅音频播放进度失败: %v", err)
	}

	// 订阅PSDK浮窗文本
	err = client.PSDK.SubscribePSDKFloatingWindowText(gatewaySN, func(text *dji.PSDKFloatingWindowText) {
		fmt.Printf("PSDK浮窗文本: %s\n", text.Value)
	})
	if err != nil {
		log.Printf("订阅浮窗文本失败: %v", err)
	}

	// 订阅PSDK UI资源包上传结果
	err = client.PSDK.SubscribePSDKUIResourceUploadResult(gatewaySN, func(result *dji.PSDKUIResourceUploadResult) {
		fmt.Printf("UI资源上传结果: ObjectKey=%s, Size=%d, Result=%d\n",
			result.ObjectKey, result.Size, result.Result)
	})
	if err != nil {
		log.Printf("订阅UI资源上传结果失败: %v", err)
	}

	time.Sleep(2 * time.Second)

	// ==================== 演示PSDK功能 ====================
	fmt.Println("\n开始演示PSDK功能...")

	// 1. 设置喊话器音量
	fmt.Println("\n1. 设置喊话器音量...")
	if err := client.PSDK.SetSpeakerPlayVolume(gatewaySN, psdkIndex, 80); err != nil {
		log.Printf("设置音量失败: %v", err)
	} else {
		fmt.Println("已设置音量为80")
	}
	time.Sleep(1 * time.Second)

	// 2. 设置喊话器播放模式
	fmt.Println("\n2. 设置喊话器播放模式...")
	if err := client.PSDK.SetSpeakerPlayMode(gatewaySN, psdkIndex, dji.PlayModeSingle); err != nil {
		log.Printf("设置播放模式失败: %v", err)
	} else {
		fmt.Println("已设置为单次播放模式")
	}
	time.Sleep(1 * time.Second)

	// 3. 播放TTS文本
	fmt.Println("\n3. 播放TTS文本...")
	ttsText := "欢迎使用DJI Dock 3喊话器功能"
	ttsData := &dji.TTSData{
		Name: "welcome",
		Text: ttsText,
		MD5:  fmt.Sprintf("%x", md5.Sum([]byte(ttsText))),
	}
	if err := client.PSDK.StartSpeakerTTSPlay(gatewaySN, psdkIndex, ttsData); err != nil {
		log.Printf("播放TTS失败: %v", err)
	} else {
		fmt.Println("已发送TTS播放请求")
	}
	time.Sleep(5 * time.Second)

	// 4. 播放音频文件
	fmt.Println("\n4. 播放音频文件...")
	audioFile := &dji.AudioFile{
		Name:   "test_audio",
		URL:    "https://example.com/audio/test.pcm",
		MD5:    "e0ecd29bb44d9e08107aaccecdc6cae2",
		Format: "pcm",
	}
	if err := client.PSDK.StartSpeakerAudioPlay(gatewaySN, psdkIndex, audioFile); err != nil {
		log.Printf("播放音频失败: %v", err)
	} else {
		fmt.Println("已发送音频播放请求")
	}
	time.Sleep(5 * time.Second)

	// 5. 停止播放
	fmt.Println("\n5. 停止播放...")
	if err := client.PSDK.StopSpeakerPlay(gatewaySN, psdkIndex); err != nil {
		log.Printf("停止播放失败: %v", err)
	} else {
		fmt.Println("已停止播放")
	}
	time.Sleep(2 * time.Second)

	// 6. 重新播放
	fmt.Println("\n6. 重新播放...")
	if err := client.PSDK.ReplaySpeaker(gatewaySN, psdkIndex); err != nil {
		log.Printf("重新播放失败: %v", err)
	} else {
		fmt.Println("已发送重新播放请求")
	}
	time.Sleep(3 * time.Second)

	// 7. 发送文本框内容
	fmt.Println("\n7. 发送PSDK文本框内容...")
	if err := client.PSDK.SetPSDKInputBoxText(gatewaySN, psdkIndex, "Hello PSDK!"); err != nil {
		log.Printf("发送文本框内容失败: %v", err)
	} else {
		fmt.Println("已发送文本框内容")
	}
	time.Sleep(2 * time.Second)

	// 8. 设置控件值
	fmt.Println("\n8. 设置PSDK控件值...")
	if err := client.PSDK.SetPSDKWidgetValue(gatewaySN, psdkIndex, 1, 60); err != nil {
		log.Printf("设置控件值失败: %v", err)
	} else {
		fmt.Println("已设置控件1的值为60")
	}
	time.Sleep(2 * time.Second)

	// 9. 获取上传临时凭证（媒体）
	fmt.Println("\n9. 获取媒体上传临时凭证...")
	if err := client.PSDK.GetStorageConfig(gatewaySN, dji.StorageModuleMedia); err != nil {
		log.Printf("获取媒体凭证失败: %v", err)
	} else {
		fmt.Println("已请求媒体上传凭证")
	}
	time.Sleep(2 * time.Second)

	// 10. 获取上传临时凭证（PSDK UI资源）
	fmt.Println("\n10. 获取PSDK UI资源上传临时凭证...")
	if err := client.PSDK.GetStorageConfig(gatewaySN, dji.StorageModulePSDK); err != nil {
		log.Printf("获取PSDK凭证失败: %v", err)
	} else {
		fmt.Println("已请求PSDK UI资源上传凭证")
	}
	time.Sleep(2 * time.Second)

	// 11. 循环播放模式测试
	fmt.Println("\n11. 设置为循环播放模式...")
	if err := client.PSDK.SetSpeakerPlayMode(gatewaySN, psdkIndex, dji.PlayModeLoop); err != nil {
		log.Printf("设置循环播放失败: %v", err)
	} else {
		fmt.Println("已设置为循环播放模式")
	}
	time.Sleep(1 * time.Second)

	// 12. 调整音量
	fmt.Println("\n12. 调整音量到50...")
	if err := client.PSDK.SetSpeakerPlayVolume(gatewaySN, psdkIndex, 50); err != nil {
		log.Printf("调整音量失败: %v", err)
	} else {
		fmt.Println("已调整音量为50")
	}
	time.Sleep(1 * time.Second)

	// 13. 再次播放TTS
	fmt.Println("\n13. 再次播放TTS...")
	ttsData2 := &dji.TTSData{
		Name: "test2",
		Text: "这是第二次TTS播放测试",
		MD5:  fmt.Sprintf("%x", md5.Sum([]byte("这是第二次TTS播放测试"))),
	}
	if err := client.PSDK.StartSpeakerTTSPlay(gatewaySN, psdkIndex, ttsData2); err != nil {
		log.Printf("播放TTS失败: %v", err)
	} else {
		fmt.Println("已发送第二次TTS播放请求")
	}

	fmt.Println("\n所有PSDK功能演示完成！")
	fmt.Println("按 Ctrl+C 退出...")

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n正在断开连接...")
}
