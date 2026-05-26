package dji

import (
	"encoding/json"
	"fmt"
)

// FlyRegionService 自定义飞行区服务
type FlyRegionService struct {
	client *Client
}

// NewFlyRegionService 创建自定义飞行区服务
func NewFlyRegionService(client *Client) *FlyRegionService {
	return &FlyRegionService{client: client}
}

// CustomFlyRegionRequest 自定义飞行区请求
type CustomFlyRegionRequest struct {
	File *FlyRegionFile `json:"file"` // 飞行区文件
}

// FlyRegionFile 飞行区文件
type FlyRegionFile struct {
	URL         string `json:"url"`         // 文件URL
	Fingerprint string `json:"fingerprint"` // 文件MD5签名
}

// UpdateCustomFlyRegion 更新自定义飞行区
func (s *FlyRegionService) UpdateCustomFlyRegion(gatewaySN string, req *CustomFlyRegionRequest) error {
	msg := NewBaseMessage("custom_fly_area_update")
	msg.Data = req
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化自定义飞行区更新消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SyncCustomFlyRegion 同步自定义飞行区
func (s *FlyRegionService) SyncCustomFlyRegion(gatewaySN string) error {
	msg := NewBaseMessage("custom_fly_area_sync")
	msg.Data = map[string]interface{}{}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化自定义飞行区同步消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}
