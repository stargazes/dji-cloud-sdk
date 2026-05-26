package dji

import (
	"encoding/json"
	"fmt"
)

// FirmwareService 固件升级服务
type FirmwareService struct {
	client *Client
}

// NewFirmwareService 创建固件升级服务
func NewFirmwareService(client *Client) *FirmwareService {
	return &FirmwareService{client: client}
}

// FirmwareUpgradeRequest 固件升级请求
type FirmwareUpgradeRequest struct {
	Devices []FirmwareDevice `json:"devices"` // 设备列表
}

// FirmwareDevice 固件设备信息
type FirmwareDevice struct {
	SN              string           `json:"sn"`               // 设备序列号
	DeviceModelKey  string           `json:"device_model_key"` // 设备型号
	FirmwareVersion string           `json:"firmware_version"` // 目标固件版本
	File            *FirmwareFile    `json:"file"`             // 固件文件
}

// FirmwareFile 固件文件
type FirmwareFile struct {
	URL         string `json:"url"`         // 文件URL
	Fingerprint string `json:"fingerprint"` // 文件MD5签名
	Size        int64  `json:"size"`        // 文件大小（字节）
}

// UpgradeFirmware 升级固件
func (s *FirmwareService) UpgradeFirmware(gatewaySN string, req *FirmwareUpgradeRequest) error {
	msg := NewBaseMessage("firmware_upgrade")
	msg.Data = req
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化固件升级消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CancelFirmwareUpgrade 取消固件升级
func (s *FirmwareService) CancelFirmwareUpgrade(gatewaySN string) error {
	msg := NewBaseMessage("firmware_upgrade_cancel")
	msg.Data = map[string]interface{}{}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化取消固件升级消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ConsistencyUpgrade 一致性升级
// 用于升级飞行器某些模块的固件版本与系统匹配版本
func (s *FirmwareService) ConsistencyUpgrade(gatewaySN string) error {
	msg := NewBaseMessage("firmware_consistency_upgrade")
	msg.Data = map[string]interface{}{}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化一致性升级消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}
