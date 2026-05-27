package dji

import (
	"encoding/json"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// PSDKService PSDK负载管理服务（包含喊话器功能）
type PSDKService struct {
	client *Client
}

// NewPSDKService 创建PSDK服务
func NewPSDKService(client *Client) *PSDKService {
	return &PSDKService{client: client}
}

// ==================== 常量定义 ====================

// 播放模式
const (
	PlayModeSingle = 0 // 单次播放
	PlayModeLoop   = 1 // 循环播放(单曲)
)

// 存储模块类型
const (
	StorageModuleMedia = 0 // 媒体
	StorageModulePSDK  = 1 // PSDK UI资源
)

// ==================== 数据结构定义 ====================

// SpeakerPlayVolumeSetRequest 设置喊话器音量请求
type SpeakerPlayVolumeSetRequest struct {
	PSDKIndex  int `json:"psdk_index"`  // PSDK负载设备索引
	PlayVolume int `json:"play_volume"` // 喊话器音量(0-100)
}

// SpeakerPlayModeSetRequest 设置喊话器播放模式请求
type SpeakerPlayModeSetRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
	PlayMode  int `json:"play_mode"`  // 播放模式(0:单次, 1:循环)
}

// SpeakerPlayStopRequest 停止播放请求
type SpeakerPlayStopRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
}

// SpeakerReplayRequest 重新播放请求
type SpeakerReplayRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
}

// SpeakerTTSPlayStartRequest 开始播放TTS文本请求
type SpeakerTTSPlayStartRequest struct {
	PSDKIndex int     `json:"psdk_index"` // PSDK负载设备索引
	TTS       TTSData `json:"tts"`        // TTS数据
}

// TTSData TTS数据
type TTSData struct {
	Name string `json:"name"` // 文件名
	Text string `json:"text"` // 文本内容
	MD5  string `json:"md5"`  // 文件内容的MD5校验和
}

// SpeakerAudioPlayStartRequest 开始播放音频请求
type SpeakerAudioPlayStartRequest struct {
	PSDKIndex int       `json:"psdk_index"` // PSDK负载设备索引
	File      AudioFile `json:"file"`       // 音频文件
}

// AudioFile 音频文件
type AudioFile struct {
	Name   string `json:"name"`   // 文件名
	URL    string `json:"url"`    // 文件下载链接
	MD5    string `json:"md5"`    // 音频文件的MD5校验和
	Format string `json:"format"` // 文件格式(pcm)
}

// PSDKInputBoxTextSetRequest 发送文本框内容请求
type PSDKInputBoxTextSetRequest struct {
	PSDKIndex int    `json:"psdk_index"` // PSDK负载设备索引
	Value     string `json:"value"`      // 文本内容(最大128字节)
}

// PSDKWidgetValueSetRequest 设置控件值请求
type PSDKWidgetValueSetRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
	Index     int `json:"index"`      // 控件编号
	Value     int `json:"value"`      // 控件值
}

// StorageConfigGetRequest 获取上传临时凭证请求
type StorageConfigGetRequest struct {
	Module int `json:"module"` // 模块枚举值(0:媒体, 1:PSDK UI资源)
}

// StorageConfigGetResponse 上传临时凭证响应
type StorageConfigGetResponse struct {
	Bucket          string      `json:"bucket"`            // 对象存储桶名称
	Credentials     Credentials `json:"credentials"`       // 凭证信息
	Endpoint        string      `json:"endpoint"`          // 对外服务的访问域名
	Provider        string      `json:"provider"`          // 云厂商(ali/aws/minio)
	Region          string      `json:"region"`            // 数据中心所在的地域
	ObjectKeyPrefix string      `json:"object_key_prefix"` // 对象存储桶的key的前缀
}

// ==================== 事件数据结构 ====================

// SpeakerTTSPlayProgress TTS播放进度
type SpeakerTTSPlayProgress struct {
	Result int                       `json:"result"` // 结果返回码
	Output SpeakerTTSPlayProgressOut `json:"output"` // 输出
}

// SpeakerTTSPlayProgressOut TTS播放进度输出
type SpeakerTTSPlayProgressOut struct {
	PSDKIndex int                 `json:"psdk_index"` // PSDK负载设备索引
	Status    string              `json:"status"`     // 当前所处阶段(in_progress/ok)
	MD5       string              `json:"md5"`        // 文件内容的MD5校验和
	Progress  SpeakerPlayProgress `json:"progress"`   // 进度
}

// SpeakerPlayProgress 播放进度
type SpeakerPlayProgress struct {
	Percent int    `json:"percent"`  // 进度百分比(0-100)
	StepKey string `json:"step_key"` // 当前步骤
}

// SpeakerAudioPlayProgress 音频播放进度
type SpeakerAudioPlayProgress struct {
	Result int                         `json:"result"` // 结果返回码
	Output SpeakerAudioPlayProgressOut `json:"output"` // 输出
}

// SpeakerAudioPlayProgressOut 音频播放进度输出
type SpeakerAudioPlayProgressOut struct {
	PSDKIndex int                 `json:"psdk_index"` // PSDK负载设备索引
	Status    string              `json:"status"`     // 当前所处阶段(in_progress/ok)
	MD5       string              `json:"md5"`        // 文件内容的MD5校验和
	Progress  SpeakerPlayProgress `json:"progress"`   // 进度
}

// PSDKFloatingWindowText PSDK浮窗文本
type PSDKFloatingWindowText struct {
	PSDKIndex int    `json:"psdk_index"` // PSDK负载设备索引
	Value     string `json:"value"`      // 浮窗内容
}

// PSDKUIResourceUploadResult PSDK UI资源包上传结果
type PSDKUIResourceUploadResult struct {
	PSDKIndex int    `json:"psdk_index"` // PSDK负载设备索引
	ObjectKey string `json:"object_key"` // OSS对象
	Size      int    `json:"size"`       // 文件大小(字节)
	Result    int    `json:"result"`     // 错误码
}

// ==================== Service API方法 ====================

// SetSpeakerPlayVolume 设置喊话器音量
func (s *PSDKService) SetSpeakerPlayVolume(gatewaySN string, psdkIndex int, volume int) error {
	msg := NewBaseMessage("speaker_play_volume_set")
	msg.Data = SpeakerPlayVolumeSetRequest{
		PSDKIndex:  psdkIndex,
		PlayVolume: volume,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化设置音量消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetSpeakerPlayMode 设置喊话器播放模式
func (s *PSDKService) SetSpeakerPlayMode(gatewaySN string, psdkIndex int, playMode int) error {
	msg := NewBaseMessage("speaker_play_mode_set")
	msg.Data = SpeakerPlayModeSetRequest{
		PSDKIndex: psdkIndex,
		PlayMode:  playMode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化设置播放模式消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// StopSpeakerPlay 停止喊话器播放
func (s *PSDKService) StopSpeakerPlay(gatewaySN string, psdkIndex int) error {
	msg := NewBaseMessage("speaker_play_stop")
	msg.Data = SpeakerPlayStopRequest{
		PSDKIndex: psdkIndex,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化停止播放消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ReplaySpeaker 重新播放喊话器
func (s *PSDKService) ReplaySpeaker(gatewaySN string, psdkIndex int) error {
	msg := NewBaseMessage("speaker_replay")
	msg.Data = SpeakerReplayRequest{
		PSDKIndex: psdkIndex,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化重新播放消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// StartSpeakerTTSPlay 开始播放TTS文本
func (s *PSDKService) StartSpeakerTTSPlay(gatewaySN string, psdkIndex int, tts *TTSData) error {
	msg := NewBaseMessage("speaker_tts_play_start")
	msg.Data = SpeakerTTSPlayStartRequest{
		PSDKIndex: psdkIndex,
		TTS:       *tts,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化TTS播放消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// StartSpeakerAudioPlay 开始播放音频
func (s *PSDKService) StartSpeakerAudioPlay(gatewaySN string, psdkIndex int, file *AudioFile) error {
	msg := NewBaseMessage("speaker_audio_play_start")
	msg.Data = SpeakerAudioPlayStartRequest{
		PSDKIndex: psdkIndex,
		File:      *file,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化音频播放消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetPSDKInputBoxText 发送PSDK文本框内容
func (s *PSDKService) SetPSDKInputBoxText(gatewaySN string, psdkIndex int, text string) error {
	msg := NewBaseMessage("psdk_input_box_text_set")
	msg.Data = PSDKInputBoxTextSetRequest{
		PSDKIndex: psdkIndex,
		Value:     text,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化文本框内容消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetPSDKWidgetValue 设置PSDK控件值
func (s *PSDKService) SetPSDKWidgetValue(gatewaySN string, psdkIndex int, widgetIndex int, value int) error {
	msg := NewBaseMessage("psdk_widget_value_set")
	msg.Data = PSDKWidgetValueSetRequest{
		PSDKIndex: psdkIndex,
		Index:     widgetIndex,
		Value:     value,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化控件值消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ==================== Requests API方法 ====================

// GetStorageConfig 获取上传临时凭证
func (s *PSDKService) GetStorageConfig(gatewaySN string, module int) error {
	msg := NewBaseMessage("storage_config_get")
	msg.Data = StorageConfigGetRequest{
		Module: module,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化获取凭证消息失败: %w", err)
	}

	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ==================== Event API订阅方法 ====================

// SubscribeSpeakerTTSPlayProgress 订阅TTS播放进度
func (s *PSDKService) SubscribeSpeakerTTSPlayProgress(gatewaySN string, handler func(*SpeakerTTSPlayProgress)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "speaker_tts_play_start_progress" {
			dataBytes, _ := json.Marshal(event.Data)
			var progress SpeakerTTSPlayProgress
			if err := json.Unmarshal(dataBytes, &progress); err != nil {
				fmt.Printf("解析TTS播放进度失败: %v\n", err)
				return
			}
			handler(&progress)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribeSpeakerAudioPlayProgress 订阅音频播放进度
func (s *PSDKService) SubscribeSpeakerAudioPlayProgress(gatewaySN string, handler func(*SpeakerAudioPlayProgress)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "speaker_audio_play_start_progress" {
			dataBytes, _ := json.Marshal(event.Data)
			var progress SpeakerAudioPlayProgress
			if err := json.Unmarshal(dataBytes, &progress); err != nil {
				fmt.Printf("解析音频播放进度失败: %v\n", err)
				return
			}
			handler(&progress)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribePSDKFloatingWindowText 订阅PSDK浮窗文本
func (s *PSDKService) SubscribePSDKFloatingWindowText(gatewaySN string, handler func(*PSDKFloatingWindowText)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "psdk_floating_window_text" {
			dataBytes, _ := json.Marshal(event.Data)
			var text PSDKFloatingWindowText
			if err := json.Unmarshal(dataBytes, &text); err != nil {
				fmt.Printf("解析浮窗文本失败: %v\n", err)
				return
			}
			handler(&text)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribePSDKUIResourceUploadResult 订阅PSDK UI资源包上传结果
func (s *PSDKService) SubscribePSDKUIResourceUploadResult(gatewaySN string, handler func(*PSDKUIResourceUploadResult)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "psdk_ui_resource_upload_result" {
			dataBytes, _ := json.Marshal(event.Data)
			var result PSDKUIResourceUploadResult
			if err := json.Unmarshal(dataBytes, &result); err != nil {
				fmt.Printf("解析UI资源上传结果失败: %v\n", err)
				return
			}
			handler(&result)
		}
	}

	return s.client.Subscribe(topic, callback)
}
