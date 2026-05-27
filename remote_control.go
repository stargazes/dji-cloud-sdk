package dji

import (
	"encoding/json"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// RemoteControlService 远程控制服务（高级DRC功能）
// 注意：这是"远程控制"模块，不同于"远程调试"(remote_ctrl.go)
// 远程控制使用 drc/down 和 drc/up Topic，提供高级飞行和负载控制功能
type RemoteControlService struct {
	client *Client
}

// NewRemoteControlService 创建远程控制服务
func NewRemoteControlService(client *Client) *RemoteControlService {
	return &RemoteControlService{client: client}
}

// ==================== 常量定义 ====================

// 夜景模式
const (
	NightModeOff  = 0 // 关闭
	NightModeOn   = 1 // 开启
	NightModeAuto = 2 // 自动
)

// 降噪等级
const (
	DenoiseLevelOff      = 0 // 关闭
	DenoiseLevelStandard = 1 // 标准降噪
	DenoiseLevelEnhanced = 2 // 增强降噪 15fps
	DenoiseLevelUltra    = 3 // 超强降噪 5fps
)

// 探照灯模式
const (
	SearchlightModeOff            = 0 // 关闭
	SearchlightModeOn             = 1 // 常亮
	SearchlightModeFlash          = 2 // 爆闪
	SearchlightModeFastFlash      = 3 // 快速爆闪
	SearchlightModeAlternateFlash = 4 // 交替爆闪
)

// 喊话器播放模式
const (
	SpeakerPlayModeSingle = 0 // 单次播放
	SpeakerPlayModeLoop   = 1 // 循环播放
)

// 喊话器工作模式
const (
	SpeakerWorkModeTTS      = 0 // TTS模式
	SpeakerWorkModeRealtime = 1 // 实时喊话
)

// TTS类型
const (
	TTSTypeMale   = 0 // 男声
	TTSTypeFemale = 1 // 女声
)

// TTS语言
const (
	TTSLanguageChinese = 0 // 中文
	TTSLanguageEnglish = 1 // 英文
)

// AI识别置信度模式
const (
	AIScoreModeInvalid = 0 // 无效值
	AIScoreModeCount   = 1 // 计数模式
	AIScoreModeRescue  = 2 // 搜救模式
	AIScoreModeCustom  = 3 // 用户自定义模式
)

// AI跟随状态
const (
	AISpotlightStateIdle      = 0 // 空闲
	AISpotlightStateWaiting   = 1 // 等待选择
	AISpotlightStateConfirm   = 2 // 等待确认
	AISpotlightStateTracking  = 3 // 跟随中
)

// 相机类型（远程控制专用）
const (
	RemoteControlCameraTypeWideAngle = "wide" // 广角
	RemoteControlCameraTypeZoomLens  = "zoom" // 变焦
	RemoteControlCameraTypeIR        = "ir"   // 红外
)

// 照片格式
const (
	PhotoFormatRJPEG  = 7  // RJPEG
	PhotoFormatDLT664 = 16 // DLT664
)

// ==================== 数据结构定义 ====================

// NightModeSetRequest 夜景模式设置请求
type NightModeSetRequest struct {
	PayloadIndex string `json:"payload_index"` // 相机枚举
	Mode         int    `json:"mode"`          // 夜景模式(0:关闭, 1:开启, 2:自动)
}

// DenoiseLevelSetRequest 降噪等级设置请求
type DenoiseLevelSetRequest struct {
	PayloadIndex string `json:"payload_index"` // 相机枚举
	Level        int    `json:"level"`         // 降噪等级(2:增强降噪, 3:超强降噪)
}

// NightVisionEnableRequest 黑白夜视使能请求
type NightVisionEnableRequest struct {
	PayloadIndex string `json:"payload_index"` // 相机枚举
	Enable       bool   `json:"enable"`        // 使能状态
}

// InfraredFillLightEnableRequest 近红外补光使能请求
type InfraredFillLightEnableRequest struct {
	PayloadIndex string `json:"payload_index"` // 相机枚举
	Enable       bool   `json:"enable"`        // 使能状态
}

// SearchlightBrightnessSetRequest 探照灯亮度设置请求
type SearchlightBrightnessSetRequest struct {
	PSDKIndex  int `json:"psdk_index"` // PSDK负载设备索引
	Group      int `json:"group"`      // 类型(0:主探照灯)
	Brightness int `json:"brightness"` // 亮度(1-100)
}

// SearchlightModeSetRequest 探照灯模式设置请求
type SearchlightModeSetRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
	Group     int `json:"group"`      // 类型(0:主探照灯)
	Mode      int `json:"mode"`       // 模式
}

// SearchlightFineTuningSetRequest 探照灯左右角度微调请求
type SearchlightFineTuningSetRequest struct {
	PSDKIndex int  `json:"psdk_index"` // PSDK负载设备索引
	Position  int  `json:"position"`   // 灯(0:左灯, 1:右灯)
	Value     int  `json:"value"`      // 值(-3° ~ +3°)
	Saved     bool `json:"saved"`      // 是否保存
}

// SearchlightCalibrationRequest 探照灯云台校准请求
type SearchlightCalibrationRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
}

// RemoteControlSpeakerPlayModeSetRequest 喊话器播放模式设置请求（远程控制）
type RemoteControlSpeakerPlayModeSetRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
	PlayMode  int `json:"play_mode"`  // 播放模式(0:单次, 1:循环)
}

// RemoteControlSpeakerTTSSetRequest 喊话器TTS设置请求（远程控制）
type RemoteControlSpeakerTTSSetRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
	Volume    int `json:"volume"`     // 音量(0-100)
	Type      int `json:"type"`       // 类型(0:男声, 1:女声)
	Language  int `json:"language"`   // 语言(0:中文, 1:英文)
	Speed     int `json:"speed"`      // 语速(0-100)
}

// RemoteControlSpeakerVolumeSetRequest 喊话器音量设置请求（远程控制）
type RemoteControlSpeakerVolumeSetRequest struct {
	PSDKIndex  int `json:"psdk_index"`  // PSDK负载设备索引
	PlayVolume int `json:"play_volume"` // 音量(1-100)
}

// RemoteControlSpeakerStopRequest 喊话器停止播放请求（远程控制）
type RemoteControlSpeakerStopRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
}

// RemoteControlSpeakerReplayRequest 喊话器重新播放请求（远程控制）
type RemoteControlSpeakerReplayRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
}

// RemoteControlSpeakerTTSPlayRequest 喊话器播放TTS文本请求（远程控制）
type RemoteControlSpeakerTTSPlayRequest struct {
	PSDKIndex int                    `json:"psdk_index"` // PSDK负载设备索引
	TTS       RemoteControlTTSData `json:"tts"`        // TTS数据
}

// RemoteControlTTSData TTS数据（远程控制）
type RemoteControlTTSData struct {
	Name string `json:"name"` // 文件名
	Text string `json:"text"` // 文本内容
	MD5  string `json:"md5"`  // MD5校验和
}

// RemoteControlPSDKInputBoxTextSetRequest PSDK文本框内容设置请求（远程控制）
type RemoteControlPSDKInputBoxTextSetRequest struct {
	PSDKIndex int    `json:"psdk_index"` // PSDK负载设备索引
	Value     string `json:"value"`      // 文本内容
}

// RemoteControlPSDKWidgetValueSetRequest PSDK控件值设置请求（远程控制）
type RemoteControlPSDKWidgetValueSetRequest struct {
	PSDKIndex int `json:"psdk_index"` // PSDK负载设备索引
	Index     int `json:"index"`      // 控件编号
	Value     int `json:"value"`      // 控件值
}

// NightLightsStateSetRequest 夜航灯设置请求
type NightLightsStateSetRequest struct {
	NightLightsState int `json:"night_lights_state"` // 状态(0:关闭, 1:开启)
}

// StealthStateSetRequest 隐蔽模式设置请求
type StealthStateSetRequest struct {
	StealthState int `json:"stealth_state"` // 隐蔽模式(0:关闭, 1:开启)
}

// CameraApertureSetRequest 相机光圈设置请求
type CameraApertureSetRequest struct {
	PayloadIndex  string `json:"payload_index"`  // 相机枚举
	CameraType    string `json:"camera_type"`    // 相机类型
	ApertureValue int    `json:"aperture_value"` // 光圈值
}

// CameraShutterSetRequest 相机快门设置请求
type CameraShutterSetRequest struct {
	PayloadIndex string `json:"payload_index"` // 相机枚举
	CameraType   string `json:"camera_type"`   // 相机类型
	ShutterValue int    `json:"shutter_value"` // 快门值
}

// CameraISOSetRequest 相机ISO设置请求
type CameraISOSetRequest struct {
	PayloadIndex string `json:"payload_index"` // 相机枚举
	CameraType   string `json:"camera_type"`   // 相机类型
	ISOValue     int    `json:"iso_value"`     // ISO值
}

// CameraMechanicalShutterSetRequest 机械快门设置请求
type CameraMechanicalShutterSetRequest struct {
	PayloadIndex            string `json:"payload_index"`             // 相机枚举
	CameraType              string `json:"camera_type"`               // 相机类型
	MechanicalShutterState  int    `json:"mechanical_shutter_state"`  // 机械快门状态(0:关闭, 1:开启)
}

// CameraDewarpingSetRequest 镜头去畸变设置请求
type CameraDewarpingSetRequest struct {
	PayloadIndex   string `json:"payload_index"`   // 相机枚举
	CameraType     string `json:"camera_type"`     // 相机类型
	DewarpingState int    `json:"dewarping_state"` // 去畸变状态(0:关闭, 1:开启)
}

// CameraPhotoFormatSetRequest 红外照片格式设置请求
type CameraPhotoFormatSetRequest struct {
	PayloadIndex string `json:"payload_index"` // 相机枚举
	PhotoFormat  int    `json:"photo_format"`  // 照片格式(7:RJPEG, 16:DLT664)
}

// AIModelSelectRequest AI模型选择请求
type AIModelSelectRequest struct {
	Index int `json:"index"` // 模型索引
}

// AIIdentifySetRequest AI识别开关设置请求
type AIIdentifySetRequest struct {
	On int `json:"on"` // AI识别开关(0:关闭, 1:开启)
}

// AISpotlightZoomSetRequest AI跟随开关设置请求
type AISpotlightZoomSetRequest struct {
	On int `json:"on"` // AI跟随开关(0:关闭, 1:开启)
}

// AISpotlightZoomTrackRequest AI识别目标跟随请求
type AISpotlightZoomTrackRequest struct {
	TargetIndex int `json:"target_index"` // 目标index
}

// AISpotlightZoomSelectRequest AI框选目标跟随请求
type AISpotlightZoomSelectRequest struct {
	CenterX float64 `json:"center_x"` // 框的中心点x坐标(0-10000)
	CenterY float64 `json:"center_y"` // 框的中心点y坐标(0-10000)
	Height  float64 `json:"height"`   // 框的高度(0-10000)
	Width   float64 `json:"width"`    // 框的宽度(0-10000)
}

// AIScoreModeSetRequest AI识别置信度模式设置请求
type AIScoreModeSetRequest struct {
	ScoreMode int `json:"score_mode"` // 置信度模式
}

// AIScoreSetRequest AI识别置信度设置请求
type AIScoreSetRequest struct {
	Score int `json:"score"` // 置信度分数(0-100)
}

// AIFilterSetRequest AI识别目标过滤列表设置请求
type AIFilterSetRequest struct {
	Filters []int `json:"filters"` // 过滤列表
}

// ==================== Service API方法 ====================

// SetNightMode 设置夜景模式
func (s *RemoteControlService) SetNightMode(gatewaySN string, payloadIndex string, mode int) error {
	msg := NewBaseMessage("drc_camera_night_mode_set")
	msg.Data = NightModeSetRequest{
		PayloadIndex: payloadIndex,
		Mode:         mode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化夜景模式设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetDenoiseLevel 设置降噪等级
func (s *RemoteControlService) SetDenoiseLevel(gatewaySN string, payloadIndex string, level int) error {
	msg := NewBaseMessage("drc_camera_denoise_level_set")
	msg.Data = DenoiseLevelSetRequest{
		PayloadIndex: payloadIndex,
		Level:        level,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化降噪等级设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// EnableNightVision 启用/禁用黑白夜视
func (s *RemoteControlService) EnableNightVision(gatewaySN string, payloadIndex string, enable bool) error {
	msg := NewBaseMessage("drc_camera_night_vision_enable")
	msg.Data = NightVisionEnableRequest{
		PayloadIndex: payloadIndex,
		Enable:       enable,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化黑白夜视使能消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// EnableInfraredFillLight 启用/禁用近红外补光
func (s *RemoteControlService) EnableInfraredFillLight(gatewaySN string, payloadIndex string, enable bool) error {
	msg := NewBaseMessage("drc_infrared_fill_light_enable")
	msg.Data = InfraredFillLightEnableRequest{
		PayloadIndex: payloadIndex,
		Enable:       enable,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化近红外补光使能消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ForceLanding 强制降落
func (s *RemoteControlService) ForceLanding(gatewaySN string) error {
	msg := NewBaseMessage("drc_force_landing")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化强制降落消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// EmergencyLanding 紧急降落
func (s *RemoteControlService) EmergencyLanding(gatewaySN string) error {
	msg := NewBaseMessage("drc_emergency_landing")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化紧急降落消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetSearchlightBrightness 设置探照灯亮度
func (s *RemoteControlService) SetSearchlightBrightness(gatewaySN string, psdkIndex int, group int, brightness int) error {
	msg := NewBaseMessage("drc_light_brightness_set")
	msg.Data = SearchlightBrightnessSetRequest{
		PSDKIndex:  psdkIndex,
		Group:      group,
		Brightness: brightness,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化探照灯亮度设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetSearchlightMode 设置探照灯模式
func (s *RemoteControlService) SetSearchlightMode(gatewaySN string, psdkIndex int, group int, mode int) error {
	msg := NewBaseMessage("drc_light_mode_set")
	msg.Data = SearchlightModeSetRequest{
		PSDKIndex: psdkIndex,
		Group:     group,
		Mode:      mode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化探照灯模式设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetSearchlightFineTuning 设置探照灯左右角度微调
func (s *RemoteControlService) SetSearchlightFineTuning(gatewaySN string, psdkIndex int, position int, value int, saved bool) error {
	msg := NewBaseMessage("drc_light_fine_tuning_set")
	msg.Data = SearchlightFineTuningSetRequest{
		PSDKIndex: psdkIndex,
		Position:  position,
		Value:     value,
		Saved:     saved,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化探照灯微调设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CalibrateSearchlight 探照灯云台校准
func (s *RemoteControlService) CalibrateSearchlight(gatewaySN string, psdkIndex int) error {
	msg := NewBaseMessage("drc_light_calibration")
	msg.Data = SearchlightCalibrationRequest{
		PSDKIndex: psdkIndex,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化探照灯校准消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetSpeakerPlayMode 设置喊话器播放模式
func (s *RemoteControlService) SetSpeakerPlayMode(gatewaySN string, psdkIndex int, playMode int) error {
	msg := NewBaseMessage("drc_speaker_play_mode_set")
	msg.Data = RemoteControlSpeakerPlayModeSetRequest{
		PSDKIndex: psdkIndex,
		PlayMode:  playMode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化喊话器播放模式设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetSpeakerTTS 设置喊话器TTS参数
func (s *RemoteControlService) SetSpeakerTTS(gatewaySN string, psdkIndex int, volume int, ttsType int, language int, speed int) error {
	msg := NewBaseMessage("drc_speaker_tts_set")
	msg.Data = RemoteControlSpeakerTTSSetRequest{
		PSDKIndex: psdkIndex,
		Volume:    volume,
		Type:      ttsType,
		Language:  language,
		Speed:     speed,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化喊话器TTS设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetSpeakerVolume 设置喊话器音量
func (s *RemoteControlService) SetSpeakerVolume(gatewaySN string, psdkIndex int, volume int) error {
	msg := NewBaseMessage("drc_speaker_play_volume_set")
	msg.Data = RemoteControlSpeakerVolumeSetRequest{
		PSDKIndex:  psdkIndex,
		PlayVolume: volume,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化喊话器音量设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// StopSpeaker 停止喊话器播放
func (s *RemoteControlService) StopSpeaker(gatewaySN string, psdkIndex int) error {
	msg := NewBaseMessage("drc_speaker_play_stop")
	msg.Data = RemoteControlSpeakerStopRequest{
		PSDKIndex: psdkIndex,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化喊话器停止播放消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ReplaySpeaker 重新播放喊话器
func (s *RemoteControlService) ReplaySpeaker(gatewaySN string, psdkIndex int) error {
	msg := NewBaseMessage("drc_speaker_replay")
	msg.Data = RemoteControlSpeakerReplayRequest{
		PSDKIndex: psdkIndex,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化喊话器重新播放消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// PlaySpeakerTTS 播放喊话器TTS文本
func (s *RemoteControlService) PlaySpeakerTTS(gatewaySN string, psdkIndex int, name string, text string, md5 string) error {
	msg := NewBaseMessage("drc_speaker_tts_play_start")
	msg.Data = RemoteControlSpeakerTTSPlayRequest{
		PSDKIndex: psdkIndex,
		TTS: RemoteControlTTSData{
			Name: name,
			Text: text,
			MD5:  md5,
		},
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化喊话器TTS播放消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetPSDKInputBoxText 设置PSDK文本框内容
func (s *RemoteControlService) SetPSDKInputBoxText(gatewaySN string, psdkIndex int, value string) error {
	msg := NewBaseMessage("drc_psdk_input_box_text_set")
	msg.Data = RemoteControlPSDKInputBoxTextSetRequest{
		PSDKIndex: psdkIndex,
		Value:     value,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化PSDK文本框设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetPSDKWidgetValue 设置PSDK控件值
func (s *RemoteControlService) SetPSDKWidgetValue(gatewaySN string, psdkIndex int, index int, value int) error {
	msg := NewBaseMessage("drc_psdk_widget_value_set")
	msg.Data = RemoteControlPSDKWidgetValueSetRequest{
		PSDKIndex: psdkIndex,
		Index:     index,
		Value:     value,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化PSDK控件值设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SubscribeDRCInitialState 订阅DRC初始状态
func (s *RemoteControlService) SubscribeDRCInitialState(gatewaySN string) error {
	msg := NewBaseMessage("drc_initial_state_subscribe")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化DRC初始状态订阅消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetNightLightsState 设置夜航灯状态
func (s *RemoteControlService) SetNightLightsState(gatewaySN string, state int) error {
	msg := NewBaseMessage("drc_night_lights_state_set")
	msg.Data = NightLightsStateSetRequest{
		NightLightsState: state,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化夜航灯设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetStealthState 设置隐蔽模式
func (s *RemoteControlService) SetStealthState(gatewaySN string, state int) error {
	msg := NewBaseMessage("drc_stealth_state_set")
	msg.Data = StealthStateSetRequest{
		StealthState: state,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化隐蔽模式设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetCameraAperture 设置相机光圈
func (s *RemoteControlService) SetCameraAperture(gatewaySN string, payloadIndex string, cameraType string, apertureValue int) error {
	msg := NewBaseMessage("drc_camera_aperture_value_set")
	msg.Data = CameraApertureSetRequest{
		PayloadIndex:  payloadIndex,
		CameraType:    cameraType,
		ApertureValue: apertureValue,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化相机光圈设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetCameraShutter 设置相机快门
func (s *RemoteControlService) SetCameraShutter(gatewaySN string, payloadIndex string, cameraType string, shutterValue int) error {
	msg := NewBaseMessage("drc_camera_shutter_set")
	msg.Data = CameraShutterSetRequest{
		PayloadIndex: payloadIndex,
		CameraType:   cameraType,
		ShutterValue: shutterValue,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化相机快门设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetCameraISO 设置相机ISO
func (s *RemoteControlService) SetCameraISO(gatewaySN string, payloadIndex string, cameraType string, isoValue int) error {
	msg := NewBaseMessage("drc_camera_iso_set")
	msg.Data = CameraISOSetRequest{
		PayloadIndex: payloadIndex,
		CameraType:   cameraType,
		ISOValue:     isoValue,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化相机ISO设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetCameraMechanicalShutter 设置机械快门
func (s *RemoteControlService) SetCameraMechanicalShutter(gatewaySN string, payloadIndex string, cameraType string, state int) error {
	msg := NewBaseMessage("drc_camera_mechanical_shutter_set")
	msg.Data = CameraMechanicalShutterSetRequest{
		PayloadIndex:           payloadIndex,
		CameraType:             cameraType,
		MechanicalShutterState: state,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化机械快门设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetCameraDewarping 设置镜头去畸变
func (s *RemoteControlService) SetCameraDewarping(gatewaySN string, payloadIndex string, cameraType string, state int) error {
	msg := NewBaseMessage("drc_camera_dewarping_set")
	msg.Data = CameraDewarpingSetRequest{
		PayloadIndex:   payloadIndex,
		CameraType:     cameraType,
		DewarpingState: state,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化镜头去畸变设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetCameraPhotoFormat 设置红外照片格式
func (s *RemoteControlService) SetCameraPhotoFormat(gatewaySN string, payloadIndex string, photoFormat int) error {
	msg := NewBaseMessage("drc_camera_photo_format_set")
	msg.Data = CameraPhotoFormatSetRequest{
		PayloadIndex: payloadIndex,
		PhotoFormat:  photoFormat,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化照片格式设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SelectAIModel 选择AI模型
func (s *RemoteControlService) SelectAIModel(gatewaySN string, index int) error {
	msg := NewBaseMessage("drc_ai_model_select")
	msg.Data = AIModelSelectRequest{
		Index: index,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI模型选择消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetAIIdentify 设置AI识别开关
func (s *RemoteControlService) SetAIIdentify(gatewaySN string, on int) error {
	msg := NewBaseMessage("drc_ai_identify_set")
	msg.Data = AIIdentifySetRequest{
		On: on,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI识别开关设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetAISpotlightZoom 设置AI跟随开关
func (s *RemoteControlService) SetAISpotlightZoom(gatewaySN string, on int) error {
	msg := NewBaseMessage("drc_ai_spotlight_zoom_set")
	msg.Data = AISpotlightZoomSetRequest{
		On: on,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI跟随开关设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// TrackAITarget AI识别目标跟随
func (s *RemoteControlService) TrackAITarget(gatewaySN string, targetIndex int) error {
	msg := NewBaseMessage("drc_ai_spotlight_zoom_track")
	msg.Data = AISpotlightZoomTrackRequest{
		TargetIndex: targetIndex,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI目标跟随消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SelectAITarget AI框选目标跟随
func (s *RemoteControlService) SelectAITarget(gatewaySN string, centerX float64, centerY float64, height float64, width float64) error {
	msg := NewBaseMessage("drc_ai_spotlight_zoom_select")
	msg.Data = AISpotlightZoomSelectRequest{
		CenterX: centerX,
		CenterY: centerY,
		Height:  height,
		Width:   width,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI框选目标消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ConfirmAITarget AI框选目标跟随确认
func (s *RemoteControlService) ConfirmAITarget(gatewaySN string) error {
	msg := NewBaseMessage("drc_ai_spotlight_zoom_confirm")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI目标确认消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// StopAITracking 停止目标跟随
func (s *RemoteControlService) StopAITracking(gatewaySN string) error {
	msg := NewBaseMessage("drc_ai_spotlight_zoom_stop")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化停止AI跟随消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetAIScoreMode 设置AI识别置信度模式
func (s *RemoteControlService) SetAIScoreMode(gatewaySN string, scoreMode int) error {
	msg := NewBaseMessage("drc_ai_identify_score_mode_set")
	msg.Data = AIScoreModeSetRequest{
		ScoreMode: scoreMode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI置信度模式设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetAIScore 设置AI识别置信度
func (s *RemoteControlService) SetAIScore(gatewaySN string, score int) error {
	msg := NewBaseMessage("drc_ai_identify_score_set")
	msg.Data = AIScoreSetRequest{
		Score: score,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI置信度设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ResetAIScore 重置AI识别置信度
func (s *RemoteControlService) ResetAIScore(gatewaySN string) error {
	msg := NewBaseMessage("drc_ai_identify_score_reset")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI置信度重置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetAIFilter 设置AI识别目标过滤列表
func (s *RemoteControlService) SetAIFilter(gatewaySN string, filters []int) error {
	msg := NewBaseMessage("drc_ai_identify_filter_set")
	msg.Data = AIFilterSetRequest{
		Filters: filters,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化AI过滤列表设置消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ==================== 事件订阅方法 ====================

// SubscribeDRCUp 订阅DRC上行消息（远程控制响应）
func (s *RemoteControlService) SubscribeDRCUp(gatewaySN string, handler mqtt.MessageHandler) error {
	topic := TopicDRCUp(gatewaySN)
	return s.client.Subscribe(topic, handler)
}
