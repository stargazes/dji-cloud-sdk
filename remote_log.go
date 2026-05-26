package dji

import (
	"encoding/json"
	"fmt"
)

// RemoteLogService 远程日志服务
type RemoteLogService struct {
	client *Client
}

// NewRemoteLogService 创建远程日志服务
func NewRemoteLogService(client *Client) *RemoteLogService {
	return &RemoteLogService{client: client}
}

// LogUploadRequest 日志上传请求
type LogUploadRequest struct {
	DeviceSN   string   `json:"device_sn"`   // 设备序列号
	LogModules []string `json:"log_modules"` // 日志模块列表
	StartTime  int64    `json:"start_time"`  // 开始时间（毫秒时间戳）
	EndTime    int64    `json:"end_time"`    // 结束时间（毫秒时间戳）
}

// RequestLogUpload 请求日志上传
func (s *RemoteLogService) RequestLogUpload(gatewaySN string, req *LogUploadRequest) error {
	msg := NewBaseMessage("fileupload_start")
	msg.Data = req
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化日志上传请求失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CancelLogUpload 取消日志上传
func (s *RemoteLogService) CancelLogUpload(gatewaySN string) error {
	msg := NewBaseMessage("fileupload_cancel")
	msg.Data = map[string]interface{}{}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化取消日志上传消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}
