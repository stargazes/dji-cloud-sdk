package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	// 创建客户端配置
	config := &dji.ClientConfig{
		Broker:   "tcp://localhost:1883",
		ClientID: "remote-control-example",
		Username: "admin",
		Password: "password",
	}

	// 创建客户端
	client, err := dji.NewClient(config)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	// 连接到MQTT服务器
	if err := client.Connect(); err != nil {
		log.Fatalf("连接MQTT服务器失败: %v", err)
	}
	defer client.Disconnect()

	log.Println("已连接到MQTT服务器")

	gatewaySN := "your-gateway-sn"
	payloadIndex := "99-0-0" // M4TD相机

	// ==================== 夜景模式功能 ====================
	log.Println("\n=== 夜景模式功能 ===")

	// 设置夜景模式为自动
	if err := client.RemoteControl.SetNightMode(gatewaySN, payloadIndex, dji.NightModeAuto); err != nil {
		log.Printf("设置夜景模式失败: %v", err)
	} else {
		log.Println("✓ 设置夜景模式为自动")
	}

	// 设置降噪等级
	if err := client.RemoteControl.SetDenoiseLevel(gatewaySN, payloadIndex, dji.DenoiseLevelEnhanced); err != nil {
		log.Printf("设置降噪等级失败: %v", err)
	} else {
		log.Println("✓ 设置降噪等级为增强")
	}

	// 启用黑白夜视
	if err := client.RemoteControl.EnableNightVision(gatewaySN, payloadIndex, true); err != nil {
		log.Printf("启用黑白夜视失败: %v", err)
	} else {
		log.Println("✓ 启用黑白夜视")
	}

	// 启用近红外补光
	if err := client.RemoteControl.EnableInfraredFillLight(gatewaySN, payloadIndex, true); err != nil {
		log.Printf("启用近红外补光失败: %v", err)
	} else {
		log.Println("✓ 启用近红外补光")
	}

	time.Sleep(2 * time.Second)

	// ==================== 探照灯控制 ====================
	log.Println("\n=== 探照灯控制 ===")

	psdkIndex := 1 // 探照灯PSDK索引

	// 设置探照灯亮度
	if err := client.RemoteControl.SetSearchlightBrightness(gatewaySN, psdkIndex, 0, 80); err != nil {
		log.Printf("设置探照灯亮度失败: %v", err)
	} else {
		log.Println("✓ 设置探照灯亮度为80%")
	}

	// 设置探照灯模式为常亮
	if err := client.RemoteControl.SetSearchlightMode(gatewaySN, psdkIndex, 0, dji.SearchlightModeOn); err != nil {
		log.Printf("设置探照灯模式失败: %v", err)
	} else {
		log.Println("✓ 设置探照灯为常亮模式")
	}

	time.Sleep(2 * time.Second)

	// 设置探照灯模式为爆闪
	if err := client.RemoteControl.SetSearchlightMode(gatewaySN, psdkIndex, 0, dji.SearchlightModeFlash); err != nil {
		log.Printf("设置探照灯模式失败: %v", err)
	} else {
		log.Println("✓ 设置探照灯为爆闪模式")
	}

	// 探照灯云台校准
	if err := client.RemoteControl.CalibrateSearchlight(gatewaySN, psdkIndex); err != nil {
		log.Printf("探照灯云台校准失败: %v", err)
	} else {
		log.Println("✓ 开始探照灯云台校准")
	}

	time.Sleep(2 * time.Second)

	// ==================== 喊话器控制 ====================
	log.Println("\n=== 喊话器控制 ===")

	speakerIndex := 2 // 喊话器PSDK索引

	// 设置喊话器TTS参数
	if err := client.RemoteControl.SetSpeakerTTS(gatewaySN, speakerIndex, 80, dji.TTSTypeFemale, dji.TTSLanguageChinese, 50); err != nil {
		log.Printf("设置喊话器TTS参数失败: %v", err)
	} else {
		log.Println("✓ 设置喊话器TTS参数（女声、中文、音量80、语速50）")
	}

	// 设置喊话器播放模式
	if err := client.RemoteControl.SetSpeakerPlayMode(gatewaySN, speakerIndex, dji.SpeakerPlayModeLoop); err != nil {
		log.Printf("设置喊话器播放模式失败: %v", err)
	} else {
		log.Println("✓ 设置喊话器为循环播放模式")
	}

	// 播放TTS文本
	if err := client.RemoteControl.PlaySpeakerTTS(gatewaySN, speakerIndex, "warning.mp3", "请注意安全，保持距离", "abc123def456"); err != nil {
		log.Printf("播放TTS文本失败: %v", err)
	} else {
		log.Println("✓ 开始播放TTS文本")
	}

	time.Sleep(5 * time.Second)

	// 停止播放
	if err := client.RemoteControl.StopSpeaker(gatewaySN, speakerIndex); err != nil {
		log.Printf("停止喊话器失败: %v", err)
	} else {
		log.Println("✓ 停止喊话器播放")
	}

	time.Sleep(2 * time.Second)

	// ==================== 飞行器控制 ====================
	log.Println("\n=== 飞行器控制 ===")

	// 设置夜航灯
	if err := client.RemoteControl.SetNightLightsState(gatewaySN, 1); err != nil {
		log.Printf("设置夜航灯失败: %v", err)
	} else {
		log.Println("✓ 开启夜航灯")
	}

	// 设置隐蔽模式
	if err := client.RemoteControl.SetStealthState(gatewaySN, 1); err != nil {
		log.Printf("设置隐蔽模式失败: %v", err)
	} else {
		log.Println("✓ 开启隐蔽模式（关闭所有灯光）")
	}

	time.Sleep(2 * time.Second)

	// ==================== 相机控制 ====================
	log.Println("\n=== 相机控制 ===")

	// 设置相机光圈
	if err := client.RemoteControl.SetCameraAperture(gatewaySN, payloadIndex, "zoom", 280); err != nil {
		log.Printf("设置相机光圈失败: %v", err)
	} else {
		log.Println("✓ 设置变焦相机光圈为F2.8")
	}

	// 设置相机快门
	if err := client.RemoteControl.SetCameraShutter(gatewaySN, payloadIndex, "zoom", 30); err != nil {
		log.Printf("设置相机快门失败: %v", err)
	} else {
		log.Println("✓ 设置变焦相机快门为1/60s")
	}

	// 设置相机ISO
	if err := client.RemoteControl.SetCameraISO(gatewaySN, payloadIndex, "zoom", 5); err != nil {
		log.Printf("设置相机ISO失败: %v", err)
	} else {
		log.Println("✓ 设置变焦相机ISO为400")
	}

	// 设置红外照片格式
	if err := client.RemoteControl.SetCameraPhotoFormat(gatewaySN, payloadIndex, dji.PhotoFormatRJPEG); err != nil {
		log.Printf("设置照片格式失败: %v", err)
	} else {
		log.Println("✓ 设置红外照片格式为RJPEG")
	}

	time.Sleep(2 * time.Second)

	// ==================== AI功能控制 ====================
	log.Println("\n=== AI功能控制 ===")

	// 选择AI模型
	if err := client.RemoteControl.SelectAIModel(gatewaySN, 0); err != nil {
		log.Printf("选择AI模型失败: %v", err)
	} else {
		log.Println("✓ 选择AI模型0（DJI官方模型）")
	}

	// 开启AI识别
	if err := client.RemoteControl.SetAIIdentify(gatewaySN, 1); err != nil {
		log.Printf("开启AI识别失败: %v", err)
	} else {
		log.Println("✓ 开启AI识别")
	}

	// 开启AI跟随
	if err := client.RemoteControl.SetAISpotlightZoom(gatewaySN, 1); err != nil {
		log.Printf("开启AI跟随失败: %v", err)
	} else {
		log.Println("✓ 开启AI跟随")
	}

	// 设置AI识别置信度模式
	if err := client.RemoteControl.SetAIScoreMode(gatewaySN, dji.AIScoreModeCount); err != nil {
		log.Printf("设置AI置信度模式失败: %v", err)
	} else {
		log.Println("✓ 设置AI置信度模式为计数模式")
	}

	// 设置AI识别目标过滤列表
	filters := []int{1, 2, 3} // 过滤摩托车、自行车等
	if err := client.RemoteControl.SetAIFilter(gatewaySN, filters); err != nil {
		log.Printf("设置AI过滤列表失败: %v", err)
	} else {
		log.Println("✓ 设置AI识别目标过滤列表")
	}

	// AI框选目标跟随（框选画面中心区域）
	if err := client.RemoteControl.SelectAITarget(gatewaySN, 5000, 5000, 2000, 2000); err != nil {
		log.Printf("AI框选目标失败: %v", err)
	} else {
		log.Println("✓ AI框选目标（画面中心区域）")
	}

	time.Sleep(1 * time.Second)

	// 确认AI目标
	if err := client.RemoteControl.ConfirmAITarget(gatewaySN); err != nil {
		log.Printf("确认AI目标失败: %v", err)
	} else {
		log.Println("✓ 确认AI目标，开始跟随")
	}

	time.Sleep(5 * time.Second)

	// 停止AI跟随
	if err := client.RemoteControl.StopAITracking(gatewaySN); err != nil {
		log.Printf("停止AI跟随失败: %v", err)
	} else {
		log.Println("✓ 停止AI跟随")
	}

	time.Sleep(2 * time.Second)

	// ==================== 订阅DRC上行消息 ====================
	log.Println("\n=== 订阅DRC上行消息 ===")

	// mqtt.MessageHandler 的正确签名
	handler := func(client mqtt.Client, msg mqtt.Message) {
		log.Printf("收到DRC上行消息: %s", string(msg.Payload()))
	}

	if err := client.RemoteControl.SubscribeDRCUp(gatewaySN, handler); err != nil {
		log.Printf("订阅DRC上行消息失败: %v", err)
	} else {
		log.Println("✓ 已订阅DRC上行消息")
	}

	// ==================== PSDK控件控制 ====================
	log.Println("\n=== PSDK控件控制 ===")

	// 设置PSDK文本框内容
	if err := client.RemoteControl.SetPSDKInputBoxText(gatewaySN, 1, "测试文本"); err != nil {
		log.Printf("设置PSDK文本框失败: %v", err)
	} else {
		log.Println("✓ 设置PSDK文本框内容")
	}

	// 设置PSDK控件值
	if err := client.RemoteControl.SetPSDKWidgetValue(gatewaySN, 1, 1, 60); err != nil {
		log.Printf("设置PSDK控件值失败: %v", err)
	} else {
		log.Println("✓ 设置PSDK控件值")
	}

	// ==================== 订阅DRC初始状态 ====================
	if err := client.RemoteControl.SubscribeDRCInitialState(gatewaySN); err != nil {
		log.Printf("订阅DRC初始状态失败: %v", err)
	} else {
		log.Println("✓ 订阅DRC初始状态")
	}

	log.Println("\n=== 远程控制示例完成 ===")
	log.Println("注意：")
	log.Println("1. 远程控制功能需要飞行器处于DRC模式")
	log.Println("2. 探照灯和喊话器功能需要安装对应的PSDK负载")
	log.Println("3. AI功能需要飞行器支持AI识别和跟随")
	log.Println("4. 夜景模式功能仅M4TD等支持的机型可用")
	log.Println("5. 紧急降落和强制降落为危险操作，请谨慎使用")

	// 保持连接
	select {}
}
