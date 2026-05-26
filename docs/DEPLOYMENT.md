# DJI Dock 3 部署指南

## 架构说明

DJI Dock 3 上云API采用私有化部署模式，您需要自己搭建MQTT服务器：

```
┌─────────────────┐         ┌──────────────────┐         ┌─────────────────┐
│  DJI Dock 3     │ MQTT    │  您的MQTT服务器   │  SDK    │  您的云服务应用  │
│  机场设备       │ ◄─────► │  (Broker)        │ ◄─────► │  (Go应用)       │
└─────────────────┘         └──────────────────┘         └─────────────────┘
```

## 部署步骤

### 1. 搭建MQTT服务器

您需要自己搭建MQTT Broker，推荐使用以下方案：

#### 方案A: EMQX (推荐)

EMQX是一个高性能的MQTT消息服务器，支持大规模连接。

**Docker部署:**
```bash
docker run -d --name emqx \
  -p 1883:1883 \
  -p 8083:8083 \
  -p 8084:8084 \
  -p 8883:8883 \
  -p 18083:18083 \
  emqx/emqx:latest
```

**访问管理界面:**
- URL: http://your-server-ip:18083
- 默认用户名: admin
- 默认密码: public

**配置认证:**
1. 登录EMQX管理界面
2. 进入"认证" -> "密码认证"
3. 添加用户名和密码
4. 记录这些凭证，用于SDK配置

#### 方案B: Mosquitto

Mosquitto是一个轻量级的MQTT服务器。

**Docker部署:**
```bash
# 创建配置文件
mkdir -p /opt/mosquitto/config
cat > /opt/mosquitto/config/mosquitto.conf << EOF
listener 1883
allow_anonymous false
password_file /mosquitto/config/passwd
EOF

# 创建密码文件
docker run -it --rm -v /opt/mosquitto/config:/mosquitto/config eclipse-mosquitto \
  mosquitto_passwd -c /mosquitto/config/passwd your-username

# 启动Mosquitto
docker run -d --name mosquitto \
  -p 1883:1883 \
  -v /opt/mosquitto/config:/mosquitto/config \
  eclipse-mosquitto
```

#### 方案C: 阿里云/腾讯云 IoT平台

如果您使用云服务商的IoT平台，可以直接使用其提供的MQTT服务：

**阿里云IoT平台:**
- 产品: 物联网平台
- 协议: MQTT
- 文档: https://help.aliyun.com/product/30520.html

**腾讯云IoT Hub:**
- 产品: 物联网通信
- 协议: MQTT
- 文档: https://cloud.tencent.com/product/iothub

### 2. 配置DJI Dock 3机场

在DJI Dock 3的管理界面中配置MQTT连接：

1. 登录机场管理界面
2. 进入"网络设置" -> "云平台配置"
3. 配置MQTT服务器信息：
   - **服务器地址**: 您的MQTT服务器IP或域名
   - **端口**: 1883 (非加密) 或 8883 (TLS加密)
   - **客户端ID**: 机场的唯一标识（通常是机场SN）
   - **用户名**: MQTT服务器的用户名
   - **密码**: MQTT服务器的密码
4. 保存并测试连接

### 3. 配置SDK

在您的Go应用中配置SDK连接到同一个MQTT服务器：

```go
package main

import (
    "log"
    dji "github.com/yourusername/dji-dock3-sdk"
)

func main() {
    config := &dji.ClientConfig{
        // MQTT服务器地址
        Broker:   "tcp://your-mqtt-server.com:1883",
        
        // 您的应用客户端ID（不要与机场的ClientID重复）
        ClientID: "cloud-app-001",
        
        // MQTT服务器的用户名和密码（与机场配置的相同）
        Username: "your-mqtt-username",
        Password: "your-mqtt-password",
    }
    
    client, err := dji.NewClient(config)
    if err != nil {
        log.Fatal(err)
    }
    
    if err := client.Connect(); err != nil {
        log.Fatal(err)
    }
    defer client.Disconnect()
    
    // 使用机场的SN作为gatewaySN
    gatewaySN := "1234567890ABCDEF" // 替换为您的机场SN
    
    // 订阅机场数据
    client.Device.SubscribeOSD(gatewaySN, func(osd *dji.OSDMessage) {
        log.Printf("收到机场数据: %+v", osd.Data)
    })
    
    // 保持运行
    select {}
}
```

## 配置参数详解

### ClientConfig 参数说明

```go
type ClientConfig struct {
    // MQTT服务器地址
    // 格式: tcp://host:port 或 ssl://host:port
    // 示例: 
    //   - "tcp://192.168.1.100:1883"  (本地服务器)
    //   - "tcp://mqtt.example.com:1883"  (域名)
    //   - "ssl://mqtt.example.com:8883"  (TLS加密)
    Broker   string
    
    // 客户端ID，必须唯一
    // 建议格式: "app-{应用名}-{实例编号}"
    // 示例: "app-cloud-service-001"
    ClientID string
    
    // MQTT服务器的用户名
    // 在MQTT服务器中创建的用户
    Username string
    
    // MQTT服务器的密码
    // 对应用户名的密码
    Password string
    
    // TLS配置（可选）
    // 用于加密连接
    TLS      *tls.Config
    
    // 连接超时时间（可选）
    // 默认30秒
    Timeout  time.Duration
}
```

## 安全建议

### 1. 使用TLS加密

生产环境建议使用TLS加密MQTT连接：

```go
import (
    "crypto/tls"
    "crypto/x509"
    "io/ioutil"
)

// 加载CA证书
caCert, err := ioutil.ReadFile("ca.crt")
if err != nil {
    log.Fatal(err)
}

caCertPool := x509.NewCertPool()
caCertPool.AppendCertsFromPEM(caCert)

tlsConfig := &tls.Config{
    RootCAs: caCertPool,
}

config := &dji.ClientConfig{
    Broker:   "ssl://mqtt.example.com:8883",
    ClientID: "cloud-app-001",
    Username: "username",
    Password: "password",
    TLS:      tlsConfig,
}
```

### 2. 使用环境变量

不要在代码中硬编码敏感信息：

```go
import "os"

config := &dji.ClientConfig{
    Broker:   os.Getenv("MQTT_BROKER"),
    ClientID: os.Getenv("MQTT_CLIENT_ID"),
    Username: os.Getenv("MQTT_USERNAME"),
    Password: os.Getenv("MQTT_PASSWORD"),
}
```

### 3. 网络隔离

建议将MQTT服务器部署在内网，通过VPN或专线连接机场。

### 4. 访问控制

在MQTT服务器中配置ACL（访问控制列表），限制不同客户端的Topic访问权限。

**EMQX ACL配置示例:**
```
# 机场只能发布和订阅自己的Topic
{allow, {user, "dock-sn-123"}, publish, ["thing/product/dock-sn-123/#"]}.
{allow, {user, "dock-sn-123"}, subscribe, ["thing/product/dock-sn-123/#"]}.

# 云服务可以订阅所有机场的Topic
{allow, {user, "cloud-app"}, subscribe, ["thing/product/+/#"]}.
{allow, {user, "cloud-app"}, publish, ["thing/product/+/#"]}.
```

## 常见问题

### Q1: 机场无法连接到MQTT服务器

**检查清单:**
1. 网络连通性：机场能否ping通MQTT服务器
2. 防火墙：是否开放1883端口
3. MQTT服务器状态：是否正常运行
4. 认证信息：用户名密码是否正确

### Q2: SDK连接成功但收不到机场数据

**可能原因:**
1. 机场未连接到MQTT服务器
2. Topic订阅错误：检查gatewaySN是否正确
3. MQTT ACL限制：检查权限配置

### Q3: 如何获取机场的SN（序列号）

机场SN通常在以下位置：
1. 机场设备标签
2. 机场管理界面 -> 设备信息
3. DJI官方管理工具

### Q4: 是否需要公网IP

不一定需要。推荐方案：
- **方案1**: 机场和MQTT服务器在同一内网
- **方案2**: 使用VPN连接
- **方案3**: 使用云服务商的IoT平台（自带公网接入）

## 生产环境部署建议

### 高可用架构

```
                    ┌─────────────┐
                    │  负载均衡器  │
                    └──────┬──────┘
                           │
        ┌──────────────────┼──────────────────┐
        │                  │                  │
   ┌────▼────┐       ┌────▼────┐       ┌────▼────┐
   │ EMQX-1  │       │ EMQX-2  │       │ EMQX-3  │
   │ (主节点) │◄─────►│ (从节点) │◄─────►│ (从节点) │
   └─────────┘       └─────────┘       └─────────┘
```

### 监控告警

建议监控以下指标：
- MQTT连接数
- 消息吞吐量
- 消息延迟
- 服务器资源使用率

### 日志管理

记录以下日志：
- 机场连接/断开事件
- 任务执行记录
- 错误和异常
- 性能指标

## 示例配置文件

创建 `config.yaml`:

```yaml
mqtt:
  broker: "tcp://mqtt.example.com:1883"
  client_id: "cloud-app-001"
  username: "your-username"
  password: "your-password"
  timeout: 30s

devices:
  - gateway_sn: "1234567890ABCDEF"
    name: "机场-01"
    location: "北京"
  - gateway_sn: "ABCDEF1234567890"
    name: "机场-02"
    location: "上海"
```

加载配置：

```go
import (
    "gopkg.in/yaml.v2"
    "io/ioutil"
)

type Config struct {
    MQTT struct {
        Broker   string `yaml:"broker"`
        ClientID string `yaml:"client_id"`
        Username string `yaml:"username"`
        Password string `yaml:"password"`
        Timeout  string `yaml:"timeout"`
    } `yaml:"mqtt"`
    Devices []struct {
        GatewaySN string `yaml:"gateway_sn"`
        Name      string `yaml:"name"`
        Location  string `yaml:"location"`
    } `yaml:"devices"`
}

func loadConfig(filename string) (*Config, error) {
    data, err := ioutil.ReadFile(filename)
    if err != nil {
        return nil, err
    }
    
    var config Config
    err = yaml.Unmarshal(data, &config)
    return &config, err
}
```

## 参考资料

- [EMQX官方文档](https://www.emqx.io/docs/)
- [Mosquitto官方文档](https://mosquitto.org/documentation/)
- [MQTT协议规范](https://mqtt.org/mqtt-specification/)
- [DJI开发者文档](https://developer.dji.com/doc/cloud-api-tutorial/cn/)
