package main

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	// 创建客户端
	config := &dji.ClientConfig{
		Broker:   "tcp://mqtt.example.com:1883",
		ClientID: "psdk-client",
		Username: "username",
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

	gatewaySN := "your-gateway-sn"

	// PSDK负载索引（格式: type-subtype-gimbalindex）
	// 例如: 52-0-0 表示PSDK负载
	payloadIndex := "52-0-0"

	// 订阅PSDK上行数据
	err = client.PSDK.SubscribePSDKDataUplink(gatewaySN, func(data *dji.PSDKDataUplink) {
		log.Printf("收到PSDK上行数据:")
		log.Printf("  负载索引: %s", data.PayloadIndex)
		log.Printf("  时间戳: %d", data.Timestamp)

		// 解码Base64数据
		decoded, err := base64.StdEncoding.DecodeString(data.Data)
		if err != nil {
			log.Printf("  数据解码失败: %v", err)
		} else {
			log.Printf("  数据: %s", string(decoded))
		}
	})
	if err != nil {
		log.Fatalf("订阅PSDK上行数据失败: %v", err)
	}

	// 订阅PSDK负载状态
	err = client.PSDK.SubscribePSDKStatus(gatewaySN, func(status *dji.PSDKStatus) {
		log.Printf("PSDK负载状态更新:")
		log.Printf("  负载索引: %s", status.PayloadIndex)
		log.Printf("  在线状态: %v", status.Online)
		log.Printf("  状态数据: %+v", status.Status)
	})
	if err != nil {
		log.Fatalf("订阅PSDK状态失败: %v", err)
	}

	time.Sleep(2 * time.Second)

	// 示例1: 发送PSDK命令
	log.Println("发送PSDK命令...")
	cmd := &dji.PSDKCommand{
		PayloadIndex: payloadIndex,
		Command:      "take_photo",
		Params: map[string]interface{}{
			"mode":    "single",
			"quality": "high",
		},
	}

	if err := client.PSDK.SendPSDKCommand(gatewaySN, cmd); err != nil {
		log.Printf("发送PSDK命令失败: %v", err)
	} else {
		log.Println("PSDK命令已发送")
	}

	time.Sleep(2 * time.Second)

	// 示例2: 发送PSDK下行数据
	log.Println("发送PSDK下行数据...")

	// 准备要发送的数据
	customData := map[string]interface{}{
		"command": "set_parameter",
		"param1":  "value1",
		"param2":  123,
	}

	// 转换为JSON并Base64编码
	jsonData, _ := json.Marshal(customData)
	encodedData := base64.StdEncoding.EncodeToString(jsonData)

	downlink := &dji.PSDKDataDownlink{
		PayloadIndex: payloadIndex,
		Data:         encodedData,
	}

	if err := client.PSDK.SendPSDKDataDownlink(gatewaySN, downlink); err != nil {
		log.Printf("发送PSDK下行数据失败: %v", err)
	} else {
		log.Println("PSDK下行数据已发送")
	}

	time.Sleep(2 * time.Second)

	// 示例3: 发送更多命令
	log.Println("发送录像命令...")
	videoCmd := &dji.PSDKCommand{
		PayloadIndex: payloadIndex,
		Command:      "start_record",
		Params: map[string]interface{}{
			"resolution": "1080p",
			"fps":        30,
		},
	}

	if err := client.PSDK.SendPSDKCommand(gatewaySN, videoCmd); err != nil {
		log.Printf("发送录像命令失败: %v", err)
	}

	time.Sleep(10 * time.Second)

	log.Println("停止录像...")
	stopCmd := &dji.PSDKCommand{
		PayloadIndex: payloadIndex,
		Command:      "stop_record",
		Params:       map[string]interface{}{},
	}

	if err := client.PSDK.SendPSDKCommand(gatewaySN, stopCmd); err != nil {
		log.Printf("停止录像失败: %v", err)
	}

	log.Println("PSDK示例完成，保持运行监听数据...")
	time.Sleep(30 * time.Second)
}
