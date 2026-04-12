/*
 * @Descripttion: 分片上传控制层 - Chunk Upload Controller
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:20
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/20 下午 06:20
 */
package ChunkController

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"videohub/caches/VideoCache"
	"videohub/models/ChunkModel"
	"videohub/models/VideoModel"
	"videohub/services/ChunkServices"
	"videohub/services/VideoServices"
	"videohub/services/VideoWorker"
	"videohub/utils/JsonUtils"
	"videohub/utils/LogUtils"
	"videohub/utils/UploadUtils"
	"videohub/utils/VideoUtils"
)

/**
 * @Descripttion: 初始化分片上传 - Initialize chunk upload
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:25
 * @Param: ChunkInitRequest
 * @Return: Json { uploadId, vid }
 */
func InitChunkUpload(ctx *gin.Context) {
	var req ChunkModel.ChunkInitRequest
	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(600, "参数错误 - Parameter error", ""))
		return
	}

	// 参数校验
	if req.Filename == "" || req.FileSize <= 0 || req.ChunkCount <= 0 {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(601, "参数不完整 - Incomplete parameters", ""))
		return
	}

	if req.Detail == "" {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(602, "视频标题不能为空 - Video title cannot be empty", ""))
		return
	}

	uid := ctx.MustGet("uid").(int)

	// 初始化上传任务
	uploadId, vid, err := ChunkServices.InitChunkUpload(uid, req)
	if err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(201, "初始化上传失败 - Init upload failed", ""))
		return
	}

	rData := map[string]interface{}{
		"uploadId": uploadId,
		"vid":      vid,
	}
	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", rData))
}

/**
 * @Descripttion: 上传单个分片 - Upload single chunk
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:30
 * @Param: uploadId (form)
 * @Param: chunkIndex (form)
 * @Param: file (form)
 * @Return: Json
 */
func UploadChunk(ctx *gin.Context) {
	uploadId := ctx.PostForm("uploadId")
	chunkIndexStr := ctx.PostForm("chunkIndex")

	if uploadId == "" || chunkIndexStr == "" {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(600, "参数错误 - Parameter error", ""))
		return
	}

	chunkIndex, err := strconv.Atoi(chunkIndexStr)
	if err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(601, "分片索引无效 - Invalid chunk index", ""))
		return
	}

	// 获取文件
	file, _, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(602, "获取文件失败 - Failed to get file", ""))
		return
	}
	defer file.Close()

	// 保存分片
	if err := ChunkServices.SaveChunk(uploadId, chunkIndex, file); err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(201, "保存分片失败 - Failed to save chunk", ""))
		return
	}

	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", ""))
}

/**
 * @Descripttion: 获取上传进度 - Get upload progress
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:35
 * @Param: uploadId
 * @Return: Json { chunkCount, uploadedCount, uploadedChunks, status }
 */
func GetUploadProgress(ctx *gin.Context) {
	var req ChunkModel.ChunkProgressRequest
	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(600, "参数错误 - Parameter error", ""))
		return
	}

	progress, err := ChunkServices.GetUploadProgress(req.UploadId)
	if err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(201, "获取进度失败 - Failed to get progress", ""))
		return
	}

	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", progress))
}

/**
 * @Descripttion: 合并分片并开始处理 - Merge chunks and start processing
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:40
 * @Param: uploadId
 * @Return: Json { vid }
 */
func MergeChunks(ctx *gin.Context) {
	var req ChunkModel.ChunkMergeRequest
	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(600, "参数错误 - Parameter error", ""))
		return
	}

	// 合并分片
	vid, filePath, err := ChunkServices.MergeChunks(req.UploadId)
	if err != nil {
		LogUtils.Logger(fmt.Sprintf("[ChunkController] 合并分片失败: %s", err.Error()))
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(201, "合并分片失败 - Failed to merge chunks: "+err.Error(), ""))
		return
	}

	// 获取视频时长
	vtime, _ := VideoUtils.GetVideoTotalTime(filePath)
	VideoServices.UpdateVideoTime(vid, vtime)

	// 提交异步处理任务
	task := VideoWorker.ProcessTask{
		Vid:        vid,
		SourcePath: filePath,
	}

	if !VideoWorker.SubmitTask(task) {
		// 队列满了，但文件已合并，标记为等待处理
		LogUtils.Logger(fmt.Sprintf("[ChunkController] 任务队列已满，vid=%d 等待处理", vid))
	}

	// 清除视频缓存
	VideoCache.VideoDeleteCaches()

	rData := map[string]interface{}{
		"vid":    vid,
		"status": VideoModel.StatusProcessing,
	}
	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", rData))
}

/**
 * @Descripttion: 获取视频处理状态 - Get video processing status
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:45
 * @Param: vid
 * @Return: Json { status, hlsInfo }
 */
func GetVideoStatus(ctx *gin.Context) {
	vidStr := ctx.Query("vid")
	if vidStr == "" {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(600, "参数错误 - Parameter error", ""))
		return
	}

	vid, err := strconv.Atoi(vidStr)
	if err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(601, "vid无效 - Invalid vid", ""))
		return
	}

	status := VideoServices.GetVideoStatus(vid)

	rData := map[string]interface{}{
		"vid":    vid,
		"status": status,
	}

	// 如果处理完成，返回 HLS 播放信息
	if status == VideoModel.StatusCompleted {
		hlsInfo := VideoServices.GetHLSPlayInfo(vid)
		if hlsInfo != nil {
			rData["hlsInfo"] = hlsInfo
		}
	}

	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", rData))
}

/**
 * @Descripttion: 获取 HLS 播放信息 - Get HLS play info
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:50
 * @Param: vid
 * @Return: Json { masterUrl, qualities, coverUrl, duration }
 */
func GetHLSPlayInfo(ctx *gin.Context) {
	vidStr := ctx.Query("vid")
	if vidStr == "" {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(600, "参数错误 - Parameter error", ""))
		return
	}

	vid, err := strconv.Atoi(vidStr)
	if err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(601, "vid无效 - Invalid vid", ""))
		return
	}

	// 检查视频状态
	status := VideoServices.GetVideoStatus(vid)
	if status != VideoModel.StatusCompleted {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(202, "视频处理中 - Video is processing", map[string]interface{}{
			"status": status,
		}))
		return
	}

	// 构建 HLS 播放信息
	hlsBaseDir := UploadUtils.GetFilePath("video.hlsFile")
	hlsDir := fmt.Sprintf("%s%d/", hlsBaseDir, vid)

	// 检查可用的分辨率
	qualities := []string{}
	for _, res := range []string{"1080p", "720p", "480p", "360p"} {
		// 这里简化处理，实际应该检查文件是否存在
		qualities = append(qualities, res)
	}

	rData := map[string]interface{}{
		"vid":       vid,
		"status":    status,
		"masterUrl": fmt.Sprintf("/file/hls/%d/master.m3u8", vid),
		"qualities": qualities,
		"coverUrl":  fmt.Sprintf("/file/cover/%d.png", vid),
		"hlsDir":    hlsDir,
	}

	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", rData))
}

/**
 * @Descripttion: 获取处理队列状态 - Get processing queue status
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:55
 * @Return: Json { pending }
 */
func GetQueueStatus(ctx *gin.Context) {
	pending := VideoWorker.GetQueueStatus()
	rData := map[string]interface{}{
		"pending": pending,
	}
	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", rData))
}
