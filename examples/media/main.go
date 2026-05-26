package main

import (
	"log"
	"time"

	dji "gitee.com/stargazes/dji-cloud-sdk.git"
)

func main() {
	// 创建客户端
	config := &dji.ClientConfig{
		Broker:   "tcp://mqtt.example.com:1883",
		ClientID: "media-client",
		Username: "username",
		Password: "password",
	}

	client, err := dji.NewClient(config)
	if err != nil {
		log.Fatalf("创建客户端失败: %v", err)
	}

	if err := client.Connect(); err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer client.Disconnect()

	gatewaySN := "your-gateway-sn"

	// 订阅媒体上传进度
	err = client.Media.SubscribeMediaUploadProgress(gatewaySN, func(progress *dji.MediaUploadProgress) {
		log.Printf("媒体上传进度: 文件=%s, 进度=%d%%, 状态=%s",
			progress.FileName,
			progress.Progress,
			progress.Status)
	})
	if err != nil {
		log.Fatalf("订阅上传进度失败: %v", err)
	}

	// 示例1: 获取媒体文件列表
	log.Println("获取媒体文件列表...")
	if err := client.Media.GetMediaFileList(gatewaySN); err != nil {
		log.Printf("获取文件列表失败: %v", err)
	}

	time.Sleep(2 * time.Second)

	// 示例2: 请求媒体上传
	log.Println("请求媒体上传...")
	uploadReq := &dji.MediaUploadRequest{
		Files: []dji.MediaUploadFile{
			{
				FileName:    "photo_001.jpg",
				Fingerprint: "md5-hash-of-file",
				ObjectKey:   "media/2024/01/photo_001.jpg",
			},
		},
	}

	if err := client.Media.RequestMediaUpload(gatewaySN, uploadReq); err != nil {
		log.Printf("请求上传失败: %v", err)
	}

	time.Sleep(2 * time.Second)

	// 示例3: 快速上传（自动上传任务产生的媒体）
	log.Println("请求快速上传...")
	fastUploadReq := &dji.MediaFastUploadRequest{
		FlightID: "flight-123",
		Files: []string{
			"md5-hash-1",
			"md5-hash-2",
		},
	}

	if err := client.Media.RequestMediaFastUpload(gatewaySN, fastUploadReq); err != nil {
		log.Printf("快速上传失败: %v", err)
	}

	time.Sleep(5 * time.Second)

	// 示例4: 请求媒体下载
	log.Println("请求媒体下载...")
	downloadReq := &dji.MediaDownloadRequest{
		Files: []dji.MediaDownloadFile{
			{
				FileName:    "photo_001.jpg",
				Fingerprint: "md5-hash-of-file",
			},
		},
	}

	if err := client.Media.RequestMediaDownload(gatewaySN, downloadReq); err != nil {
		log.Printf("请求下载失败: %v", err)
	}

	time.Sleep(2 * time.Second)

	// 示例5: 删除媒体文件
	log.Println("删除媒体文件...")
	deleteReq := &dji.MediaDeleteRequest{
		Files: []string{
			"md5-hash-of-file",
		},
	}

	if err := client.Media.DeleteMedia(gatewaySN, deleteReq); err != nil {
		log.Printf("删除文件失败: %v", err)
	}

	log.Println("媒体管理示例完成，保持运行监听进度...")
	time.Sleep(30 * time.Second)
}
