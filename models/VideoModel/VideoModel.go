/*
 * @Descripttion: 视频模型 - Video Model
 * @Author: Awaffer
 * @Date: 2025/09/27 下午 03:33
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/20 下午 03:00
 */
package VideoModel

import "time"

// 视频处理状态常量
const (
	StatusUploading  = 0 // 上传中
	StatusProcessing = 1 // 处理中（转码）
	StatusCompleted  = 2 // 处理完成
	StatusFailed     = 3 // 处理失败
)

/**
 * @Descripttion: 视频模型 - Video Model
 * @Author: Awaffer
 * @Date: 2025/09/27 下午 03:34
 */
type Video struct {
	Vid         int `gorm:"primaryKey" json:"vid"`
	Uid         int
	Detail      string
	Watch       int
	Vtime       string
	Cid         int
	Isdelete    int
	Status      int    // 视频处理状态: 0=上传中, 1=处理中, 2=完成, 3=失败
	Resolution  string // 原始分辨率，如 "1920x1080"
	Create_Time time.Time
	Update_Time time.Time
}

/**
 * @Descripttion: 视频Redis模型 - Video Redis Model
 * @Author: Awaffer
 * @Date: 2025/09/27 下午 03:34
 */
type VideoRe struct {
	Vid         int       `json:"vid"`
	Uid         int       `json:"uid"`
	Username    string    `json:"username"`
	Detail      string    `json:"detail"`
	Watch       int       `json:"watch"`
	Vtime       string    `json:"vtime"`
	Cid         int       `json:"cid"`
	Status      int       `json:"status"`
	Create_Time time.Time `json:"create_time"`
}

/**
 * @Descripttion: 视频数据请求模型 - Video Data Request Model
 * @Author: Awaffer
 * @Date: 2025/09/27 下午 03:34
 */
type VideoRequest struct {
	Page int `json:"page"`
	Size int `json:"size"`
}

/**
 * @Descripttion: 视频数据请求模型Class - Video Data Request Model Class
 * @Author: Awaffer
 * @Date: 2025/05/27 下午 03:34
 */
type VideoRequestClass struct {
	Cid  int `json:"cid"`
	Page int `json:"page"`
	Size int `json:"size"`
}

/**
 * @Descripttion: 视频数据请求搜索模型Class - Video Data Request Search Model Class
 * @Author: Awaffer
 * @Date: 2025/9/08 下午 03:53
 */
type VideoRequestSearch struct {
	Cid  int    `json:"cid"`
	Key  string `json:"key"`
	Page int    `json:"page"`
	Size int    `json:"size"`
}

/**
 * @Descripttion: 视频编辑模型 - Video edit struct
 * @Author: Awaffer
 * @Date: 2025/06/30 下午 08:29
 */
type VideoEdit struct {
	Vid    int    `json:"vid"`
	Uid    int    `json:"uid"`
	Detail string `json:"detail"`
	Watch  int    `json:"watch"`
	Vtime  string `json:"vtime"`
	Cid    int    `json:"cid"`
}

/**
 * @Descripttion: 后台查询视频模型 - Admin search video struct
 * @Author: Awaffer
 * @Date: 2025/07/05 下午 12:16
 */
type VideoAdminSearch struct {
	Cid    int    `json:"cid"`
	Vid    int    `json:"vid"`
	Detail string `json:"detail"`
	Page   int    `json:"page"`
	Size   int    `json:"size"`
}

/**
 * @Descripttion: 后台视频数据模型 - Admin video struct
 * @Author: Awaffer
 * @Date: 2025/07/05 下午 03:13
 */
type VideoAdminRe struct {
	Vid         int       `json:"vid"`
	Detail      string    `json:"detail"`
	Watch       int       `json:"watch"`
	Vtime       string    `json:"vtime"`
	Cid         int       `json:"cid"`
	Isdelete    int       `json:"isdelete"`
	Status      int       `json:"status"`
	Resolution  string    `json:"resolution"`
	Create_Time time.Time `json:"create_time"`
}

/**
 * @Descripttion: 分片上传初始化请求 - Chunk Upload Init Request
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:10
 */
type ChunkUploadInitRequest struct {
	Filename   string `json:"filename"`   // 原始文件名
	FileSize   int64  `json:"fileSize"`   // 文件总大小
	ChunkSize  int64  `json:"chunkSize"`  // 每个分片大小
	ChunkCount int    `json:"chunkCount"` // 分片总数
	Detail     string `json:"detail"`     // 视频标题
	Cid        int    `json:"cid"`        // 分类ID
}

/**
 * @Descripttion: 分片上传初始化响应 - Chunk Upload Init Response
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:15
 */
type ChunkUploadInitResponse struct {
	UploadId string `json:"uploadId"` // 上传任务ID
	Vid      int    `json:"vid"`      // 预分配的视频ID
}

/**
 * @Descripttion: 分片上传请求 - Chunk Upload Request
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:20
 */
type ChunkUploadRequest struct {
	UploadId   string `json:"uploadId"`   // 上传任务ID
	ChunkIndex int    `json:"chunkIndex"` // 当前分片索引（从0开始）
}

/**
 * @Descripttion: 分片合并请求 - Chunk Merge Request
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:25
 */
type ChunkMergeRequest struct {
	UploadId   string `json:"uploadId"`   // 上传任务ID
	Vid        int    `json:"vid"`        // 视频ID
	ChunkCount int    `json:"chunkCount"` // 分片总数
}

/**
 * @Descripttion: 视频处理任务 - Video Process Task
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:30
 */
type VideoProcessTask struct {
	Vid        int    `json:"vid"`        // 视频ID
	SourcePath string `json:"sourcePath"` // 原始视频路径
	OutputDir  string `json:"outputDir"`  // 输出目录
}

/**
 * @Descripttion: HLS播放信息 - HLS Play Info
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 03:35
 */
type HLSPlayInfo struct {
	Vid        int      `json:"vid"`
	Status     int      `json:"status"`
	MasterUrl  string   `json:"masterUrl"`  // 主播放列表URL
	Qualities  []string `json:"qualities"`  // 可用清晰度列表 ["1080p", "720p", "480p", "360p"]
	CoverUrl   string   `json:"coverUrl"`   // 封面URL
	Duration   string   `json:"duration"`   // 时长
}
