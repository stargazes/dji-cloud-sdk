package dji

import (
	"encoding/json"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// MediaService 媒体管理服务
type MediaService struct {
	client *Client
}

// NewMediaService 创建媒体管理服务
func NewMediaService(client *Client) *MediaService {
	return &MediaService{client: client}
}

// MediaFileInfo 媒体文件信息
type MediaFileInfo struct {
	Fingerprint string `json:"fingerprint"` // 文件MD5
	ObjectKey   string `json:"object_key"`  // 对象存储key
}

// MediaPriorityUploadRequest 媒体文件上传优先级上报请求
type MediaPriorityUploadRequest struct {
	FlightID string          `json:"flight_id"` // 任务ID
	Files    []MediaFileInfo `json:"files"`     // 文件列表
}

// MediaHighestPriorityUploadRequest 调整上传文件为最高优先级请求
type MediaHighestPriorityUploadRequest struct {
	FlightID string          `json:"flight_id"` // 任务ID
	Files    []MediaFileInfo `json:"files"`     // 文件列表
}

// UploadCredentialsRequest 获取上传临时凭证请求
type UploadCredentialsRequest struct {
	Bucket      string          `json:"bucket"`       // 存储桶名称
	Region      string          `json:"region"`       // 区域
	Credentials []MediaFileInfo `json:"credentials"`  // 需要凭证的文件列表
}

// UploadCredentialsResponse 上传临时凭证响应
type UploadCredentialsResponse struct {
	Bucket          string `json:"bucket"`           // 存储桶名称
	Credentials     string `json:"credentials"`      // 临时凭证
	Endpoint        string `json:"endpoint"`         // 上传端点
	ObjectKey       string `json:"object_key"`       // 对象key
	Provider        string `json:"provider"`         // 云服务提供商
	Region          string `json:"region"`           // 区域
	ExpireTime      int64  `json:"expire_time"`      // 过期时间
}

// MediaUploadCallbackRequest 媒体文件上传结果上报
type MediaUploadCallbackRequest struct {
	Result MediaUploadResult `json:"result"` // 上传结果
}

// MediaUploadResult 媒体上传结果
type MediaUploadResult struct {
	Fingerprint string `json:"fingerprint"` // 文件MD5
	ObjectKey   string `json:"object_key"`  // 对象存储key
	Status      int    `json:"status"`      // 状态(0:成功, 1:失败)
}

// ReportMediaPriorityUpload 媒体文件上传优先级上报
func (s *MediaService) ReportMediaPriorityUpload(gatewaySN string, req *MediaPriorityUploadRequest) error {
	msg := NewBaseMessage("media_priority_upload")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化媒体优先级上报失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetMediaHighestPriorityUpload 调整上传的文件为最高优先级
func (s *MediaService) SetMediaHighestPriorityUpload(gatewaySN string, req *MediaHighestPriorityUploadRequest) error {
	msg := NewBaseMessage("media_highest_priority_upload")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化最高优先级设置失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GetUploadCredentials 获取上传临时凭证
func (s *MediaService) GetUploadCredentials(gatewaySN string, req *UploadCredentialsRequest) error {
	msg := NewBaseMessage("storage_config_get")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化获取凭证请求失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ReportMediaUploadResult 媒体文件上传结果上报
func (s *MediaService) ReportMediaUploadResult(gatewaySN string, req *MediaUploadCallbackRequest) error {
	msg := NewBaseMessage("media_upload_callback")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化上传结果上报失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SubscribeUploadCredentials 订阅上传临时凭证响应
func (s *MediaService) SubscribeUploadCredentials(gatewaySN string, handler func(*UploadCredentialsResponse)) error {
	topic := TopicRequests(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var response struct {
			Method string                     `json:"method"`
			Data   *UploadCredentialsResponse `json:"data"`
		}
		if err := json.Unmarshal(msg.Payload(), &response); err != nil {
			fmt.Printf("解析上传凭证响应失败: %v\n", err)
			return
		}

		if response.Method == "storage_config_get" && response.Data != nil {
			handler(response.Data)
		}
	}

	return s.client.Subscribe(topic, callback)
}
