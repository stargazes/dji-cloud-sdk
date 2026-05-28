package dji

import "time"

// ==================== 事件方法名常量 ====================
// 配合 client.OnEvent(EventMethodXXX, handler) 使用，避免硬编码字符串
const (
	EventMethodHMS                       = "hms"                          // HMS 健康告警
	EventMethodFlightTaskProgress        = "flighttask_progress"          // 航线任务进度
	EventMethodAirSenseData              = "airsense_data"                // AirSense 空域感知数据
	EventMethodAirSenseAlert             = "airsense_alert"               // AirSense 空域感知告警
	EventMethodDRCStatusNotify           = "drc_status_notify"            // DRC 连接状态通知
	EventMethodObstacleAvoidanceNotify   = "obstacle_avoidance_notify"    // DRC 避障通知
	EventMethodFlyToPointProgress        = "fly_to_point_progress"        // DRC 飞向目标点进度
	EventMethodTakeoffToPointProgress    = "takeoff_to_point_progress"    // DRC 一键起飞进度
	EventMethodJoystickInvalidNotify     = "joystick_invalid_notify"      // DRC 摇杆失效通知
	EventMethodCameraPhotoTakeProgress   = "camera_photo_take_progress"   // DRC 拍照进度
	EventMethodSpeakerTTSPlayProgress    = "speaker_tts_play_start_progress"  // PSDK TTS 播放进度
	EventMethodSpeakerAudioPlayProgress  = "speaker_audio_play_start_progress" // PSDK 音频播放进度
	EventMethodPSDKFloatingWindowText   = "psdk_floating_window_text"     // PSDK 浮窗文本
	EventMethodPSDKUIResourceUploadResult = "psdk_ui_resource_upload_result" // PSDK UI 资源上传结果
)
type BaseMessage struct {
	TID       string      `json:"tid"`                  // 事务UUID
	BID       string      `json:"bid"`                  // 业务UUID
	Timestamp int64       `json:"timestamp"`            // 毫秒时间戳
	Gateway   string      `json:"gateway,omitempty"`    // 网关设备序列号
	Method    string      `json:"method,omitempty"`     // 方法名
	Data      interface{} `json:"data"`                 // 消息内容
	NeedReply int         `json:"need_reply,omitempty"` // 是否需要回复(0:不需要, 1:需要)
}

// ServiceReply 服务回复消息
type ServiceReply struct {
	BaseMessage
	Data ServiceReplyData `json:"data"`
}

// ServiceReplyData 服务回复数据
type ServiceReplyData struct {
	Result int         `json:"result"` // 返回码，非0代表错误
	Output interface{} `json:"output,omitempty"`
}

// OSDMessage OSD消息（定频上报）
type OSDMessage struct {
	BaseMessage
	Data map[string]interface{} `json:"data"`
}

// StateMessage State消息（状态变化上报）
type StateMessage struct {
	BaseMessage
	Data map[string]interface{} `json:"data"`
}

// EventMessage 事件消息
type EventMessage struct {
	BaseMessage
	NeedReply int `json:"need_reply"` // 是否需要回复
}

// RequestMessage 请求消息
type RequestMessage struct {
	BaseMessage
}

// RequestReply 请求回复
type RequestReply struct {
	BaseMessage
	Data RequestReplyData `json:"data"`
}

// RequestReplyData 请求回复数据
type RequestReplyData struct {
	Result int         `json:"result"` // 返回码
	Output interface{} `json:"output"`
}

// StatusMessage 设备状态消息
type StatusMessage struct {
	TID       string      `json:"tid"`
	BID       string      `json:"bid"`
	Method    string      `json:"method"`
	Timestamp int64       `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// UpdateTopoData 设备拓扑更新数据
type UpdateTopoData struct {
	Domain       string      `json:"domain"`        // 网关设备命名空间
	Type         int         `json:"type"`          // 网关设备产品类型
	SubType      int         `json:"sub_type"`      // 网关设备产品子类型
	DeviceSecret string      `json:"device_secret"` // 网关设备密钥
	Nonce        string      `json:"nonce"`         // nonce
	ThingVersion string      `json:"thing_version"` // 物模型版本
	SubDevices   []SubDevice `json:"sub_devices"`   // 子设备列表
}

// SubDevice 子设备信息
type SubDevice struct {
	SN           string `json:"sn"`            // 子设备序列号
	Domain       string `json:"domain"`        // 子设备命名空间
	Type         int    `json:"type"`          // 子设备产品类型
	SubType      int    `json:"sub_type"`      // 子设备产品子类型
	Index        string `json:"index"`         // 连接网关设备的通道索引
	DeviceSecret string `json:"device_secret"` // 子设备密钥
	Nonce        string `json:"nonce"`         // nonce
	ThingVersion string `json:"thing_version"` // 物模型版本
}

// PropertySetData 属性设置数据
type PropertySetData map[string]interface{}

// PropertySetReply 属性设置回复
type PropertySetReply struct {
	BaseMessage
	Data map[string]PropertySetResult `json:"data"`
}

// PropertySetResult 属性设置结果
type PropertySetResult struct {
	Result int `json:"result"` // 0:成功, 1:失败, 2:超时
}

// TaskStatus 任务状态枚举
type TaskStatus string

const (
	TaskStatusSent          TaskStatus = "sent"           // 已下发
	TaskStatusInProgress    TaskStatus = "in_progress"    // 执行中
	TaskStatusOK            TaskStatus = "ok"             // 执行成功
	TaskStatusFailed        TaskStatus = "failed"         // 失败
	TaskStatusCanceled      TaskStatus = "canceled"       // 取消或终止
	TaskStatusPaused        TaskStatus = "paused"         // 暂停
	TaskStatusRejected      TaskStatus = "rejected"       // 拒绝
	TaskStatusTimeout       TaskStatus = "timeout"        // 超时
	TaskStatusPartiallyDone TaskStatus = "partially_done" // 部分完成
)

// TaskType 任务类型
type TaskType int

const (
	TaskTypeImmediate   TaskType = 0 // 立即任务
	TaskTypeScheduled   TaskType = 1 // 定时任务
	TaskTypeConditional TaskType = 2 // 条件任务
)

// RTHMode 返航模式
type RTHMode int

const (
	RTHModeIntelligent RTHMode = 0 // 智能高度
	RTHModeFixed       RTHMode = 1 // 设定高度
)

// OutOfControlAction 失控动作
type OutOfControlAction int

const (
	OutOfControlActionRTH   OutOfControlAction = 0 // 返航
	OutOfControlActionHover OutOfControlAction = 1 // 悬停
	OutOfControlActionLand  OutOfControlAction = 2 // 降落
)

// WaylinePrecisionType 航线精度类型
type WaylinePrecisionType int

const (
	WaylinePrecisionGPS WaylinePrecisionType = 0 // GPS任务
	WaylinePrecisionRTK WaylinePrecisionType = 1 // 高精度RTK任务
)

// LiveURLType 直播协议类型
type LiveURLType int

const (
	LiveURLTypeRTMP    LiveURLType = 1 // RTMP
	LiveURLTypeGB28181 LiveURLType = 3 // GB28181
	LiveURLTypeWebRTC  LiveURLType = 4 // WebRTC
)

// LiveQuality 直播质量
type LiveQuality int

const (
	LiveQualityAdaptive LiveQuality = 0 // 自适应
	LiveQualitySmooth   LiveQuality = 1 // 流畅 960*540 512Kbps
	LiveQualitySD       LiveQuality = 2 // 标清 1280*720 1Mbps
	LiveQualityHD       LiveQuality = 3 // 高清 1280*720 1.5Mbps
	LiveQualityUHD      LiveQuality = 4 // 超清 1920*1080 3Mbps
)

// VideoType 视频镜头类型
type VideoType string

const (
	VideoTypeNormal VideoType = "normal" // 默认
	VideoTypeWide   VideoType = "wide"   // 广角
	VideoTypeZoom   VideoType = "zoom"   // 变焦
	VideoTypeIR     VideoType = "ir"     // 红外
)

// CameraPosition FPV位置
type CameraPosition int

const (
	CameraPositionInside  CameraPosition = 0 // 舱内
	CameraPositionOutside CameraPosition = 1 // 舱外
)

// NewBaseMessage 创建基础消息
func NewBaseMessage(method string) *BaseMessage {
	return &BaseMessage{
		TID:       GenerateUUID(),
		BID:       GenerateUUID(),
		Timestamp: time.Now().UnixMilli(),
		Method:    method,
	}
}
