package dji

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// GenerateUUID 生成UUID
func GenerateUUID() string {
	return uuid.New().String()
}

// MarshalJSON 将对象序列化为JSON
func MarshalJSON(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

// UnmarshalJSON 将JSON反序列化为对象
func UnmarshalJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

// BuildTopic 构建MQTT主题
func BuildTopic(prefix, gatewaySN, suffix string) string {
	return fmt.Sprintf("%s/%s/%s", prefix, gatewaySN, suffix)
}

// TopicOSD 构建OSD主题
func TopicOSD(deviceSN string) string {
	return fmt.Sprintf("thing/product/%s/osd", deviceSN)
}

// TopicState 构建State主题
func TopicState(deviceSN string) string {
	return fmt.Sprintf("thing/product/%s/state", deviceSN)
}

// TopicServices 构建Services主题
func TopicServices(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/services", gatewaySN)
}

// TopicServicesReply 构建ServicesReply主题
func TopicServicesReply(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/services_reply", gatewaySN)
}

// TopicEvents 构建Events主题
func TopicEvents(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/events", gatewaySN)
}

// TopicEventsReply 构建EventsReply主题
func TopicEventsReply(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/events_reply", gatewaySN)
}

// TopicRequests 构建Requests主题
func TopicRequests(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/requests", gatewaySN)
}

// TopicRequestsReply 构建RequestsReply主题
func TopicRequestsReply(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/requests_reply", gatewaySN)
}

// TopicStatus 构建Status主题
func TopicStatus(gatewaySN string) string {
	return fmt.Sprintf("sys/product/%s/status", gatewaySN)
}

// TopicStatusReply 构建StatusReply主题
func TopicStatusReply(gatewaySN string) string {
	return fmt.Sprintf("sys/product/%s/status_reply", gatewaySN)
}

// TopicPropertySet 构建PropertySet主题
func TopicPropertySet(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/property/set", gatewaySN)
}

// TopicPropertySetReply 构建PropertySetReply主题
func TopicPropertySetReply(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/property/set_reply", gatewaySN)
}

// TopicDRCUp 构建DRC上行主题
func TopicDRCUp(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/drc/up", gatewaySN)
}

// TopicDRCDown 构建DRC下行主题
func TopicDRCDown(gatewaySN string) string {
	return fmt.Sprintf("thing/product/%s/drc/down", gatewaySN)
}
