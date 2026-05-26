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
