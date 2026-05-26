package dji

import (
	"encoding/json"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// PSDKService PSDK负载管理服务
type PSDKService struct {
	client *Client
}

// NewPSDKService 创建PSDK服务
func NewPSDKService(client *Client) *PSDKService {
	return &PSDKService{client: client}
}

// PSDKCommand PSDK命令
type PSDKCommand struct {
	PayloadIndex string                 `json:"payload_index"` // 负载索引(格式: type-subtype-gimbalindex)
	Command      string                 `json:"command"`       // 命令名称
	Params       map[string]interface{} `json:"params"`        // 命令参数
}

// PSDKCustomData PSDK自定义数据
type PSDKCustomData struct {
	PayloadIndex string `json:"payload_index"` // 负载索引
	Data         string `json:"data"`          // 自定义数据（Base64编码）
}

// PSDKDataUplink PSDK数据上行
type PSDKDataUplink struct {
	PayloadIndex string `json:"payload_index"` // 负载索引
	Data         string `json:"data"`          // 上行数据（Base64编码）
	Timestamp    int64  `json:"timestamp"`     // 时间戳
}

// PSDKDataDownlink PSDK数据下行
type PSDKDataDownlink struct {
	PayloadIndex string `json:"payload_index"` // 负载索引
	Data         string `json:"data"`          // 下行数据（Base64编码）
}

// SendPSDKCommand 发送PSDK命令
func (s *PSDKService) SendPSDKCommand(gatewaySN string, cmd *PSDKCommand) error {
	msg := NewBaseMessage("psdk_command")
	msg.Data = cmd

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化PSDK命令失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SendPSDKDataDownlink 发送PSDK下行数据
func (s *PSDKService) SendPSDKDataDownlink(gatewaySN string, data *PSDKDataDownlink) error {
	msg := NewBaseMessage("psdk_data_downlink")
	msg.Data = data

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化PSDK下行数据失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SubscribePSDKDataUplink 订阅PSDK上行数据
func (s *PSDKService) SubscribePSDKDataUplink(gatewaySN string, handler func(*PSDKDataUplink)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析PSDK上行数据事件失败: %v\n", err)
			return
		}

		if event.Method == "psdk_data_uplink" {
			var data PSDKDataUplink
			dataBytes, _ := json.Marshal(event.Data)
			if err := json.Unmarshal(dataBytes, &data); err != nil {
				fmt.Printf("解析PSDK上行数据失败: %v\n", err)
				return
			}
			handler(&data)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribePSDKStatus 订阅PSDK负载状态
func (s *PSDKService) SubscribePSDKStatus(gatewaySN string, handler func(*PSDKStatus)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析PSDK状态事件失败: %v\n", err)
			return
		}

		if event.Method == "psdk_status" {
			var status PSDKStatus
			dataBytes, _ := json.Marshal(event.Data)
			if err := json.Unmarshal(dataBytes, &status); err != nil {
				fmt.Printf("解析PSDK状态数据失败: %v\n", err)
				return
			}
			handler(&status)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// PSDKStatus PSDK负载状态
type PSDKStatus struct {
	PayloadIndex string                 `json:"payload_index"` // 负载索引
	Online       bool                   `json:"online"`        // 是否在线
	Status       map[string]interface{} `json:"status"`        // 状态数据
}
