package dji

import (
	"encoding/json"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// FlySafeService 远程解禁服务
type FlySafeService struct {
	client *Client
}

// NewFlySafeService 创建远程解禁服务
func NewFlySafeService(client *Client) *FlySafeService {
	return &FlySafeService{client: client}
}

// UnlockRequest 解禁申请请求
type UnlockRequest struct {
	FlightID    string       `json:"flight_id"`    // 任务ID
	UnlockAreas []UnlockArea `json:"unlock_areas"` // 解禁区域列表
}

// UnlockArea 解禁区域
type UnlockArea struct {
	AreaID    string  `json:"area_id"`    // 区域ID
	Latitude  float64 `json:"latitude"`   // 纬度
	Longitude float64 `json:"longitude"`  // 经度
	Radius    float64 `json:"radius"`     // 半径（米）
	Height    float64 `json:"height"`     // 高度（米）
	BeginTime int64   `json:"begin_time"` // 开始时间（毫秒时间戳）
	EndTime   int64   `json:"end_time"`   // 结束时间（毫秒时间戳）
}

// UnlockStatusQuery 解禁状态查询
type UnlockStatusQuery struct {
	FlightID string `json:"flight_id"` // 任务ID
}

// UnlockStatus 解禁状态
type UnlockStatus struct {
	FlightID    string `json:"flight_id"`    // 任务ID
	Status      int    `json:"status"`       // 状态(0:待审核, 1:已批准, 2:已拒绝, 3:已过期)
	ApproveTime int64  `json:"approve_time"` // 批准时间
	ExpireTime  int64  `json:"expire_time"`  // 过期时间
	Reason      string `json:"reason"`       // 原因
}

// 解禁状态枚举
const (
	UnlockStatusPending  = 0 // 待审核
	UnlockStatusApproved = 1 // 已批准
	UnlockStatusRejected = 2 // 已拒绝
	UnlockStatusExpired  = 3 // 已过期
)

// RequestUnlock 申请解禁
func (s *FlySafeService) RequestUnlock(gatewaySN string, req *UnlockRequest) error {
	msg := NewBaseMessage("fly_area_unlock_request")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化解禁申请失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// QueryUnlockStatus 查询解禁状态
func (s *FlySafeService) QueryUnlockStatus(gatewaySN string, flightID string) error {
	msg := NewBaseMessage("fly_area_unlock_status_get")
	msg.Data = &UnlockStatusQuery{
		FlightID: flightID,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化解禁状态查询失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CancelUnlock 取消解禁
func (s *FlySafeService) CancelUnlock(gatewaySN string, flightID string) error {
	msg := NewBaseMessage("fly_area_unlock_cancel")
	msg.Data = map[string]interface{}{
		"flight_id": flightID,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化取消解禁失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SubscribeUnlockStatus 订阅解禁状态更新
func (s *FlySafeService) SubscribeUnlockStatus(gatewaySN string, handler func(*UnlockStatus)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析解禁状态事件失败: %v\n", err)
			return
		}

		if event.Method == "fly_area_unlock_status" {
			var status UnlockStatus
			dataBytes, _ := json.Marshal(event.Data)
			if err := json.Unmarshal(dataBytes, &status); err != nil {
				fmt.Printf("解析解禁状态数据失败: %v\n", err)
				return
			}
			handler(&status)
		}
	}

	return s.client.Subscribe(topic, callback)
}
