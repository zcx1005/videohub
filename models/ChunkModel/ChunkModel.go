/*
 * @Descripttion: 分片上传模型 - Chunk Upload Model
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:40
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/20 下午 03:40
 */
package ChunkModel

import "time"

// 分片上传状态常量
const (
	ChunkStatusUploading = 0 // 上传中
	ChunkStatusMerging   = 1 // 合并中
	ChunkStatusCompleted = 2 // 完成
	ChunkStatusFailed    = 3 // 失败
)

/**
 * @Descripttion: 分片上传任务模型 - Chunk Upload Task Model
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:45
 */
type ChunkUpload struct {
	Id             int       `gorm:"primaryKey" json:"id"`
	UploadId       string    `json:"uploadId"`       // 上传任务ID（UUID）
	Vid            int       `json:"vid"`            // 关联的视频ID
	Uid            int       `json:"uid"`            // 上传用户ID
	Filename       string    `json:"filename"`       // 原始文件名
	FileSize       int64     `json:"fileSize"`       // 文件总大小
	ChunkSize      int64     `json:"chunkSize"`      // 分片大小
	ChunkCount     int       `json:"chunkCount"`     // 分片总数
	UploadedChunks string    `json:"uploadedChunks"` // 已上传的分片索引，逗号分隔
	Status         int       `json:"status"`         // 状态
	Create_Time    time.Time `json:"create_time"`
	Update_Time    time.Time `json:"update_time"`
}

/**
 * @Descripttion: 分片上传初始化请求 - Chunk Upload Init Request
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:50
 */
type ChunkInitRequest struct {
	Filename   string `json:"filename"`   // 原始文件名
	FileSize   int64  `json:"fileSize"`   // 文件总大小（字节）
	ChunkSize  int64  `json:"chunkSize"`  // 每个分片大小（字节），建议5MB
	ChunkCount int    `json:"chunkCount"` // 分片总数
	Detail     string `json:"detail"`     // 视频标题
	Cid        int    `json:"cid"`        // 分类ID
}

/**
 * @Descripttion: 分片上传初始化响应 - Chunk Upload Init Response
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:55
 */
type ChunkInitResponse struct {
	UploadId string `json:"uploadId"` // 上传任务ID
	Vid      int    `json:"vid"`      // 预分配的视频ID
}

/**
 * @Descripttion: 分片合并请求 - Chunk Merge Request
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:00
 */
type ChunkMergeRequest struct {
	UploadId string `json:"uploadId"` // 上传任务ID
}

/**
 * @Descripttion: 上传进度查询请求 - Upload Progress Request
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:05
 */
type ChunkProgressRequest struct {
	UploadId string `json:"uploadId"` // 上传任务ID
}

/**
 * @Descripttion: 上传进度响应 - Upload Progress Response
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:10
 */
type ChunkProgressResponse struct {
	UploadId       string `json:"uploadId"`
	ChunkCount     int    `json:"chunkCount"`     // 分片总数
	UploadedCount  int    `json:"uploadedCount"`  // 已上传分片数
	UploadedChunks []int  `json:"uploadedChunks"` // 已上传的分片索引列表
	Status         int    `json:"status"`         // 状态
}
