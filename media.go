package dji

import (
	"encoding/json"
	"fmt"
	"time"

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

// HighestPriorityUploadEvent 媒体文件上传优先级上报事件
type HighestPriorityUploadEvent struct {
	FlightID string `json:"flight_id"` // 目前优先级最高的任务ID
}

// FileUploadCallbackEvent 媒体文件上传结果上报事件
type FileUploadCallbackEvent struct {
	File FileInfo `json:"file"` // 文件信息
}

// FileInfo 文件信息
type FileInfo struct {
	ObjectKey string       `json:"object_key"` // 文件在对象存储桶的Key
	Path      string       `json:"path"`       // 文件的业务路径
	Name      string       `json:"name"`       // 文件名称
	Ext       FileExt      `json:"ext"`        // 文件扩展内容
	Metadata  FileMetadata `json:"metadata"`   // 媒体元数据
}

// FileExt 文件扩展内容
type FileExt struct {
	FlightID        string `json:"flight_id"`         // 任务ID
	DroneModelKey   string `json:"drone_model_key"`   // 飞行器产品枚举值
	PayloadModelKey string `json:"payload_model_key"` // 负载产品枚举值
	IsOriginal      bool   `json:"is_original"`       // 是否为原图
}

// FileMetadata 媒体元数据
type FileMetadata struct {
	GimbalYawDegree  float64       `json:"gimbal_yaw_degree"` // 云台偏航角
	AbsoluteAltitude float64       `json:"absolute_altitude"` // 拍摄绝对高度
	RelativeAltitude float64       `json:"relative_altitude"` // 拍摄相对高度
	CreateTime       string        `json:"create_time"`       // 媒体拍摄时间
	ShootPosition    ShootPosition `json:"shoot_position"`    // 拍摄位置
}

// ShootPosition 拍摄位置
type ShootPosition struct {
	Lat float64 `json:"lat"` // 拍摄位置纬度
	Lng float64 `json:"lng"` // 拍摄位置经度
}

// UploadPrioritizeRequest 调整上传文件为最高优先级请求
type UploadPrioritizeRequest struct {
	FlightID string `json:"flight_id"` // 需要最高优先级上传的任务
}

// StorageConfigRequest 获取上传临时凭证请求
type StorageConfigRequest struct {
	Module int `json:"module"` // 模块枚举值 0:媒体
}

// StorageConfigResponse 上传临时凭证响应
type StorageConfigResponse struct {
	Result int                 `json:"result"` // 返回码，非0代表错误
	Output StorageConfigOutput `json:"output"` // 输出
}

// StorageConfigOutput 存储配置输出
type StorageConfigOutput struct {
	Bucket          string      `json:"bucket"`            // 对象存储桶名称
	Credentials     Credentials `json:"credentials"`       // 凭证信息
	Endpoint        string      `json:"endpoint"`          // 对外服务的访问域名
	Provider        string      `json:"provider"`          // 云厂商枚举值 ali/aws/minio
	Region          string      `json:"region"`            // 数据中心所在的地域
	ObjectKeyPrefix string      `json:"object_key_prefix"` // 对象存储桶的Key的前缀
}

// Credentials 凭证信息
type Credentials struct {
	AccessKeyID     string `json:"access_key_id"`     // 访问密钥ID
	AccessKeySecret string `json:"access_key_secret"` // 秘密访问密钥
	Expire          int    `json:"expire"`            // 访问密钥过期时间(秒)
	SecurityToken   string `json:"security_token"`    // 会话凭证
}

// ReportHighestPriorityUpload 媒体文件上传优先级上报
func (s *MediaService) ReportHighestPriorityUpload(gatewaySN string, flightID string) error {
	msg := &EventMessage{
		BaseMessage: BaseMessage{
			BID:       GenerateUUID(),
			TID:       GenerateUUID(),
			Timestamp: time.Now().UnixMilli(),
			Gateway:   gatewaySN,
			Method:    "highest_priority_upload_flighttask_media",
			Data: HighestPriorityUploadEvent{
				FlightID: flightID,
			},
		},
		NeedReply: 1,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化媒体优先级上报失败: %w", err)
	}

	topic := TopicEvents(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ReportFileUploadCallback 媒体文件上传结果上报
func (s *MediaService) ReportFileUploadCallback(gatewaySN string, fileInfo *FileInfo) error {
	msg := &EventMessage{
		BaseMessage: BaseMessage{
			BID:       GenerateUUID(),
			TID:       GenerateUUID(),
			Timestamp: time.Now().UnixMilli(),
			Gateway:   gatewaySN,
			Method:    "file_upload_callback",
			Data: FileUploadCallbackEvent{
				File: *fileInfo,
			},
		},
		NeedReply: 1,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化上传结果上报失败: %w", err)
	}

	topic := TopicEvents(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetUploadPrioritize 调整上传的文件为最高优先级
func (s *MediaService) SetUploadPrioritize(gatewaySN string, flightID string) error {
	msg := NewBaseMessage("upload_flighttask_media_prioritize")
	msg.Data = UploadPrioritizeRequest{
		FlightID: flightID,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化最高优先级设置失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GetStorageConfig 获取上传临时凭证
func (s *MediaService) GetStorageConfig(gatewaySN string) error {
	msg := NewBaseMessage("storage_config_get")
	msg.Data = StorageConfigRequest{
		Module: 0, // 0:媒体
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化获取凭证请求失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SubscribeStorageConfig 订阅上传临时凭证响应
func (s *MediaService) SubscribeStorageConfig(gatewaySN string, handler func(*StorageConfigResponse)) error {
	topic := fmt.Sprintf("thing/product/%s/requests_reply", gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var response struct {
			Method string                 `json:"method"`
			Data   *StorageConfigResponse `json:"data"`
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
