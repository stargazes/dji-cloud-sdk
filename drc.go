package dji

import (
	"encoding/json"
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// DRCService 指令飞行服务（Drone Remote Control）
type DRCService struct {
	client *Client
}

// NewDRCService 创建指令飞行服务
func NewDRCService(client *Client) *DRCService {
	return &DRCService{client: client}
}

// ==================== 常量定义 ====================

// DRC连接状态
const (
	DRCStateDisconnected = 0 // 未连接
	DRCStateConnecting   = 1 // 连接中
	DRCStateConnected    = 2 // 已连接
)

// DRC模式
const (
	DRCModeA = 0 // A模式
	DRCModeB = 1 // B模式
	DRCModeC = 2 // C模式
)

// 相机模式
const (
	CameraModePhoto = 0 // 拍照模式
	CameraModeVideo = 1 // 录像模式
)

// 相机类型
const (
	CameraTypeWide   = "wide"   // 广角
	CameraTypeZoom   = "zoom"   // 变焦
	CameraTypeIR     = "ir"     // 红外
	CameraTypeNormal = "normal" // 普通
)

// 云台模式
const (
	GimbalModeFree = 0 // 自由模式
	GimbalModeFPV  = 1 // FPV模式
	GimbalModeYaw  = 2 // YAW跟随模式
)

// ==================== 数据结构定义 ====================

// FlightAuthorityGrabRequest 飞行控制权抢夺请求
type FlightAuthorityGrabRequest struct{}

// PayloadAuthorityGrabRequest 负载控制权抢夺请求
type PayloadAuthorityGrabRequest struct{}

// DRCModeEnterRequest 进入DRC模式请求
type DRCModeEnterRequest struct {
	Mode int `json:"mode"` // DRC模式(0:A模式, 1:B模式, 2:C模式)
}

// DRCModeExitRequest 退出DRC模式请求
type DRCModeExitRequest struct{}

// TakeoffToPointRequest 一键起飞请求
type TakeoffToPointRequest struct {
	TargetLatitude  float64 `json:"target_latitude"`  // 目标纬度
	TargetLongitude float64 `json:"target_longitude"` // 目标经度
	TargetHeight    float64 `json:"target_height"`    // 目标高度(米)
	SecurityHeight  float64 `json:"security_height"`  // 安全起飞高度(米)
	MaxSpeed        float64 `json:"max_speed"`        // 最大速度(m/s)
	RthAltitude     float64 `json:"rth_altitude"`     // 返航高度(米)
}

// FlyToPointRequest 飞向目标点请求
type FlyToPointRequest struct {
	TargetLatitude  float64 `json:"target_latitude"`  // 目标纬度
	TargetLongitude float64 `json:"target_longitude"` // 目标经度
	TargetHeight    float64 `json:"target_height"`    // 目标高度(米)
	MaxSpeed        float64 `json:"max_speed"`        // 最大速度(m/s)
}

// StickControlRequest 虚拟摇杆控制请求
type StickControlRequest struct {
	X float64 `json:"x"` // 左右控制量(-1~1)
	Y float64 `json:"y"` // 前后控制量(-1~1)
	H float64 `json:"h"` // 高度控制量(-1~1)
	W float64 `json:"w"` // 偏航控制量(-1~1)
}

// DroneControlRequest 飞行器控制请求
type DroneControlRequest struct {
	Seq int     `json:"seq"` // 序列号
	X   float64 `json:"x"`   // X轴控制量
	Y   float64 `json:"y"`   // Y轴控制量
	H   float64 `json:"h"`   // 高度控制量
	W   float64 `json:"w"`   // 偏航控制量
}

// DroneEmergencyStopRequest 飞行器紧急停止请求
type DroneEmergencyStopRequest struct{}

// HeartBeatRequest 心跳请求
type HeartBeatRequest struct{}

// CameraModeSetRequest 设置相机模式请求
type CameraModeSetRequest struct {
	CameraType string `json:"camera_type"` // 相机类型
	CameraMode int    `json:"camera_mode"` // 相机模式(0:拍照, 1:录像)
}

// CameraPhotoTakeRequest 拍照请求
type CameraPhotoTakeRequest struct {
	CameraType string `json:"camera_type"` // 相机类型
}

// CameraRecordingStartRequest 开始录像请求
type CameraRecordingStartRequest struct {
	CameraType string `json:"camera_type"` // 相机类型
}

// CameraRecordingStopRequest 停止录像请求
type CameraRecordingStopRequest struct {
	CameraType string `json:"camera_type"` // 相机类型
}

// CameraAimRequest 相机瞄准请求
type CameraAimRequest struct {
	CameraType      string  `json:"camera_type"`      // 相机类型
	Locked          int     `json:"locked"`           // 是否锁定(0:否, 1:是)
	X               float64 `json:"x"`                // 屏幕X坐标(0~1)
	Y               float64 `json:"y"`                // 屏幕Y坐标(0~1)
	TargetLatitude  float64 `json:"target_latitude"`  // 目标纬度
	TargetLongitude float64 `json:"target_longitude"` // 目标经度
	TargetHeight    float64 `json:"target_height"`    // 目标高度(米)
}

// CameraFocalLengthSetRequest 设置相机焦距请求
type CameraFocalLengthSetRequest struct {
	CameraType  string  `json:"camera_type"`  // 相机类型
	FocalLength float64 `json:"focal_length"` // 焦距值
}

// GimbalResetRequest 云台复位请求
type GimbalResetRequest struct {
	PayloadIndex string `json:"payload_index"` // 负载索引
	ResetMode    int    `json:"reset_mode"`    // 复位模式
}

// GimbalRotateRequest 云台旋转请求
type GimbalRotateRequest struct {
	PayloadIndex string  `json:"payload_index"` // 负载索引
	Pitch        float64 `json:"pitch"`         // 俯仰角度
	Roll         float64 `json:"roll"`          // 横滚角度
	Yaw          float64 `json:"yaw"`           // 偏航角度
	PitchSpeed   float64 `json:"pitch_speed"`   // 俯仰速度
	RollSpeed    float64 `json:"roll_speed"`    // 横滚速度
	YawSpeed     float64 `json:"yaw_speed"`     // 偏航速度
	Duration     float64 `json:"duration"`      // 持续时间(秒)
}

// GimbalModeSetRequest 设置云台模式请求
type GimbalModeSetRequest struct {
	PayloadIndex string `json:"payload_index"` // 负载索引
	GimbalMode   int    `json:"gimbal_mode"`   // 云台模式(0:自由, 1:FPV, 2:YAW跟随)
}

// PayloadCommandSendRequest 发送负载指令请求
type PayloadCommandSendRequest struct {
	PayloadIndex string `json:"payload_index"` // 负载索引
	Command      string `json:"command"`       // 指令内容
}

// HSIInfoPushRequest HSI信息推送请求
type HSIInfoPushRequest struct {
	Enable int `json:"enable"` // 是否启用(0:禁用, 1:启用)
}

// DelayInfoPushRequest 延迟信息推送请求
type DelayInfoPushRequest struct {
	Enable int `json:"enable"` // 是否启用(0:禁用, 1:启用)
}

// OSDInfoPushRequest OSD信息推送请求
type OSDInfoPushRequest struct {
	Enable int `json:"enable"` // 是否启用(0:禁用, 1:启用)
}

// ==================== 事件数据结构 ====================

// ObstacleAvoidanceNotify 避障通知事件
type ObstacleAvoidanceNotify struct {
	Direction string  `json:"direction"` // 避障方向
	Distance  float64 `json:"distance"`  // 距离(米)
}

// FlyToPointProgress 飞向目标点进度事件
type FlyToPointProgress struct {
	Status           int     `json:"status"`            // 状态(0:进行中, 1:成功, 2:失败)
	Progress         int     `json:"progress"`          // 进度(0~100)
	CurrentLatitude  float64 `json:"current_latitude"`  // 当前纬度
	CurrentLongitude float64 `json:"current_longitude"` // 当前经度
	CurrentHeight    float64 `json:"current_height"`    // 当前高度(米)
}

// TakeoffToPointProgress 一键起飞进度事件
type TakeoffToPointProgress struct {
	Status           int     `json:"status"`            // 状态(0:进行中, 1:成功, 2:失败)
	Progress         int     `json:"progress"`          // 进度(0~100)
	CurrentLatitude  float64 `json:"current_latitude"`  // 当前纬度
	CurrentLongitude float64 `json:"current_longitude"` // 当前经度
	CurrentHeight    float64 `json:"current_height"`    // 当前高度(米)
}

// DRCStatusNotify DRC状态通知事件
type DRCStatusNotify struct {
	Status int `json:"status"` // DRC状态(0:未连接, 1:连接中, 2:已连接)
}

// JoystickInvalidNotify 摇杆失效通知事件
type JoystickInvalidNotify struct {
	Reason string `json:"reason"` // 失效原因
}

// CameraPhotoTakeProgress 拍照进度事件
type CameraPhotoTakeProgress struct {
	CameraType string `json:"camera_type"` // 相机类型
	Status     int    `json:"status"`      // 状态(0:进行中, 1:成功, 2:失败)
	Progress   int    `json:"progress"`    // 进度(0~100)
}

// ==================== Service API方法 ====================

// FlightAuthorityGrab 抢夺飞行控制权
func (s *DRCService) FlightAuthorityGrab(gatewaySN string) error {
	msg := NewBaseMessage("flight_authority_grab")
	msg.Data = FlightAuthorityGrabRequest{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化飞行控制权抢夺消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// PayloadAuthorityGrab 抢夺负载控制权
func (s *DRCService) PayloadAuthorityGrab(gatewaySN string) error {
	msg := NewBaseMessage("payload_authority_grab")
	msg.Data = PayloadAuthorityGrabRequest{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化负载控制权抢夺消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DRCModeEnter 进入DRC模式
func (s *DRCService) DRCModeEnter(gatewaySN string, mode int) error {
	msg := NewBaseMessage("drc_mode_enter")
	msg.Data = DRCModeEnterRequest{
		Mode: mode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化进入DRC模式消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DRCModeExit 退出DRC模式
func (s *DRCService) DRCModeExit(gatewaySN string) error {
	msg := NewBaseMessage("drc_mode_exit")
	msg.Data = DRCModeExitRequest{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化退出DRC模式消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// TakeoffToPoint 一键起飞到目标点
func (s *DRCService) TakeoffToPoint(gatewaySN string, req *TakeoffToPointRequest) error {
	msg := NewBaseMessage("takeoff_to_point")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化一键起飞消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// FlyToPoint 飞向目标点
func (s *DRCService) FlyToPoint(gatewaySN string, req *FlyToPointRequest) error {
	msg := NewBaseMessage("fly_to_point")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化飞向目标点消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// StickControl 虚拟摇杆控制
func (s *DRCService) StickControl(gatewaySN string, req *StickControlRequest) error {
	msg := NewBaseMessage("stick_control")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化虚拟摇杆控制消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DroneControl 飞行器控制
func (s *DRCService) DroneControl(gatewaySN string, req *DroneControlRequest) error {
	msg := NewBaseMessage("drone_control")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化飞行器控制消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DroneEmergencyStop 飞行器紧急停止
func (s *DRCService) DroneEmergencyStop(gatewaySN string) error {
	msg := NewBaseMessage("drone_emergency_stop")
	msg.Data = DroneEmergencyStopRequest{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化飞行器紧急停止消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// HeartBeat 心跳
func (s *DRCService) HeartBeat(gatewaySN string) error {
	msg := NewBaseMessage("heart_beat")
	msg.Data = HeartBeatRequest{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化心跳消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CameraModeSet 设置相机模式
func (s *DRCService) CameraModeSet(gatewaySN string, cameraType string, cameraMode int) error {
	msg := NewBaseMessage("camera_mode_set")
	msg.Data = CameraModeSetRequest{
		CameraType: cameraType,
		CameraMode: cameraMode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化设置相机模式消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CameraPhotoTake 拍照
func (s *DRCService) CameraPhotoTake(gatewaySN string, cameraType string) error {
	msg := NewBaseMessage("camera_photo_take")
	msg.Data = CameraPhotoTakeRequest{
		CameraType: cameraType,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化拍照消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CameraRecordingStart 开始录像
func (s *DRCService) CameraRecordingStart(gatewaySN string, cameraType string) error {
	msg := NewBaseMessage("camera_recording_start")
	msg.Data = CameraRecordingStartRequest{
		CameraType: cameraType,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化开始录像消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CameraRecordingStop 停止录像
func (s *DRCService) CameraRecordingStop(gatewaySN string, cameraType string) error {
	msg := NewBaseMessage("camera_recording_stop")
	msg.Data = CameraRecordingStopRequest{
		CameraType: cameraType,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化停止录像消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CameraAim 相机瞄准
func (s *DRCService) CameraAim(gatewaySN string, req *CameraAimRequest) error {
	msg := NewBaseMessage("camera_aim")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化相机瞄准消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CameraFocalLengthSet 设置相机焦距
func (s *DRCService) CameraFocalLengthSet(gatewaySN string, cameraType string, focalLength float64) error {
	msg := NewBaseMessage("camera_focal_length_set")
	msg.Data = CameraFocalLengthSetRequest{
		CameraType:  cameraType,
		FocalLength: focalLength,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化设置相机焦距消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GimbalReset 云台复位
func (s *DRCService) GimbalReset(gatewaySN string, payloadIndex string, resetMode int) error {
	msg := NewBaseMessage("gimbal_reset")
	msg.Data = GimbalResetRequest{
		PayloadIndex: payloadIndex,
		ResetMode:    resetMode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化云台复位消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GimbalRotate 云台旋转
func (s *DRCService) GimbalRotate(gatewaySN string, req *GimbalRotateRequest) error {
	msg := NewBaseMessage("gimbal_rotate")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化云台旋转消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// GimbalModeSet 设置云台模式
func (s *DRCService) GimbalModeSet(gatewaySN string, payloadIndex string, gimbalMode int) error {
	msg := NewBaseMessage("gimbal_mode_set")
	msg.Data = GimbalModeSetRequest{
		PayloadIndex: payloadIndex,
		GimbalMode:   gimbalMode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化设置云台模式消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// PayloadCommandSend 发送负载指令
func (s *DRCService) PayloadCommandSend(gatewaySN string, payloadIndex string, command string) error {
	msg := NewBaseMessage("payload_command_send")
	msg.Data = PayloadCommandSendRequest{
		PayloadIndex: payloadIndex,
		Command:      command,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化发送负载指令消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// HSIInfoPush HSI信息推送控制
func (s *DRCService) HSIInfoPush(gatewaySN string, enable bool) error {
	enableValue := 0
	if enable {
		enableValue = 1
	}

	msg := NewBaseMessage("hsi_info_push")
	msg.Data = HSIInfoPushRequest{
		Enable: enableValue,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化HSI信息推送消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DelayInfoPush 延迟信息推送控制
func (s *DRCService) DelayInfoPush(gatewaySN string, enable bool) error {
	enableValue := 0
	if enable {
		enableValue = 1
	}

	msg := NewBaseMessage("delay_info_push")
	msg.Data = DelayInfoPushRequest{
		Enable: enableValue,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化延迟信息推送消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// OSDInfoPush OSD信息推送控制
func (s *DRCService) OSDInfoPush(gatewaySN string, enable bool) error {
	enableValue := 0
	if enable {
		enableValue = 1
	}

	msg := NewBaseMessage("osd_info_push")
	msg.Data = OSDInfoPushRequest{
		Enable: enableValue,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化OSD信息推送消息失败: %w", err)
	}

	topic := TopicDRCDown(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ==================== 事件订阅方法 ====================

// SubscribeObstacleAvoidanceNotify 订阅避障通知事件
func (s *DRCService) SubscribeObstacleAvoidanceNotify(gatewaySN string, handler func(*ObstacleAvoidanceNotify)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "obstacle_avoidance_notify" {
			dataBytes, _ := json.Marshal(event.Data)
			var notify ObstacleAvoidanceNotify
			if err := json.Unmarshal(dataBytes, &notify); err != nil {
				fmt.Printf("解析避障通知失败: %v\n", err)
				return
			}
			handler(&notify)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribeFlyToPointProgress 订阅飞向目标点进度事件
func (s *DRCService) SubscribeFlyToPointProgress(gatewaySN string, handler func(*FlyToPointProgress)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "fly_to_point_progress" {
			dataBytes, _ := json.Marshal(event.Data)
			var progress FlyToPointProgress
			if err := json.Unmarshal(dataBytes, &progress); err != nil {
				fmt.Printf("解析飞向目标点进度失败: %v\n", err)
				return
			}
			handler(&progress)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribeTakeoffToPointProgress 订阅一键起飞进度事件
func (s *DRCService) SubscribeTakeoffToPointProgress(gatewaySN string, handler func(*TakeoffToPointProgress)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "takeoff_to_point_progress" {
			dataBytes, _ := json.Marshal(event.Data)
			var progress TakeoffToPointProgress
			if err := json.Unmarshal(dataBytes, &progress); err != nil {
				fmt.Printf("解析一键起飞进度失败: %v\n", err)
				return
			}
			handler(&progress)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribeDRCStatusNotify 订阅DRC状态通知事件
func (s *DRCService) SubscribeDRCStatusNotify(gatewaySN string, handler func(*DRCStatusNotify)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "drc_status_notify" {
			dataBytes, _ := json.Marshal(event.Data)
			var notify DRCStatusNotify
			if err := json.Unmarshal(dataBytes, &notify); err != nil {
				fmt.Printf("解析DRC状态通知失败: %v\n", err)
				return
			}
			handler(&notify)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribeJoystickInvalidNotify 订阅摇杆失效通知事件
func (s *DRCService) SubscribeJoystickInvalidNotify(gatewaySN string, handler func(*JoystickInvalidNotify)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "joystick_invalid_notify" {
			dataBytes, _ := json.Marshal(event.Data)
			var notify JoystickInvalidNotify
			if err := json.Unmarshal(dataBytes, &notify); err != nil {
				fmt.Printf("解析摇杆失效通知失败: %v\n", err)
				return
			}
			handler(&notify)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribeCameraPhotoTakeProgress 订阅拍照进度事件
func (s *DRCService) SubscribeCameraPhotoTakeProgress(gatewaySN string, handler func(*CameraPhotoTakeProgress)) error {
	topic := TopicEvents(gatewaySN)

	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析事件消息失败: %v\n", err)
			return
		}

		if event.Method == "camera_photo_take_progress" {
			dataBytes, _ := json.Marshal(event.Data)
			var progress CameraPhotoTakeProgress
			if err := json.Unmarshal(dataBytes, &progress); err != nil {
				fmt.Printf("解析拍照进度失败: %v\n", err)
				return
			}
			handler(&progress)
		}
	}

	return s.client.Subscribe(topic, callback)
}

// SubscribeDRCUp 订阅DRC上行消息（设备响应）
func (s *DRCService) SubscribeDRCUp(gatewaySN string, handler mqtt.MessageHandler) error {
	topic := TopicDRCUp(gatewaySN)
	return s.client.Subscribe(topic, handler)
}
