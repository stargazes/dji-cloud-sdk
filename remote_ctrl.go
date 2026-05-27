package dji

import (
	"encoding/json"
	"fmt"
)

// RemoteCtrlService 远程控制服务
type RemoteCtrlService struct {
	client *Client
}

// NewRemoteCtrlService 创建远程控制服务
func NewRemoteCtrlService(client *Client) *RemoteCtrlService {
	return &RemoteCtrlService{client: client}
}

// RemoteDebugRequest 远程调试请求
type RemoteDebugRequest struct {
	Command string                 `json:"command"` // 调试命令
	Params  map[string]interface{} `json:"params"`  // 命令参数
}

// SendRemoteDebugCommand 发送远程调试命令
func (s *RemoteCtrlService) SendRemoteDebugCommand(gatewaySN string, req *RemoteDebugRequest) error {
	msg := NewBaseMessage("debug_mode_open")
	msg.Data = req

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化远程调试命令失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// OpenDebugMode 开启调试模式
func (s *RemoteCtrlService) OpenDebugMode(gatewaySN string) error {
	msg := NewBaseMessage("debug_mode_open")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化开启调试模式消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CloseDebugMode 关闭调试模式
func (s *RemoteCtrlService) CloseDebugMode(gatewaySN string) error {
	msg := NewBaseMessage("debug_mode_close")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化关闭调试模式消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// OpenCover 打开舱盖
func (s *RemoteCtrlService) OpenCover(gatewaySN string) error {
	msg := NewBaseMessage("cover_open")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化打开舱盖消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CloseCover 关闭舱盖
func (s *RemoteCtrlService) CloseCover(gatewaySN string) error {
	msg := NewBaseMessage("cover_close")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化关闭舱盖消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// PutterOpen 推杆打开
func (s *RemoteCtrlService) PutterOpen(gatewaySN string) error {
	msg := NewBaseMessage("putter_open")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化推杆打开消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// PutterClose 推杆关闭
func (s *RemoteCtrlService) PutterClose(gatewaySN string) error {
	msg := NewBaseMessage("putter_close")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化推杆关闭消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ChargeOpen 开始充电
func (s *RemoteCtrlService) ChargeOpen(gatewaySN string) error {
	msg := NewBaseMessage("charge_open")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化开始充电消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ChargeClose 停止充电
func (s *RemoteCtrlService) ChargeClose(gatewaySN string) error {
	msg := NewBaseMessage("charge_close")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化停止充电消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DroneOpen 飞行器开机
func (s *RemoteCtrlService) DroneOpen(gatewaySN string) error {
	msg := NewBaseMessage("drone_open")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化飞行器开机消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DroneClose 飞行器关机
func (s *RemoteCtrlService) DroneClose(gatewaySN string) error {
	msg := NewBaseMessage("drone_close")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化飞行器关机消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetSupplementLight 设置补光灯
func (s *RemoteCtrlService) SetSupplementLight(gatewaySN string, enable bool) error {
	state := 0
	if enable {
		state = 1
	}

	msg := NewBaseMessage("supplement_light_open")
	if !enable {
		msg.Method = "supplement_light_close"
	}
	msg.Data = map[string]interface{}{
		"state": state,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化补光灯控制消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetBatteryStoreMode 设置电池运行模式
// mode: 1=计划模式(电量保持55%-60%), 2=待命模式(电量保持90%-95%)
func (s *RemoteCtrlService) SetBatteryStoreMode(gatewaySN string, mode int) error {
	return s.client.Device.SetProperty(gatewaySN, PropertySetData{
		"battery_store_mode": mode,
	})
}

// SetAlarmState 设置机场声光报警状态
func (s *RemoteCtrlService) SetAlarmState(gatewaySN string, enable bool) error {
	state := 0
	if enable {
		state = 1
	}

	return s.client.Device.SetProperty(gatewaySN, PropertySetData{
		"alarm_state": state,
	})
}

// DeviceReboot 机场重启
func (s *RemoteCtrlService) DeviceReboot(gatewaySN string) error {
	msg := NewBaseMessage("device_reboot")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化机场重启消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DeviceFormat 机场数据格式化
func (s *RemoteCtrlService) DeviceFormat(gatewaySN string) error {
	msg := NewBaseMessage("device_format")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化机场数据格式化消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// DroneFormat 飞行器数据格式化
func (s *RemoteCtrlService) DroneFormat(gatewaySN string) error {
	msg := NewBaseMessage("drone_format")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化飞行器数据格式化消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ForceCloseCover 强制关舱盖
func (s *RemoteCtrlService) ForceCloseCover(gatewaySN string) error {
	msg := NewBaseMessage("cover_force_close")
	msg.Data = map[string]interface{}{}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化强制关舱盖消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SwitchBatteryStoreMode 电池运行模式切换
// action: 1=计划模式(电量保持55%-60%), 2=待命模式(电量保持90%-95%)
func (s *RemoteCtrlService) SwitchBatteryStoreMode(gatewaySN string, action int) error {
	msg := NewBaseMessage("battery_store_mode_switch")
	msg.Data = map[string]interface{}{
		"action": action,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化电池运行模式切换消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SwitchAlarmState 机场声光报警开关
// action: 0=关闭, 1=开启
func (s *RemoteCtrlService) SwitchAlarmState(gatewaySN string, action int) error {
	msg := NewBaseMessage("alarm_state_switch")
	msg.Data = map[string]interface{}{
		"action": action,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化声光报警开关消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SwitchAirConditionerMode 机场空调工作模式切换
// action: 0=空闲模式, 1=制冷模式, 2=制热模式, 3=除湿模式
func (s *RemoteCtrlService) SwitchAirConditionerMode(gatewaySN string, action int) error {
	msg := NewBaseMessage("air_conditioner_mode_switch")
	msg.Data = map[string]interface{}{
		"action": action,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化空调模式切换消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SwitchBatteryMaintenance 电池保养状态切换
// action: 0=关闭, 1=开启
func (s *RemoteCtrlService) SwitchBatteryMaintenance(gatewaySN string, action int) error {
	msg := NewBaseMessage("battery_maintenance_switch")
	msg.Data = map[string]interface{}{
		"action": action,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化电池保养状态切换消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// RTKCalibrationDevice RTK标定设备
type RTKCalibrationDevice struct {
	SN     string                  `json:"sn"`     // 设备序列号
	Type   int                     `json:"type"`   // 标定类型 1:手动标定
	Module string                  `json:"module"` // 模块枚举值 3:机场, 6:中继
	Data   RTKCalibrationData      `json:"data"`   // 标定数据
}

// RTKCalibrationData RTK标定数据
type RTKCalibrationData struct {
	Longitude float64 `json:"longitude"` // 经度
	Latitude  float64 `json:"latitude"`  // 纬度
	Height    float64 `json:"height"`    // 高度
}

// RTKCalibration 一键标定
func (s *RemoteCtrlService) RTKCalibration(gatewaySN string, devices []RTKCalibrationDevice) error {
	msg := NewBaseMessage("rtk_calibration")
	msg.Data = map[string]interface{}{
		"devices": devices,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化RTK标定消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SwitchESIMOperator eSIM运营商切换
// imei: dongle imei
// deviceType: dock=设置机场Dongle, drone=设置飞行器Dongle
// esimOperator: 1=移动, 2=联通, 3=电信
func (s *RemoteCtrlService) SwitchESIMOperator(gatewaySN string, imei string, deviceType string, esimOperator int) error {
	msg := NewBaseMessage("esim_operator_switch")
	msg.Data = map[string]interface{}{
		"imei":          imei,
		"device_type":   deviceType,
		"esim_operator": esimOperator,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化eSIM运营商切换消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SwitchSIMSlot eSIM和SIM切换
// imei: dongle imei
// deviceType: dock=设置机场Dongle, drone=设置飞行器Dongle
// simSlot: 1=实体SIM卡, 2=eSIM
func (s *RemoteCtrlService) SwitchSIMSlot(gatewaySN string, imei string, deviceType string, simSlot int) error {
	msg := NewBaseMessage("sim_slot_switch")
	msg.Data = map[string]interface{}{
		"imei":        imei,
		"device_type": deviceType,
		"sim_slot":    simSlot,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化SIM卡槽切换消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ActivateESIM eSIM激活
// imei: dongle imei
// deviceType: dock=设置机场Dongle, drone=设置飞行器Dongle
func (s *RemoteCtrlService) ActivateESIM(gatewaySN string, imei string, deviceType string) error {
	msg := NewBaseMessage("esim_activate")
	msg.Data = map[string]interface{}{
		"imei":        imei,
		"device_type": deviceType,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化eSIM激活消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SwitchSDRWorkmode 增强图传开关
// linkWorkmode: 0=仅使用SDR, 1=4G增强模式
func (s *RemoteCtrlService) SwitchSDRWorkmode(gatewaySN string, linkWorkmode int) error {
	msg := NewBaseMessage("sdr_workmode_switch")
	msg.Data = map[string]interface{}{
		"link_workmode": linkWorkmode,
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化增强图传开关消息失败: %w", err)
	}

	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}
