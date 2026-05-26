package dji

import (
	"encoding/json"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// DeviceService 设备管理服务
type DeviceService struct {
	client *Client
}

// NewDeviceService 创建设备管理服务
func NewDeviceService(client *Client) *DeviceService {
	return &DeviceService{client: client}
}

// SubscribeOSD 订阅设备OSD数据（定频上报，0.5Hz）
func (s *DeviceService) SubscribeOSD(deviceSN string, handler OSDHandler) error {
	topic := TopicOSD(deviceSN)
	
	callback := func(client mqtt.Client, msg mqtt.Message) {
		var osdMsg OSDMessage
		if err := json.Unmarshal(msg.Payload(), &osdMsg); err != nil {
			fmt.Printf("解析OSD消息失败: %v\n", err)
			return
		}
		handler(&osdMsg)
	}
	
	return s.client.Subscribe(topic, callback)
}

// SubscribeState 订阅设备State数据（状态变化时上报）
func (s *DeviceService) SubscribeState(deviceSN string, handler StateHandler) error {
	topic := TopicState(deviceSN)
	
	callback := func(client mqtt.Client, msg mqtt.Message) {
		var stateMsg StateMessage
		if err := json.Unmarshal(msg.Payload(), &stateMsg); err != nil {
			fmt.Printf("解析State消息失败: %v\n", err)
			return
		}
		handler(&stateMsg)
	}
	
	return s.client.Subscribe(topic, callback)
}

// SetProperty 设置设备属性
func (s *DeviceService) SetProperty(gatewaySN string, properties PropertySetData) error {
	msg := NewBaseMessage("")
	msg.Data = properties
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化属性设置消息失败: %w", err)
	}
	
	topic := TopicPropertySet(gatewaySN)
	return s.client.Publish(topic, payload)
}

// UpdateTopology 更新设备拓扑（设备上下线）
func (s *DeviceService) UpdateTopology(gatewaySN string, topoData *UpdateTopoData) error {
	msg := &StatusMessage{
		TID:       GenerateUUID(),
		BID:       GenerateUUID(),
		Method:    "update_topo",
		Timestamp: msg.Timestamp,
		Data:      topoData,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化拓扑更新消息失败: %w", err)
	}
	
	topic := TopicStatus(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SubscribePropertySetReply 订阅属性设置回复
func (s *DeviceService) SubscribePropertySetReply(gatewaySN string, handler func(*PropertySetReply)) error {
	topic := TopicPropertySetReply(gatewaySN)
	
	callback := func(client mqtt.Client, msg mqtt.Message) {
		var reply PropertySetReply
		if err := json.Unmarshal(msg.Payload(), &reply); err != nil {
			fmt.Printf("解析属性设置回复失败: %v\n", err)
			return
		}
		handler(&reply)
	}
	
	return s.client.Subscribe(topic, callback)
}

// GetDeviceProperty 从OSD或State数据中获取特定属性
func GetDeviceProperty(data map[string]interface{}, key string) (interface{}, bool) {
	value, exists := data[key]
	return value, exists
}

// DevicePropertyKeys 常用设备属性键名
var DevicePropertyKeys = struct {
	// 机场基本信息
	Latitude              string
	Longitude             string
	Height                string
	Heading               string
	ModeCode              string
	CoverState            string
	DroneInDock           string
	
	// 电池信息
	DroneChargeState      string
	BackupBattery         string
	BatteryStoreMode      string
	
	// 环境信息
	Temperature           string
	Humidity              string
	WindSpeed             string
	Rainfall              string
	
	// 网络状态
	NetworkState          string
	WirelessLink          string
	
	// 任务状态
	FlightTaskStepCode    string
	JobNumber             string
	
	// 存储信息
	Storage               string
	MediaFileDetail       string
}{
	Latitude:           "latitude",
	Longitude:          "longitude",
	Height:             "height",
	Heading:            "heading",
	ModeCode:           "mode_code",
	CoverState:         "cover_state",
	DroneInDock:        "drone_in_dock",
	DroneChargeState:   "drone_charge_state",
	BackupBattery:      "backup_battery",
	BatteryStoreMode:   "battery_store_mode",
	Temperature:        "temperature",
	Humidity:           "humidity",
	WindSpeed:          "wind_speed",
	Rainfall:           "rainfall",
	NetworkState:       "network_state",
	WirelessLink:       "wireless_link",
	FlightTaskStepCode: "flighttask_step_code",
	JobNumber:          "job_number",
	Storage:            "storage",
	MediaFileDetail:    "media_file_detail",
}
