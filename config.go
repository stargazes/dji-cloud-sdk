package dji

import (
	"encoding/json"
	"fmt"
)

// ConfigService 配置更新服务
type ConfigService struct {
	client *Client
}

// NewConfigService 创建配置更新服务
func NewConfigService(client *Client) *ConfigService {
	return &ConfigService{client: client}
}

// ConfigUpdateRequest 配置更新请求
type ConfigUpdateRequest struct {
	ConfigScope string                 `json:"config_scope"` // 配置范围
	ConfigData  map[string]interface{} `json:"config_data"`  // 配置数据
}

// UpdateConfig 更新配置
func (s *ConfigService) UpdateConfig(gatewaySN string, req *ConfigUpdateRequest) error {
	msg := NewBaseMessage("config")
	msg.Data = req
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化配置更新消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// UpdateNTPConfig 更新NTP服务器配置
// 用于无法访问外网的云服务实现时钟同步
func (s *ConfigService) UpdateNTPConfig(gatewaySN string, ntpServerURL string) error {
	req := &ConfigUpdateRequest{
		ConfigScope: "ntp",
		ConfigData: map[string]interface{}{
			"ntp_server_url": ntpServerURL,
		},
	}
	
	return s.UpdateConfig(gatewaySN, req)
}
