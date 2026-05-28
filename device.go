package dji

import (
	"encoding/json"
	"fmt"
	"time"
)

// DeviceService 设备管理服务
type DeviceService struct {
	client *Client
}

// NewDeviceService 创建设备管理服务
func NewDeviceService(client *Client) *DeviceService {
	return &DeviceService{client: client}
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
		Timestamp: time.Now().UnixMilli(),
		Data:      topoData,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化拓扑更新消息失败: %w", err)
	}

	topic := TopicStatus(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GetDeviceProperty 从OSD或State数据中获取特定属性
func GetDeviceProperty(data map[string]interface{}, key string) (interface{}, bool) {
	value, exists := data[key]
	return value, exists
}

// DevicePropertyKeys 常用设备属性键名
var DevicePropertyKeys = struct {
	// 机场基本信息
	Latitude    string
	Longitude   string
	Height      string
	Heading     string
	ModeCode    string
	CoverState  string
	DroneInDock string

	// 电池信息
	DroneChargeState string
	BackupBattery    string
	BatteryStoreMode string

	// 环境信息
	Temperature string
	Humidity    string
	WindSpeed   string
	Rainfall    string

	// 网络状态
	NetworkState string
	WirelessLink string

	// 任务状态
	FlightTaskStepCode string
	JobNumber          string

	// 存储信息
	Storage         string
	MediaFileDetail string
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
