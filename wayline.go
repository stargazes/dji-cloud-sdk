package dji

import (
	"encoding/json"
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// WaylineService 航线管理服务
type WaylineService struct {
	client *Client
}

// NewWaylineService 创建航线管理服务
func NewWaylineService(client *Client) *WaylineService {
	return &WaylineService{client: client}
}

// FlightTaskPrepareRequest 下发任务请求
type FlightTaskPrepareRequest struct {
	FlightID                  string                     `json:"flight_id"`                              // 计划ID
	ExecuteTime               int64                      `json:"execute_time,omitempty"`                 // 开始执行时间（毫秒时间戳）
	TaskType                  TaskType                   `json:"task_type"`                              // 任务类型
	File                      *WaylineFile               `json:"file"`                                   // 航线文件对象
	ReadyConditions           *ReadyConditions           `json:"ready_conditions,omitempty"`             // 任务就绪条件
	ExecutableConditions      *ExecutableConditions      `json:"executable_conditions,omitempty"`        // 任务执行条件
	BreakPoint                *BreakPoint                `json:"break_point,omitempty"`                  // 航线断点信息
	RTHAltitude               int                        `json:"rth_altitude"`                           // 返航高度(20-1500米)
	RTHMode                   RTHMode                    `json:"rth_mode"`                               // 返航高度模式
	OutOfControlAction        OutOfControlAction         `json:"out_of_control_action"`                  // 遥控器失控动作
	ExitWaylineWhenRCLost     int                        `json:"exit_wayline_when_rc_lost"`              // 航线失控动作
	WaylinePrecisionType      WaylinePrecisionType       `json:"wayline_precision_type"`                 // 航线精度类型
	SimulateMission           *SimulateMission           `json:"simulate_mission,omitempty"`             // 是否在模拟器中执行任务
	FlightSafetyAdvanceCheck  int                        `json:"flight_safety_advance_check,omitempty"`  // 飞行安全预检查
}

// WaylineFile 航线文件
type WaylineFile struct {
	URL         string `json:"url"`         // 文件URL
	Fingerprint string `json:"fingerprint"` // 文件MD5签名
}

// ReadyConditions 任务就绪条件
type ReadyConditions struct {
	BatteryCapacity int   `json:"battery_capacity"` // 电池容量百分比阈值
	BeginTime       int64 `json:"begin_time"`       // 任务可执行时段开始时间（毫秒时间戳）
	EndTime         int64 `json:"end_time"`         // 任务可执行时段结束时间（毫秒时间戳）
}

// ExecutableConditions 任务执行条件
type ExecutableConditions struct {
	StorageCapacity int `json:"storage_capacity"` // 最低存储容量
}

// BreakPoint 航线断点信息
type BreakPoint struct {
	Index      int     `json:"index"`       // 断点序号
	State      int     `json:"state"`       // 断点状态(0:在航段上, 1:在航点上)
	Progress   float64 `json:"progress"`    // 当前航段进度(0-1.0)
	WaylineID  int     `json:"wayline_id"`  // 航线ID
	BreakReason int    `json:"break_reason,omitempty"` // 中断原因
	Latitude   float64 `json:"latitude,omitempty"`     // 断点纬度
	Longitude  float64 `json:"longitude,omitempty"`    // 断点经度
	Height     float64 `json:"height,omitempty"`       // 断点高度
	AttitudeHead float64 `json:"attitude_head,omitempty"` // 断点偏航轴角度
}

// SimulateMission 模拟任务参数
type SimulateMission struct {
	IsEnable  int     `json:"is_enable"` // 是否开启模拟器(0:不开启, 1:开启)
	Latitude  float64 `json:"latitude"`  // 纬度
	Longitude float64 `json:"longitude"` // 经度
	Altitude  float64 `json:"altitude"`  // 高度
}

// FlightTaskExecuteRequest 执行任务请求
type FlightTaskExecuteRequest struct {
	FlightID      string             `json:"flight_id"`                // 计划ID
	MultiDockTask *MultiDockTask     `json:"multi_dock_task,omitempty"` // 蛙跳任务参数
}

// MultiDockTask 蛙跳任务参数
type MultiDockTask struct {
	WirelessLinkTopo *WirelessLinkTopo `json:"wireless_link_topo"` // 图传连接拓扑
	DockInfos        []DockInfo        `json:"dock_infos"`         // 机场信息
}

// WirelessLinkTopo 图传连接拓扑
type WirelessLinkTopo struct {
	SecretCode []int       `json:"secret_code"` // 加密编码(28个int)
	CenterNode *TopoNode   `json:"center_node"` // 飞行器对频信息
	LeafNodes  []LeafNode  `json:"leaf_nodes"`  // 机场或遥控器对频信息
}

// TopoNode 拓扑节点
type TopoNode struct {
	SDRID int    `json:"sdr_id"` // 扰码信息
	SN    string `json:"sn"`     // 设备SN
}

// LeafNode 叶子节点
type LeafNode struct {
	SDRID              int    `json:"sdr_id"`               // 扰码信息
	SN                 string `json:"sn"`                   // 设备SN
	ControlSourceIndex int    `json:"control_source_index"` // 控制源序号(1-2)
}

// DockInfo 机场信息
type DockInfo struct {
	DockType            string              `json:"dock_type"`             // 机场角色(takeoff:起飞, landing:降落)
	Latitude            float64             `json:"latitude"`              // 纬度
	Longitude           float64             `json:"longitude"`             // 经度
	Height              float64             `json:"height"`                // 椭球高度
	Heading             float64             `json:"heading"`               // 机场朝向角
	HomePositionIsValid int                 `json:"home_position_is_valid"` // home点有效性(0:无效, 1:有效)
	Index               int                 `json:"index"`                 // 机场任务唯一性标识(1-31)
	SN                  string              `json:"sn"`                    // 机场SN
	RTCMInfo            *RTCMInfo           `json:"rtcm_info"`             // RTK标定源
	AlternateLandPoint  *AlternateLandPoint `json:"alternate_land_point"`  // 备降点
}

// RTCMInfo RTK标定源信息
type RTCMInfo struct {
	MountPoint     string `json:"mount_point"`      // 网络RTK挂载点信息
	Port           string `json:"port"`             // 网络端口信息
	Host           string `json:"host"`             // 网络host信息
	RTCMDeviceType int    `json:"rtcm_device_type"` // 设备类型(1:机场)
	SourceType     int    `json:"source_type"`      // 标定类型(0:未标定, 1:自收敛, 2:手动, 3:网络RTK)
}

// AlternateLandPoint 备降点
type AlternateLandPoint struct {
	Longitude       float64 `json:"longitude"`        // 经度
	Latitude        float64 `json:"latitude"`         // 纬度
	SafeLandHeight  float64 `json:"safe_land_height"` // 安全高度
	IsConfigured    int     `json:"is_configured"`    // 是否设置备降点(0:未设置, 1:已设置)
	Height          float64 `json:"height,omitempty"` // 椭球高度
}

// PrepareTask 下发航线任务
func (s *WaylineService) PrepareTask(gatewaySN string, req *FlightTaskPrepareRequest) error {
	msg := NewBaseMessage("flighttask_prepare")
	msg.Data = req
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化任务准备消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ExecuteTask 执行任务
func (s *WaylineService) ExecuteTask(gatewaySN string, flightID string, multiDockTask *MultiDockTask) error {
	req := &FlightTaskExecuteRequest{
		FlightID:      flightID,
		MultiDockTask: multiDockTask,
	}
	
	msg := NewBaseMessage("flighttask_execute")
	msg.Data = req
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化任务执行消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// PauseTask 暂停任务
func (s *WaylineService) PauseTask(gatewaySN string) error {
	msg := NewBaseMessage("flighttask_pause")
	msg.Data = map[string]interface{}{}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化任务暂停消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// RecoveryTask 恢复任务
func (s *WaylineService) RecoveryTask(gatewaySN string) error {
	msg := NewBaseMessage("flighttask_recovery")
	msg.Data = map[string]interface{}{}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化任务恢复消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// UndoTask 取消任务
func (s *WaylineService) UndoTask(gatewaySN string, flightIDs []string) error {
	msg := NewBaseMessage("flighttask_undo")
	msg.Data = map[string]interface{}{
		"flight_ids": flightIDs,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化任务取消消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// StopTask 终止任务（蛙跳任务使用）
func (s *WaylineService) StopTask(gatewaySN string, flightID string, reason int) error {
	msg := NewBaseMessage("flighttask_stop")
	msg.Data = map[string]interface{}{
		"flight_id": flightID,
		"reason":    reason,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化任务终止消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ReturnHome 一键返航
func (s *WaylineService) ReturnHome(gatewaySN string) error {
	msg := NewBaseMessage("return_home")
	msg.Data = map[string]interface{}{}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化返航消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// CancelReturnHome 取消返航
func (s *WaylineService) CancelReturnHome(gatewaySN string) error {
	msg := NewBaseMessage("return_home_cancel")
	msg.Data = map[string]interface{}{}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化取消返航消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ReturnSpecificHome 指定home点返航（蛙跳任务使用）
func (s *WaylineService) ReturnSpecificHome(gatewaySN string, homeDockSN string) error {
	msg := NewBaseMessage("return_specific_home")
	msg.Data = map[string]interface{}{
		"home_dock_sn": homeDockSN,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化指定返航消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// InFlightWaylineDeliver 空中下发航线
func (s *WaylineService) InFlightWaylineDeliver(gatewaySN string, req *InFlightWaylineRequest) error {
	msg := NewBaseMessage("in_flight_wayline_deliver")
	msg.Data = req
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化空中航线下发消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// InFlightWaylineRequest 空中航线请求
type InFlightWaylineRequest struct {
	File                    *WaylineFile       `json:"file"`                       // 航线文件
	InFlightWaylineID       string             `json:"in_flight_wayline_id"`       // 航线任务ID
	OutOfControlAction      OutOfControlAction `json:"out_of_control_action"`      // 失控动作
	ExitWaylineWhenRCLost   int                `json:"exit_wayline_when_rc_lost"`  // 失联动作
	RTHAltitude             int                `json:"rth_altitude"`               // 返航高度
	RTHMode                 RTHMode            `json:"rth_mode"`                   // 返航模式
	WaylinePrecisionType    WaylinePrecisionType `json:"wayline_precision_type"`   // 航线精度类型
}

// InFlightWaylineStop 暂停空中航线
func (s *WaylineService) InFlightWaylineStop(gatewaySN string, inFlightWaylineID string) error {
	msg := NewBaseMessage("in_flight_wayline_stop")
	msg.Data = map[string]interface{}{
		"in_flight_wayline_id": inFlightWaylineID,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化空中航线暂停消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// InFlightWaylineRecover 恢复空中航线
func (s *WaylineService) InFlightWaylineRecover(gatewaySN string, inFlightWaylineID string) error {
	msg := NewBaseMessage("in_flight_wayline_recover")
	msg.Data = map[string]interface{}{
		"in_flight_wayline_id": inFlightWaylineID,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化空中航线恢复消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// InFlightWaylineCancel 取消空中航线
func (s *WaylineService) InFlightWaylineCancel(gatewaySN string) error {
	msg := NewBaseMessage("in_flight_wayline_cancel")
	msg.Data = map[string]interface{}{}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化空中航线取消消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SubscribeTaskProgress 订阅任务进度
func (s *WaylineService) SubscribeTaskProgress(gatewaySN string, handler func(*TaskProgressEvent)) error {
	topic := TopicEvents(gatewaySN)
	
	callback := func(client mqtt.Client, msg mqtt.Message) {
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
			fmt.Printf("解析任务进度事件失败: %v\n", err)
			return
		}
		
		if event.Method == "flighttask_progress" {
			var progress TaskProgressEvent
			dataBytes, _ := json.Marshal(event.Data)
			if err := json.Unmarshal(dataBytes, &progress); err != nil {
				fmt.Printf("解析任务进度数据失败: %v\n", err)
				return
			}
			handler(&progress)
		}
	}
	
	return s.client.Subscribe(topic, callback)
}

// TaskProgressEvent 任务进度事件
type TaskProgressEvent struct {
	Output struct {
		Status   TaskStatus `json:"status"`
		Progress struct {
			CurrentStep int `json:"current_step"` // 执行步骤
			Percent     int `json:"percent"`      // 进度百分比
		} `json:"progress"`
		Ext struct {
			CurrentWaypointIndex int        `json:"current_waypoint_index"` // 当前航点数
			WaylineMissionState  int        `json:"wayline_mission_state"`  // 航线任务状态
			MediaCount           int        `json:"media_count"`            // 媒体文件数量
			TrackID              string     `json:"track_id"`               // 航迹ID
			FlightID             string     `json:"flight_id"`              // 任务ID
			WaylineID            int        `json:"wayline_id"`             // 当前航线ID
			BreakPoint           *BreakPoint `json:"break_point,omitempty"` // 断点信息
		} `json:"ext"`
	} `json:"output"`
	Result int `json:"result"`
}

// RequestTaskResource 请求任务资源
func (s *WaylineService) RequestTaskResource(gatewaySN string, flightID string) error {
	msg := NewBaseMessage("flighttask_resource_get")
	msg.Data = map[string]interface{}{
		"flight_id": flightID,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化任务资源请求失败: %w", err)
	}
	
	topic := TopicRequests(gatewaySN)
	return s.client.Publish(topic, payload)
}
