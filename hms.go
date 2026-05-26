package dji

import (
	"encoding/json"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// HMSService HMS健康管理服务
type HMSService struct {
	client *Client
}

// NewHMSService 创建HMS健康管理服务
func NewHMSService(client *Client) *HMSService {
	return &HMSService{client: client}
}

// HMSMessage HMS消息
type HMSMessage struct {
	TID       string    `json:"tid"`
	BID       string    `json:"bid"`
	Timestamp int64     `json:"timestamp"`
	Gateway   string    `json:"gateway"`
	Method    string    `json:"method"`
	Data      []HMSInfo `json:"data"`
}

// HMSInfo HMS信息
type HMSInfo struct {
	SN           string `json:"sn"`            // 设备序列号
	TID          string `json:"tid"`           // 事务ID
	BID          string `json:"bid"`           // 业务ID
	DeviceIndex  string `json:"device_index"`  // 设备索引
	Level        int    `json:"level"`         // 告警等级(0:提示, 1:警告, 2:严重)
	ModuleIndex  int    `json:"module_index"`  // 模块索引
	Key          int    `json:"key"`           // HMS错误码
	CreateTime   int64  `json:"create_time"`   // 创建时间（毫秒时间戳）
	UpdateTime   int64  `json:"update_time"`   // 更新时间（毫秒时间戳）
}

// HMS告警等级
const (
	HMSLevelNotice   = 0 // 提示
	HMSLevelWarning  = 1 // 警告
	HMSLevelCritical = 2 // 严重
)

// SubscribeHMS 订阅HMS消息
func (s *HMSService) SubscribeHMS(gatewaySN string, handler func(*HMSMessage)) error {
	topic := TopicEvents(gatewaySN)
	
	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析HMS事件失败: %v\n", err)
			return
		}
		
		// 检查是否是HMS相关的事件
		if event.Method == "hms" {
			var hmsMsg HMSMessage
			if err := json.Unmarshal(msg.Payload(), &hmsMsg); err != nil {
				fmt.Printf("解析HMS消息失败: %v\n", err)
				return
			}
			handler(&hmsMsg)
		}
	}
	
	return s.client.Subscribe(topic, callback)
}
