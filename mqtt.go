package dji

import (
	"crypto/tls"
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Message 通用消息结构，屏蔽底层 MQTT 库差异
type Message struct {
	Topic   string
	Payload []byte
}

// MessageHandler 消息处理函数
type MessageHandler func(*Message)

// MQTTClient MQTT 客户端接口，业务层只依赖此接口
// 可替换为不同实现（paho、emqx 等），也可以注入 mock 做单元测试
type MQTTClient interface {
	Connect() error
	Disconnect()
	IsConnected() bool
	Publish(topic string, payload []byte) error
	Subscribe(topic string, qos byte, handler MessageHandler) error
	Unsubscribe(topics ...string) error
	// OnConnect 注册连接成功回调（用于断线重连后重新订阅）
	OnConnect(func())
}

// MQTTConfig MQTT 连接配置
type MQTTConfig struct {
	Broker   string
	ClientID string
	Username string
	Password string
	TLS      *tls.Config
	Timeout  time.Duration
	Logger   *Logger
}

// ==================== Paho 实现 ====================

// PahoMQTTClient 基于 paho.mqtt 的 MQTTClient 实现
type PahoMQTTClient struct {
	client   mqtt.Client
	log      *Logger
	timeout  time.Duration
	onConn   func()
}

// NewPahoMQTTClient 创建 paho MQTT 客户端
func NewPahoMQTTClient(cfg *MQTTConfig) (*PahoMQTTClient, error) {
	if cfg.Broker == "" {
		return nil, fmt.Errorf("broker地址不能为空")
	}
	if cfg.ClientID == "" {
		return nil, fmt.Errorf("clientID不能为空")
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.Logger == nil {
		cfg.Logger = defaultLogger()
	}

	pc := &PahoMQTTClient{
		log:     cfg.Logger,
		timeout: cfg.Timeout,
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker(cfg.Broker)
	opts.SetClientID(cfg.ClientID)
	opts.SetUsername(cfg.Username)
	opts.SetPassword(cfg.Password)
	opts.SetConnectTimeout(cfg.Timeout)
	opts.SetAutoReconnect(true)
	opts.SetCleanSession(true)

	if cfg.TLS != nil {
		opts.SetTLSConfig(cfg.TLS)
	}

	opts.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
		pc.log.Errorf("MQTT连接丢失: %v", err)
	})
	opts.SetOnConnectHandler(func(_ mqtt.Client) {
		pc.log.Infof("MQTT连接成功")
		if pc.onConn != nil {
			pc.onConn()
		}
	})

	pc.client = mqtt.NewClient(opts)
	return pc, nil
}

func (pc *PahoMQTTClient) Connect() error {
	if token := pc.client.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("连接MQTT服务器失败: %w", token.Error())
	}
	return nil
}

func (pc *PahoMQTTClient) Disconnect() {
	if pc.client != nil && pc.client.IsConnected() {
		pc.client.Disconnect(250)
	}
}

func (pc *PahoMQTTClient) IsConnected() bool {
	return pc.client != nil && pc.client.IsConnected()
}

func (pc *PahoMQTTClient) Publish(topic string, payload []byte) error {
	if !pc.IsConnected() {
		return fmt.Errorf("MQTT未连接")
	}
	token := pc.client.Publish(topic, 1, false, payload)
	if !token.WaitTimeout(pc.timeout) {
		return fmt.Errorf("发布消息超时(topic=%s)", topic)
	}
	return token.Error()
}

func (pc *PahoMQTTClient) Subscribe(topic string, qos byte, handler MessageHandler) error {
	if !pc.IsConnected() {
		return fmt.Errorf("MQTT未连接")
	}
	// 适配：dji.MessageHandler → mqtt.MessageHandler
	token := pc.client.Subscribe(topic, qos, func(_ mqtt.Client, msg mqtt.Message) {
		handler(&Message{Topic: msg.Topic(), Payload: msg.Payload()})
	})
	if !token.WaitTimeout(pc.timeout) {
		return fmt.Errorf("订阅超时(topic=%s)", topic)
	}
	return token.Error()
}

func (pc *PahoMQTTClient) Unsubscribe(topics ...string) error {
	if !pc.IsConnected() {
		return fmt.Errorf("MQTT未连接")
	}
	token := pc.client.Unsubscribe(topics...)
	if !token.WaitTimeout(pc.timeout) {
		return fmt.Errorf("取消订阅超时")
	}
	return token.Error()
}

func (pc *PahoMQTTClient) OnConnect(handler func()) {
	pc.onConn = handler
}

// subscribeWithoutCheck 内部使用，不检查连接状态（重连回调时还未设置连接状态）
func (pc *PahoMQTTClient) subscribeWithoutCheck(topic string, qos byte, handler MessageHandler) error {
	token := pc.client.Subscribe(topic, qos, func(_ mqtt.Client, msg mqtt.Message) {
		handler(&Message{Topic: msg.Topic(), Payload: msg.Payload()})
	})
	if !token.WaitTimeout(10 * time.Second) {
		return fmt.Errorf("订阅超时(topic=%s)", topic)
	}
	return token.Error()
}
