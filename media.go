package dji

// MediaService 媒体管理服务
type MediaService struct {
	client *Client
}

// NewMediaService 创建媒体管理服务
func NewMediaService(client *Client) *MediaService {
	return &MediaService{client: client}
}

// MediaFileInfo 媒体文件信息
type MediaFileInfo struct {
	FileName     string `json:"file_name"`     // 文件名
	FileSize     int64  `json:"file_size"`     // 文件大小（字节）
	FileType     string `json:"file_type"`     // 文件类型
	CreateTime   int64  `json:"create_time"`   // 创建时间（毫秒时间戳）
	ThumbnailURL string `json:"thumbnail_url"` // 缩略图URL
	FileURL      string `json:"file_url"`      // 文件URL
}

// 媒体文件类型
const (
	MediaTypePhoto = "photo" // 照片
	MediaTypeVideo = "video" // 视频
)

// 注意：媒体管理功能通常需要配合云存储服务使用
// 具体的媒体上传下载功能需要根据实际的云存储方案实现
