package dji

import (
	"crypto/tls"
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// ClientConfig MQTT客户端配置
type ClientConfig struct {
	Broker   string        // MQTT服务器地址，例如: tcp://mqtt.example.com:1883
	ClientID string        // 客户端ID
	Username string        // 用户名
	Password string        // 密码
	TLS      *tls.Config   // TLS配置（可选）
	Timeout  time.Duration // 连接超时时间，默认30秒
}

// Client DJI Dock 3 SDK客户端
type Client struct {
	config     *ClientConfig
	mqttClient mqtt.Client

	// 功能模块
	Device       *DeviceService       // 设备管理
	Organization *OrganizationService // 组织管理
	Wayline      *WaylineService      // 航线管理
	Live         *LiveService         // 直播功能
	Media        *MediaService        // 媒体管理
	HMS          *HMSService          // 健康管理
	Firmware     *FirmwareService     // 固件升级
	RemoteLog    *RemoteLogService    // 远程日志
	Config       *ConfigService       // 配置管理
	DRC          *DRCService          // 指令飞行
	FlyRegion    *FlyRegionService    // 自定义飞行区
	FlySafe       *FlySafeService       // 远程解禁
	AirSense      *AirSenseService      // 空域感知
	PSDK          *PSDKService          // PSDK负载
	RemoteCtrl    *RemoteCtrlService    // 远程调试
	RemoteControl *RemoteControlService // 远程控制(高级DRC)

	// 消息处理器
	handlers *MessageHandlers
}

// MessageHandlers 消息处理器集合
type MessageHandlers struct {
	OSDHandlers   map[string]OSDHandler
	StateHandlers map[string]StateHandler
	EventHandlers map[string]EventHandler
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

	client := &Client{
		config: config,
		handlers: &MessageHandlers{
			OSDHandlers:   make(map[string]OSDHandler),
			StateHandlers: make(map[string]StateHandler),
			EventHandlers: make(map[string]EventHandler),
		},
	}

	// 初始化各个服务模块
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
	client.DRC = NewDRCService(client)
	client.FlyRegion = NewFlyRegionService(client)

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

	// 设置连接丢失处理
	opts.SetConnectionLostHandler(func(client mqtt.Client, err error) {
		fmt.Printf("MQTT连接丢失: %v\n", err)
	})

	// 设置连接成功处理
	opts.SetOnConnectHandler(func(client mqtt.Client) {
		fmt.Println("MQTT连接成功")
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
	token.Wait()
	return token.Error()
}

// Subscribe 订阅主题
func (c *Client) Subscribe(topic string, callback mqtt.MessageHandler) error {
	if !c.IsConnected() {
		return fmt.Errorf("MQTT未连接")
	}

	token := c.mqttClient.Subscribe(topic, 1, callback)
	token.Wait()
	return token.Error()
}

// Unsubscribe 取消订阅
func (c *Client) Unsubscribe(topics ...string) error {
	if !c.IsConnected() {
		return fmt.Errorf("MQTT未连接")
	}

	token := c.mqttClient.Unsubscribe(topics...)
	token.Wait()
	return token.Error()
}
