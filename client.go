package dji

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

// Logger SDK 日志，直接传函数即可，无需实现接口
// 例如: &dji.Logger{Infof: logx.Infof, Errorf: logx.Errorf}
type Logger struct {
	Infof  func(format string, args ...interface{})
	Errorf func(format string, args ...interface{})
}

// defaultLogger 默认日志（输出到 os.Stderr）
func defaultLogger() *Logger {
	l := log.New(os.Stderr, "[dji-sdk] ", log.LstdFlags)
	return &Logger{
		Infof:  func(format string, args ...interface{}) { l.Printf("[INFO] "+format, args...) },
		Errorf: func(format string, args ...interface{}) { l.Printf("[ERROR] "+format, args...) },
	}
}

// ClientConfig SDK 客户端配置
type ClientConfig struct {
	Logger *Logger // 日志（可选，不设置则输出到 os.Stderr）
}

// Client DJI Dock 3 SDK客户端
type Client struct {
	mqtt MQTTClient
	log  *Logger

	// 超时时间
	timeout time.Duration

	// 功能模块
	Device       *DeviceService
	Organization *OrganizationService
	Wayline      *WaylineService
	Live         *LiveService
	Media        *MediaService
	HMS          *HMSService
	Firmware     *FirmwareService
	RemoteLog    *RemoteLogService
	Config       *ConfigService
	DRC          *DRCService
	FlyRegion    *FlyRegionService
	FlySafe       *FlySafeService
	AirSense      *AirSenseService
	PSDK          *PSDKService
	RemoteCtrl    *RemoteCtrlService
	RemoteControl *RemoteControlService

	// 全局回调
	globalMu        sync.RWMutex
	onOSD           func(gatewaySN string, msg *OSDMessage)
	onState         func(gatewaySN string, msg *StateMessage)
	onDeviceTopo    func(gatewaySN string, msg *StatusMessage)
	onServicesReply func(gatewaySN string, msg *ServiceReply)
	onPropertySet   func(gatewaySN string, msg *PropertySetReply)
	onRequestsReply func(gatewaySN string, msg *RequestReply)
	onEvent         map[string]func(gatewaySN string, data []byte)
}

// NewClient 创建 DJI SDK 客户端，需传入已创建好的 MQTTClient
//
// 使用方式:
//
//	mqtt, _ := dji.NewPahoMQTTClient(&dji.MQTTConfig{
//	    Broker: "tcp://...", ClientID: "xxx",
//	})
//	client, _ := dji.NewClient(mqtt, &dji.ClientConfig{})
func NewClient(mqttClient MQTTClient, cfg *ClientConfig) (*Client, error) {
	if cfg == nil {
		cfg = &ClientConfig{}
	}
	if cfg.Logger == nil {
		cfg.Logger = defaultLogger()
	}

	client := &Client{
		mqtt:    mqttClient,
		log:     cfg.Logger,
		onEvent: make(map[string]func(gatewaySN string, data []byte)),
	}

	client.Device = NewDeviceService(client)
	client.Organization = NewOrganizationService(client)
	client.Wayline = NewWaylineService(client)
	client.Live = NewLiveService(client)
	client.Media = NewMediaService(client)
	client.HMS = NewHMSService(client)
	client.Firmware = NewFirmwareService(client)
	client.RemoteLog = NewRemoteLogService(client)
	client.Config = NewConfigService(client)
	client.DRC = NewDRCService(client)
	client.FlyRegion = NewFlyRegionService(client)
	client.FlySafe = NewFlySafeService(client)
	client.AirSense = NewAirSenseService(client)
	client.PSDK = NewPSDKService(client)
	client.RemoteCtrl = NewRemoteCtrlService(client)
	client.RemoteControl = NewRemoteControlService(client)

	// 注册重连回调，断线重连后自动重新订阅通配 Topic
	mqttClient.OnConnect(func() {
		client.log.Infof("MQTT重连，重新订阅通配Topic")
		client.subscribeWildcardTopics()
	})

	return client, nil
}

// Connect 连接到MQTT服务器
func (c *Client) Connect() error {
	if err := c.mqtt.Connect(); err != nil {
		return err
	}
	// 首次连接后订阅通配 Topic
	c.subscribeWildcardTopics()
	return nil
}

// Disconnect 断开MQTT连接
func (c *Client) Disconnect() {
	c.mqtt.Disconnect()
}

// IsConnected 检查是否已连接
func (c *Client) IsConnected() bool {
	return c.mqtt.IsConnected()
}

// Publish 发布消息到指定主题（自动序列化为 JSON）
func (c *Client) Publish(topic string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("序列化发布数据失败: %w", err)
	}
	return c.mqtt.Publish(topic, data)
}

// Subscribe 订阅主题
func (c *Client) Subscribe(topic string, handler MessageHandler) error {
	return c.mqtt.Subscribe(topic, 1, handler)
}

// Unsubscribe 取消订阅
func (c *Client) Unsubscribe(topics ...string) error {
	return c.mqtt.Unsubscribe(topics...)
}

// mustSubscribeWildcard 内部通配订阅，失败时记录日志
func (c *Client) mustSubscribeWildcard(topic string, handler MessageHandler) {
	// 用 paho 的 subscribeWithoutCheck（不检查连接状态，重连场景）
	if pc, ok := c.mqtt.(*PahoMQTTClient); ok {
		if err := pc.subscribeWithoutCheck(topic, 1, handler); err != nil {
			c.log.Errorf("通配订阅失败: %s, err=%v", topic, err)
		}
	} else {
		if err := c.mqtt.Subscribe(topic, 1, handler); err != nil {
			c.log.Errorf("通配订阅失败: %s, err=%v", topic, err)
		}
	}
}

// safeCall 安全调用用户回调，捕获 panic
func (c *Client) safeCall(name string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			c.log.Errorf("回调panic(%s): %v\n%s", name, r, string(debug.Stack()))
		}
	}()
	fn()
}

// subscribeWildcardTopics 订阅所有通配Topic
func (c *Client) subscribeWildcardTopics() {
	// 1. OSD — 设备定频上报
	c.mustSubscribeWildcard("thing/product/+/osd", func(msg *Message) {
		gatewaySN := extractSNFromTopic(msg.Topic)
		var osdMsg OSDMessage
		if err := json.Unmarshal(msg.Payload, &osdMsg); err != nil {
			c.log.Errorf("解析OSD消息失败: %v", err)
			return
		}
		c.globalMu.RLock()
		handler := c.onOSD
		c.globalMu.RUnlock()
		if handler != nil {
			c.safeCall("OSD", func() { handler(gatewaySN, &osdMsg) })
		}
	})

	// 2. State — 设备状态变化
	c.mustSubscribeWildcard("thing/product/+/state", func(msg *Message) {
		gatewaySN := extractSNFromTopic(msg.Topic)
		var stateMsg StateMessage
		if err := json.Unmarshal(msg.Payload, &stateMsg); err != nil {
			c.log.Errorf("解析State消息失败: %v", err)
			return
		}
		c.globalMu.RLock()
		handler := c.onState
		c.globalMu.RUnlock()
		if handler != nil {
			c.safeCall("State", func() { handler(gatewaySN, &stateMsg) })
		}
	})

	// 3. Status — 设备上下线拓扑
	c.mustSubscribeWildcard("sys/product/+/status", func(msg *Message) {
		gatewaySN := extractSNFromTopic(msg.Topic)
		var statusMsg StatusMessage
		if err := json.Unmarshal(msg.Payload, &statusMsg); err != nil {
			c.log.Errorf("解析Status消息失败: %v", err)
			return
		}
		c.globalMu.RLock()
		handler := c.onDeviceTopo
		c.globalMu.RUnlock()
		if handler != nil {
			c.safeCall("DeviceTopo", func() { handler(gatewaySN, &statusMsg) })
		}
	})

	// 4. Services Reply — 服务回复
	c.mustSubscribeWildcard("thing/product/+/services_reply", func(msg *Message) {
		gatewaySN := extractSNFromTopic(msg.Topic)
		var reply ServiceReply
		if err := json.Unmarshal(msg.Payload, &reply); err != nil {
			c.log.Errorf("解析services_reply消息失败: %v", err)
			return
		}
		c.globalMu.RLock()
		handler := c.onServicesReply
		c.globalMu.RUnlock()
		if handler != nil {
			c.safeCall("ServicesReply", func() { handler(gatewaySN, &reply) })
		}
	})

	// 5. Property Set Reply — 属性设置回复
	c.mustSubscribeWildcard("thing/product/+/property/set_reply", func(msg *Message) {
		gatewaySN := extractSNFromTopic(msg.Topic)
		var reply PropertySetReply
		if err := json.Unmarshal(msg.Payload, &reply); err != nil {
			c.log.Errorf("解析PropertySetReply消息失败: %v", err)
			return
		}
		c.globalMu.RLock()
		handler := c.onPropertySet
		c.globalMu.RUnlock()
		if handler != nil {
			c.safeCall("PropertySetReply", func() { handler(gatewaySN, &reply) })
		}
	})

	// 6. Events — 事件消息（按method分发）
	c.mustSubscribeWildcard("thing/product/+/events", func(msg *Message) {
		gatewaySN := extractSNFromTopic(msg.Topic)
		var event EventMessage
		if err := json.Unmarshal(msg.Payload, &event); err != nil {
			c.log.Errorf("解析Event消息失败: %v", err)
			return
		}
		c.globalMu.RLock()
		handler, ok := c.onEvent[event.Method]
		c.globalMu.RUnlock()
		if ok && handler != nil {
			dataBytes, err := json.Marshal(event.Data)
			if err != nil {
				c.log.Errorf("序列化Event.Data失败(method=%s): %v", event.Method, err)
				return
			}
			method := event.Method
			c.safeCall("Event:"+method, func() { handler(gatewaySN, dataBytes) })
		}
	})

	// 7. Requests Reply — 请求回复
	c.mustSubscribeWildcard("thing/product/+/requests_reply", func(msg *Message) {
		gatewaySN := extractSNFromTopic(msg.Topic)
		var replyMsg RequestReply
		if err := json.Unmarshal(msg.Payload, &replyMsg); err != nil {
			c.log.Errorf("解析requests_reply消息失败: %v", err)
			return
		}
		c.globalMu.RLock()
		handler := c.onRequestsReply
		c.globalMu.RUnlock()
		if handler != nil {
			c.safeCall("RequestsReply", func() { handler(gatewaySN, &replyMsg) })
		}
	})
}

// extractSNFromTopic 从MQTT Topic中提取设备SN
func extractSNFromTopic(topic string) string {
	parts := strings.Split(topic, "/")
	if len(parts) >= 3 {
		return parts[2]
	}
	return ""
}

// ==================== 全局回调注册 ====================

func (c *Client) OnOSD(handler func(gatewaySN string, msg *OSDMessage)) {
	c.globalMu.Lock(); defer c.globalMu.Unlock()
	c.onOSD = handler
}

func (c *Client) OnState(handler func(gatewaySN string, msg *StateMessage)) {
	c.globalMu.Lock(); defer c.globalMu.Unlock()
	c.onState = handler
}

func (c *Client) OnDeviceTopo(handler func(gatewaySN string, msg *StatusMessage)) {
	c.globalMu.Lock(); defer c.globalMu.Unlock()
	c.onDeviceTopo = handler
}

func (c *Client) OnServicesReply(handler func(gatewaySN string, msg *ServiceReply)) {
	c.globalMu.Lock(); defer c.globalMu.Unlock()
	c.onServicesReply = handler
}

func (c *Client) OnPropertySetReply(handler func(gatewaySN string, msg *PropertySetReply)) {
	c.globalMu.Lock(); defer c.globalMu.Unlock()
	c.onPropertySet = handler
}

func (c *Client) OnRequestsReply(handler func(gatewaySN string, msg *RequestReply)) {
	c.globalMu.Lock(); defer c.globalMu.Unlock()
	c.onRequestsReply = handler
}

func (c *Client) OnEvent(method string, handler func(gatewaySN string, data []byte)) {
	c.globalMu.Lock(); defer c.globalMu.Unlock()
	c.onEvent[method] = handler
}
