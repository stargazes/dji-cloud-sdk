package dji

import (
	"encoding/json"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// DRCService 指令飞行服务（Drone Remote Control）
type DRCService struct {
	client *Client
}

// NewDRCService 创建指令飞行服务
func NewDRCService(client *Client) *DRCService {
	return &DRCService{client: client}
}

// DRCCommand DRC指令
type DRCCommand struct {
	Method string                 `json:"method"` // 方法名
	Data   map[string]interface{} `json:"data"`   // 指令数据
}

// DroneControlData 飞行器控制数据
type DroneControlData struct {
	Seq int     `json:"seq"` // 序列号，确保指令按顺序执行
	X   float64 `json:"x"`   // X轴控制量
	Y   float64 `json:"y"`   // Y轴控制量
	H   float64 `json:"h"`   // 高度控制量
	W   float64 `json:"w"`   // 偏航控制量
}

// SendDRCCommand 发送DRC指令
func (s *DRCService) SendDRCCommand(gatewaySN string, cmd *DRCCommand) error {
	payload, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("序列化DRC指令失败: %w", err)
	}
	
	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DroneControl 飞行器控制
func (s *DRCService) DroneControl(gatewaySN string, data *DroneControlData) error {
	cmd := &DRCCommand{
		Method: "drone_control",
		Data: map[string]interface{}{
			"seq": data.Seq,
			"x":   data.X,
			"y":   data.Y,
			"h":   data.H,
			"w":   data.W,
		},
	}
	
	return s.SendDRCCommand(gatewaySN, cmd)
}

// SubscribeDRCUp 订阅DRC上行消息（设备响应）
func (s *DRCService) SubscribeDRCUp(gatewaySN string, handler func(*DRCResponse)) error {
	topic := TopicDRCUp(gatewaySN)
	
	callback := func(client mqtt.Client, msg mqtt.Message) {
		var response DRCResponse
		if err := json.Unmarshal(msg.Payload(), &response); err != nil {
			fmt.Printf("解析DRC响应失败: %v\n", err)
			return
		}
		handler(&response)
	}
	
	return s.client.Subscribe(topic, callback)
}

// DRCResponse DRC响应
type DRCResponse struct {
	Method string `json:"method"`
	Data   struct {
		Result int `json:"result"` // 返回码，非0代表错误
		Output struct {
			Seq int `json:"seq"` // 序列号
		} `json:"output"`
	} `json:"data"`
}

// DRC连接状态
const (
	DRCStateDisconnected = 0 // 未连接
	DRCStateConnecting   = 1 // 连接中
	DRCStateConnected    = 2 // 已连接
)
