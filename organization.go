package dji

import (
	"encoding/json"
	"fmt"
)

// OrganizationService 组织管理服务
type OrganizationService struct {
	client *Client
}

// NewOrganizationService 创建组织管理服务
func NewOrganizationService(client *Client) *OrganizationService {
	return &OrganizationService{client: client}
}

// BindDevicesRequest 设备绑定请求
type BindDevicesRequest struct {
	BindDevices []BindDevice `json:"bind_devices"` // 绑定设备列表
}

// BindDevice 绑定设备信息
type BindDevice struct {
	SN                string `json:"sn"`                  // 设备序列号
	DeviceCallsign    string `json:"device_callsign"`     // 设备呼号
	DeviceModelKey    string `json:"device_model_key"`    // 设备型号（格式：domain-type-subtype）
	OrganizationID    string `json:"organization_id"`     // 组织ID
	DeviceBindingCode string `json:"device_binding_code"` // 设备绑定码
}

// BindDevices 绑定设备到组织
func (s *OrganizationService) BindDevices(gatewaySN string, req *BindDevicesRequest) error {
	msg := NewBaseMessage("bind_devices")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化设备绑定消息失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// UnbindDevices 解绑设备
func (s *OrganizationService) UnbindDevices(gatewaySN string, deviceSNs []string) error {
	msg := NewBaseMessage("unbind_devices")
	msg.Data = map[string]interface{}{
		"device_sns": deviceSNs,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化设备解绑消息失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}
