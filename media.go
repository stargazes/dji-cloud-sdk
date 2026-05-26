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
	FileName     string `json:"file_name"`     // 文件名
	FileSize     int64  `json:"file_size"`     // 文件大小（字节）
	FileType     string `json:"file_type"`     // 文件类型
	CreateTime   int64  `json:"create_time"`   // 创建时间（毫秒时间戳）
	ThumbnailURL string `json:"thumbnail_url"` // 缩略图URL
	FileURL      string `json:"file_url"`      // 文件URL
	Fingerprint  string `json:"fingerprint"`   // 文件MD5
}

// 媒体文件类型
const (
	MediaTypePhoto = "photo" // 照片
	MediaTypeVideo = "video" // 视频
)

// MediaUploadRequest 媒体上传请求
type MediaUploadRequest struct {
	Files []MediaUploadFile `json:"files"` // 文件列表
}

// MediaUploadFile 上传文件信息
type MediaUploadFile struct {
	FileName    string `json:"file_name"`   // 文件名
	Fingerprint string `json:"fingerprint"` // 文件MD5
	ObjectKey   string `json:"object_key"`  // 对象存储key
}

// MediaFastUploadRequest 媒体快速上传请求
type MediaFastUploadRequest struct {
	FlightID string   `json:"flight_id"` // 任务ID
	Files    []string `json:"files"`     // 文件指纹列表
}

// MediaDownloadRequest 媒体下载请求
type MediaDownloadRequest struct {
	Files []MediaDownloadFile `json:"files"` // 文件列表
}

// MediaDownloadFile 下载文件信息
type MediaDownloadFile struct {
	FileName    string `json:"file_name"`   // 文件名
	Fingerprint string `json:"fingerprint"` // 文件MD5
}

// MediaDeleteRequest 媒体删除请求
type MediaDeleteRequest struct {
	Files []string `json:"files"` // 文件指纹列表
}

// RequestMediaUpload 请求媒体上传凭证
func (s *MediaService) RequestMediaUpload(gatewaySN string, req *MediaUploadRequest) error {
	msg := NewBaseMessage("media_upload_request")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化媒体上传请求失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// RequestMediaFastUpload 请求媒体快速上传
// 快速上传会自动上传任务产生的媒体文件
func (s *MediaService) RequestMediaFastUpload(gatewaySN string, req *MediaFastUploadRequest) error {
	msg := NewBaseMessage("media_fast_upload")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化快速上传请求失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// RequestMediaDownload 请求媒体下载
func (s *MediaService) RequestMediaDownload(gatewaySN string, req *MediaDownloadRequest) error {
	msg := NewBaseMessage("media_download_request")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化媒体下载请求失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DeleteMedia 删除媒体文件
func (s *MediaService) DeleteMedia(gatewaySN string, req *MediaDeleteRequest) error {
	msg := NewBaseMessage("media_delete")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化媒体删除请求失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GetMediaFileList 获取媒体文件列表
func (s *MediaService) GetMediaFileList(gatewaySN string) error {
	msg := NewBaseMessage("media_file_list_get")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化获取文件列表请求失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SubscribeMediaUploadProgress 订阅媒体上传进度
func (s *MediaService) SubscribeMediaUploadProgress(gatewaySN string, handler func(*MediaUploadProgress)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析媒体上传进度事件失败: %v\n", err)
			return
		}

		if event.Method == "media_upload_progress" {
			var progress MediaUploadProgress
			dataBytes, _ := json.Marshal(event.Data)
			if err := json.Unmarshal(dataBytes, &progress); err != nil {
				fmt.Printf("解析媒体上传进度数据失败: %v\n", err)
				return
			}
			handler(&progress)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// MediaUploadProgress 媒体上传进度
type MediaUploadProgress struct {
	FileName    string `json:"file_name"`   // 文件名
	Fingerprint string `json:"fingerprint"` // 文件MD5
	Progress    int    `json:"progress"`    // 上传进度(0-100)
	Status      string `json:"status"`      // 状态(uploading/success/failed)
	Result      int    `json:"result"`      // 结果码
}
