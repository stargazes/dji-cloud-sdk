package dji

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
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

// ClientConfig MQTT客户端配置
type ClientConfig struct {
	Broker   string        // MQTT服务器地址
	ClientID string        // 客户端ID
	Username string        // 用户名
	Password string        // 密码
	TLS      *tls.Config   // TLS配置（可选）
	Timeout  time.Duration // 连接超时时间，默认30秒
	Logger   *Logger       // 日志（可选，不设置则输出到 os.Stderr）
}

// Client DJI Dock 3 SDK客户端
type Client struct {
	config     *ClientConfig
	log        *Logger
	mqttClient mqtt.Client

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

// NewClient 创建新的DJI Dock 3客户端
func NewClient(config *ClientConfig) (*Client, error) {
	if config.Broker == "" {
		return nil, fmt.Errorf("broker地址不能为空")
	}
	if config.ClientID == "" {
		return nil, fmt.Errorf("clientID不能为空")
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.Logger == nil {
		config.Logger = defaultLogger()
	}

	client := &Client{
		config:  config,
		log:     config.Logger,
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

	return client, nil
}

// Connect 连接到MQTT服务器
func (c *Client) Connect() error {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(c.config.Broker)
	opts.SetClientID(c.config.ClientID)
	opts.SetUsername(c.config.Username)
	opts.SetPassword(c.config.Password)
	opts.SetConnectTimeout(c.config.Timeout)
	opts.SetAutoReconnect(true)
	opts.SetCleanSession(true)

	if c.config.TLS != nil {
		opts.SetTLSConfig(c.config.TLS)
	}

	opts.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
		c.log.Errorf("MQTT连接丢失: %v", err)
	})

	opts.SetOnConnectHandler(func(_ mqtt.Client) {
		c.log.Infof("MQTT连接成功，自动订阅通配Topic")
		c.subscribeWildcardTopics()
	})

	c.mqttClient = mqtt.NewClient(opts)

	if token := c.mqttClient.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("连接MQTT服务器失败: %w", token.Error())
	}

	return nil
}

// Disconnect 断开MQTT连接
func (c *Client) Disconnect() {
	if c.mqttClient != nil && c.mqttClient.IsConnected() {
		c.mqttClient.Disconnect(250)
	}
}

// IsConnected 检查是否已连接
func (c *Client) IsConnected() bool {
	return c.mqttClient != nil && c.mqttClient.IsConnected()
}

// Publish 发布消息到指定主题
func (c *Client) Publish(topic string, payload interface{}) error {
	if !c.IsConnected() {
		return fmt.Errorf("MQTT未连接")
	}

	token := c.mqttClient.Publish(topic, 1, false, payload)
	if !token.WaitTimeout(c.config.Timeout) {
		return fmt.Errorf("发布消息超时(topic=%s)", topic)
	}
	return token.Error()
}

// Subscribe 订阅主题
func (c *Client) Subscribe(topic string, callback mqtt.MessageHandler) error {
	if !c.IsConnected() {
		return fmt.Errorf("MQTT未连接")
	}

	token := c.mqttClient.Subscribe(topic, 1, callback)
	if !token.WaitTimeout(c.config.Timeout) {
		return fmt.Errorf("订阅超时(topic=%s)", topic)
	}
	return token.Error()
}

// Unsubscribe 取消订阅
func (c *Client) Unsubscribe(topics ...string) error {
	if !c.IsConnected() {
		return fmt.Errorf("MQTT未连接")
	}

	token := c.mqttClient.Unsubscribe(topics...)
	if !token.WaitTimeout(c.config.Timeout) {
		return fmt.Errorf("取消订阅超时")
	}
	return token.Error()
}

// mustSubscribe 内部订阅，失败时记录日志
func (c *Client) mustSubscribe(topic string, callback mqtt.MessageHandler) {
	token := c.mqttClient.Subscribe(topic, 1, callback)
	if !token.WaitTimeout(10 * time.Second) {
		c.log.Errorf("订阅超时: %s", topic)
	} else if token.Error() != nil {
		c.log.Errorf("订阅失败: %s, err=%v", topic, token.Error())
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

// subscribeWildcardTopics 订阅所有通配Topic（连接成功后自动调用）
func (c *Client) subscribeWildcardTopics() {
	// 1. OSD — 设备定频上报
	c.mustSubscribe("thing/product/+/osd", func(_ mqtt.Client, msg mqtt.Message) {
		gatewaySN := extractSNFromTopic(msg.Topic())
		var osdMsg OSDMessage
		if err := json.Unmarshal(msg.Payload(), &osdMsg); err != nil {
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
	c.mustSubscribe("thing/product/+/state", func(_ mqtt.Client, msg mqtt.Message) {
		gatewaySN := extractSNFromTopic(msg.Topic())
		var stateMsg StateMessage
		if err := json.Unmarshal(msg.Payload(), &stateMsg); err != nil {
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
	c.mustSubscribe("sys/product/+/status", func(_ mqtt.Client, msg mqtt.Message) {
		gatewaySN := extractSNFromTopic(msg.Topic())
		var statusMsg StatusMessage
		if err := json.Unmarshal(msg.Payload(), &statusMsg); err != nil {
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
	c.mustSubscribe("thing/product/+/services_reply", func(_ mqtt.Client, msg mqtt.Message) {
		gatewaySN := extractSNFromTopic(msg.Topic())
		var reply ServiceReply
		if err := json.Unmarshal(msg.Payload(), &reply); err != nil {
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
	c.mustSubscribe("thing/product/+/property/set_reply", func(_ mqtt.Client, msg mqtt.Message) {
		gatewaySN := extractSNFromTopic(msg.Topic())
		var reply PropertySetReply
		if err := json.Unmarshal(msg.Payload(), &reply); err != nil {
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
	c.mustSubscribe("thing/product/+/events", func(_ mqtt.Client, msg mqtt.Message) {
		gatewaySN := extractSNFromTopic(msg.Topic())
		var event EventMessage
		if err := json.Unmarshal(msg.Payload(), &event); err != nil {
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
			method := event.Method // 捕获变量
			c.safeCall("Event:"+method, func() { handler(gatewaySN, dataBytes) })
		}
	})

	// 7. Requests Reply — 请求回复
	c.mustSubscribe("thing/product/+/requests_reply", func(_ mqtt.Client, msg mqtt.Message) {
		gatewaySN := extractSNFromTopic(msg.Topic())
		var replyMsg RequestReply
		if err := json.Unmarshal(msg.Payload(), &replyMsg); err != nil {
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
// Connect 时会自动订阅通配 Topic，收到任何设备的数据都会触发回调

// OnOSD 注册设备定频上报回调
func (c *Client) OnOSD(handler func(gatewaySN string, msg *OSDMessage)) {
	c.globalMu.Lock()
	defer c.globalMu.Unlock()
	c.onOSD = handler
}

// OnState 注册设备状态变化回调
func (c *Client) OnState(handler func(gatewaySN string, msg *StateMessage)) {
	c.globalMu.Lock()
	defer c.globalMu.Unlock()
	c.onState = handler
}

// OnDeviceTopo 注册设备上下线拓扑回调
func (c *Client) OnDeviceTopo(handler func(gatewaySN string, msg *StatusMessage)) {
	c.globalMu.Lock()
	defer c.globalMu.Unlock()
	c.onDeviceTopo = handler
}

// OnServicesReply 注册服务回复回调
func (c *Client) OnServicesReply(handler func(gatewaySN string, msg *ServiceReply)) {
	c.globalMu.Lock()
	defer c.globalMu.Unlock()
	c.onServicesReply = handler
}

// OnPropertySetReply 注册属性设置回复回调
func (c *Client) OnPropertySetReply(handler func(gatewaySN string, msg *PropertySetReply)) {
	c.globalMu.Lock()
	defer c.globalMu.Unlock()
	c.onPropertySet = handler
}

// OnRequestsReply 注册请求回复回调
func (c *Client) OnRequestsReply(handler func(gatewaySN string, msg *RequestReply)) {
	c.globalMu.Lock()
	defer c.globalMu.Unlock()
	c.onRequestsReply = handler
}

// OnEvent 注册事件回调（按 method 匹配，可多次调用注册不同事件）
// method 对应 DJI 物模型事件名，如 "hms"、"flighttask_progress"、"airsense_data" 等
func (c *Client) OnEvent(method string, handler func(gatewaySN string, data []byte)) {
	c.globalMu.Lock()
	defer c.globalMu.Unlock()
	c.onEvent[method] = handler
}
