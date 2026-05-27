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

// AirportOrganizationBindRequest 设备绑定到组织请求
type AirportOrganizationBindRequest struct {
	OrganizationID    string `json:"organization_id"`     // 组织ID
	OrganizationName  string `json:"organization_name"`   // 组织名称
	DeviceBindingCode string `json:"device_binding_code"` // 设备绑定码
	DeviceCallsign    string `json:"device_callsign"`     // 设备呼号
}

// AirportOrganizationGetRequest 查询设备绑定对应的组织信息请求
type AirportOrganizationGetRequest struct {
	// 空请求体
}

// AirportOrganizationGetResponse 组织信息响应
type AirportOrganizationGetResponse struct {
	OrganizationID   string `json:"organization_id"`   // 组织ID
	OrganizationName string `json:"organization_name"` // 组织名称
	DeviceCallsign   string `json:"device_callsign"`   // 设备呼号
}

// AirportBindStatusRequest 获取设备绑定信息请求
type AirportBindStatusRequest struct {
	// 空请求体
}

// AirportBindStatusResponse 设备绑定状态响应
type AirportBindStatusResponse struct {
	IsBound        int    `json:"is_bound"`        // 是否已绑定(0:未绑定, 1:已绑定)
	OrganizationID string `json:"organization_id"` // 组织ID
	DeviceCallsign string `json:"device_callsign"` // 设备呼号
}

// BindAirportToOrganization 设备绑定到组织
func (s *OrganizationService) BindAirportToOrganization(gatewaySN string, req *AirportOrganizationBindRequest) error {
	msg := NewBaseMessage("airport_organization_bind")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化设备绑定消息失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GetAirportOrganization 查询设备绑定对应的组织信息
func (s *OrganizationService) GetAirportOrganization(gatewaySN string) error {
	msg := NewBaseMessage("airport_organization_get")
	msg.Data = AirportOrganizationGetRequest{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化组织信息查询消息失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GetAirportBindStatus 获取设备绑定信息
func (s *OrganizationService) GetAirportBindStatus(gatewaySN string) error {
	msg := NewBaseMessage("airport_bind_status")
	msg.Data = AirportBindStatusRequest{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化绑定状态查询消息失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}
