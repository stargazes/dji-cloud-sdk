package dji

import (
	"encoding/json"
	"fmt"
)

// AirSenseService AirSense空域感知服务
type AirSenseService struct {
	client *Client
}

// NewAirSenseService 创建AirSense服务
func NewAirSenseService(client *Client) *AirSenseService {
	return &AirSenseService{client: client}
}

// AirSenseData AirSense数据
type AirSenseData struct {
	Timestamp int64            `json:"timestamp"` // 时间戳
	Aircrafts []AirSenseTarget `json:"aircrafts"` // 检测到的飞行器列表
}

// AirSenseTarget AirSense目标
type AirSenseTarget struct {
	ICAO        string  `json:"icao"`         // ICAO地址
	Latitude    float64 `json:"latitude"`     // 纬度
	Longitude   float64 `json:"longitude"`    // 经度
	Altitude    float64 `json:"altitude"`     // 高度（米）
	Heading     float64 `json:"heading"`      // 航向（度）
	Speed       float64 `json:"speed"`        // 速度（m/s）
	Distance    float64 `json:"distance"`     // 距离（米）
	ThreatLevel int     `json:"threat_level"` // 威胁等级(0:无威胁, 1:低, 2:中, 3:高)
	CallSign    string  `json:"call_sign"`    // 呼号
}

// AirSenseAlert AirSense告警
type AirSenseAlert struct {
	AlertType  int            `json:"alert_type"`  // 告警类型(1:接近告警, 2:碰撞告警)
	AlertLevel int            `json:"alert_level"` // 告警等级(1:低, 2:中, 3:高)
	Target     AirSenseTarget `json:"target"`      // 目标信息
	Timestamp  int64          `json:"timestamp"`   // 时间戳
}

// 威胁等级
const (
	ThreatLevelNone   = 0 // 无威胁
	ThreatLevelLow    = 1 // 低威胁
	ThreatLevelMedium = 2 // 中威胁
	ThreatLevelHigh   = 3 // 高威胁
)

// 告警类型
const (
	AlertTypeApproach  = 1 // 接近告警
	AlertTypeCollision = 2 // 碰撞告警
)

// EnableAirSense 启用AirSense
func (s *AirSenseService) EnableAirSense(gatewaySN string, enable bool) error {
	method := "airsense_enable"
	if !enable {
		method = "airsense_disable"
	}

	msg := NewBaseMessage(method)
	msg.Data = map[string]interface{}{
		"enable": enable,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AirSense控制消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}
