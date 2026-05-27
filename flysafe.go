package dji

import (
	"encoding/json"
	"fmt"
)

// FlySafeService 远程解禁服务
type FlySafeService struct {
	client *Client
}

// NewFlySafeService 创建远程解禁服务
func NewFlySafeService(client *Client) *FlySafeService {
	return &FlySafeService{client: client}
}

// UnlockLicenseSwitchRequest 启用/禁用解禁证书请求
type UnlockLicenseSwitchRequest struct {
	LicenseID string `json:"license_id"` // 解禁证书ID
	Enable    int    `json:"enable"`     // 是否启用(0:禁用, 1:启用)
}

// UnlockLicenseUpdateRequest 更新解禁证书请求
type UnlockLicenseUpdateRequest struct {
	Licenses []UnlockLicense `json:"licenses"` // 解禁证书列表
}

// UnlockLicense 解禁证书
type UnlockLicense struct {
	LicenseID   string `json:"license_id"`   // 解禁证书ID
	LicenseData string `json:"license_data"` // 解禁证书数据(Base64编码)
}

// UnlockLicenseListRequest 获取解禁证书列表请求
type UnlockLicenseListRequest struct {
	// 空请求体
}

// UnlockLicenseListResponse 解禁证书列表响应
type UnlockLicenseListResponse struct {
	Licenses []UnlockLicenseInfo `json:"licenses"` // 解禁证书列表
}

// UnlockLicenseInfo 解禁证书信息
type UnlockLicenseInfo struct {
	LicenseID   string `json:"license_id"`   // 解禁证书ID
	LicenseName string `json:"license_name"` // 解禁证书名称
	Enable      int    `json:"enable"`       // 是否启用(0:禁用, 1:启用)
	ExpireTime  int64  `json:"expire_time"`  // 过期时间（毫秒时间戳）
	CreateTime  int64  `json:"create_time"`  // 创建时间（毫秒时间戳）
}

// SwitchUnlockLicense 启用/禁用设备的单个解禁证书
func (s *FlySafeService) SwitchUnlockLicense(gatewaySN string, licenseID string, enable bool) error {
	enableValue := 0
	if enable {
		enableValue = 1
	}

	msg := NewBaseMessage("unlock_license_switch")
	msg.Data = UnlockLicenseSwitchRequest{
		LicenseID: licenseID,
		Enable:    enableValue,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化解禁证书开关消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// UpdateUnlockLicense 更新设备的解禁证书
func (s *FlySafeService) UpdateUnlockLicense(gatewaySN string, licenses []UnlockLicense) error {
	msg := NewBaseMessage("unlock_license_update")
	msg.Data = UnlockLicenseUpdateRequest{
		Licenses: licenses,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化解禁证书更新消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GetUnlockLicenseList 获取设备的解禁证书列表
func (s *FlySafeService) GetUnlockLicenseList(gatewaySN string) error {
	msg := NewBaseMessage("unlock_license_list")
	msg.Data = UnlockLicenseListRequest{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化解禁证书列表请求失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}
