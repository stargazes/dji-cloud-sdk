package dji

import (
	"encoding/json"
	"fmt"
)

// LiveService 直播功能服务
type LiveService struct {
	client *Client
}

// NewLiveService 创建直播功能服务
func NewLiveService(client *Client) *LiveService {
	return &LiveService{client: client}
}

// StartLiveRequest 开始直播请求
type StartLiveRequest struct {
	URLType      LiveURLType `json:"url_type"`      // 直播协议类型
	URL          string      `json:"url"`           // 直播参数
	VideoID      string      `json:"video_id"`      // 直播视频流ID
	VideoQuality LiveQuality `json:"video_quality"` // 直播质量
}

// StartLive 开始直播
func (s *LiveService) StartLive(gatewaySN string, req *StartLiveRequest) error {
	msg := NewBaseMessage("live_start_push")
	msg.Data = req
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化开始直播消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// StopLive 停止直播
func (s *LiveService) StopLive(gatewaySN string, videoID string) error {
	msg := NewBaseMessage("live_stop_push")
	msg.Data = map[string]interface{}{
		"video_id": videoID,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化停止直播消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ChangeLiveCamera 切换直播相机
func (s *LiveService) ChangeLiveCamera(gatewaySN string, videoID string, cameraPosition CameraPosition) error {
	msg := NewBaseMessage("live_camera_change")
	msg.Data = map[string]interface{}{
		"video_id":        videoID,
		"camera_position": cameraPosition,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化切换相机消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// ChangeLiveLens 设置直播镜头
func (s *LiveService) ChangeLiveLens(gatewaySN string, videoType VideoType) error {
	msg := NewBaseMessage("live_lens_change")
	msg.Data = map[string]interface{}{
		"video_type": videoType,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化切换镜头消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// SetLiveQuality 设置直播清晰度
func (s *LiveService) SetLiveQuality(gatewaySN string, videoID string, quality LiveQuality) error {
	msg := NewBaseMessage("live_set_quality")
	msg.Data = map[string]interface{}{
		"video_id":      videoID,
		"video_quality": quality,
	}
	
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化设置清晰度消息失败: %w", err)
	}
	
	topic := TopicServices(gatewaySN)
	return s.client.Publish(topic, payload)
}

// BuildVideoID 构建视频流ID
// 格式: {sn}/{camera_index}/{video_index}
// camera_index格式: {type-subtype-gimbalindex}
func BuildVideoID(sn string, cameraType int, cameraSubType int, gimbalIndex int, videoIndex int) string {
	return fmt.Sprintf("%s/%d-%d-%d/normal-%d", sn, cameraType, cameraSubType, gimbalIndex, videoIndex)
}

// BuildRTMPURL 构建RTMP直播URL
func BuildRTMPURL(host string, port int, app string, stream string) string {
	return fmt.Sprintf("rtmp://%s:%d/%s/%s", host, port, app, stream)
}

// BuildGB28181URL 构建GB28181直播URL
func BuildGB28181URL(serverIP string, serverPort int, serverID string, agentID string, agentPassword string, localPort int, channel string) string {
	return fmt.Sprintf("serverIP=%s&serverPort=%d&serverID=%s&agentID=%s&agentPassword=%s&localPort=%d&channel=%s",
		serverIP, serverPort, serverID, agentID, agentPassword, localPort, channel)
}

// BuildWebRTCURL 构建WebRTC直播URL (WHIP协议)
func BuildWebRTCURL(host string, port int, app string, stream string) string {
	return fmt.Sprintf("http://%s:%d/rtc/v1/whip/?app=%s&stream=%s", host, port, app, stream)
}
