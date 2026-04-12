/*
 * @Descripttion: 视频处理 Worker - Video Process Worker
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:50
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/20 下午 04:50
 */
package VideoWorker

import (
	"fmt"
	"strconv"
	"sync"
	"videohub/models/VideoModel"
	"videohub/utils/FFmpegUtils"
	"videohub/utils/LogUtils"
	"videohub/utils/UploadUtils"
)

// 视频处理任务
type ProcessTask struct {
	Vid        int    // 视频ID
	SourcePath string // 原始视频路径
}

// Worker 配置
var (
	taskQueue    chan ProcessTask // 任务队列
	workerCount  = 2              // 并发 worker 数量
	queueSize    = 100            // 队列大小
	once         sync.Once
	statusUpdate func(vid int, status int, resolution string) // 状态更新回调
)

/**
 * @Descripttion: 初始化 Worker 池 - Initialize Worker Pool
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 04:55
 * @Param: updateFunc - 状态更新回调函数
 */
func InitWorkerPool(updateFunc func(vid int, status int, resolution string)) {
	once.Do(func() {
		taskQueue = make(chan ProcessTask, queueSize)
		statusUpdate = updateFunc
		
		// 启动 worker goroutines
		for i := 0; i < workerCount; i++ {
			go worker(i)
		}
		
		LogUtils.Logger(fmt.Sprintf("[VideoWorker] 启动 %d 个视频处理 Worker", workerCount))
	})
}

/**
 * @Descripttion: Worker 主循环 - Worker main loop
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:00
 * @Param: id - worker ID
 */
func worker(id int) {
	for task := range taskQueue {
		LogUtils.Logger(fmt.Sprintf("[VideoWorker-%d] 开始处理视频 vid=%d", id, task.Vid))
		processVideo(task)
	}
}

/**
 * @Descripttion: 提交视频处理任务 - Submit video process task
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:05
 * @Param: task - 处理任务
 * @Return: bool - 是否成功提交
 */
func SubmitTask(task ProcessTask) bool {
	select {
	case taskQueue <- task:
		LogUtils.Logger(fmt.Sprintf("[VideoWorker] 任务已提交: vid=%d", task.Vid))
		return true
	default:
		LogUtils.Logger(fmt.Sprintf("[VideoWorker] 任务队列已满，拒绝任务: vid=%d", task.Vid))
		return false
	}
}

/**
 * @Descripttion: 处理单个视频 - Process single video
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:10
 * @Param: task - 处理任务
 */
func processVideo(task ProcessTask) {
	vid := task.Vid
	sourcePath := task.SourcePath
	
	// 更新状态为处理中
	if statusUpdate != nil {
		statusUpdate(vid, VideoModel.StatusProcessing, "")
	}
	
	// 获取 HLS 输出目录
	hlsBaseDir := UploadUtils.GetFilePath("video.hlsFile")
	outputDir := hlsBaseDir + strconv.Itoa(vid) + "/"
	
	// 获取封面输出路径
	coverPath := UploadUtils.GetFilePath("video.coverFile")
	
	// 1. 截取封面
	LogUtils.Logger(fmt.Sprintf("[VideoWorker] 截取封面: vid=%d", vid))
	FFmpegUtils.GetVideoCover(sourcePath, coverPath+strconv.Itoa(vid))
	
	// 2. 获取原始分辨率
	width, height, err := FFmpegUtils.GetVideoResolution(sourcePath)
	resolution := ""
	if err == nil {
		resolution = fmt.Sprintf("%dx%d", width, height)
	}
	
	// 3. 执行完整的视频处理流程（多分辨率转码 + HLS 切片）
	LogUtils.Logger(fmt.Sprintf("[VideoWorker] 开始转码和 HLS 切片: vid=%d", vid))
	availableRes, err := FFmpegUtils.ProcessVideoFull(sourcePath, outputDir)
	
	if err != nil {
		LogUtils.Logger(fmt.Sprintf("[VideoWorker] 视频处理失败: vid=%d, error=%s", vid, err.Error()))
		if statusUpdate != nil {
			statusUpdate(vid, VideoModel.StatusFailed, resolution)
		}
		return
	}
	
	LogUtils.Logger(fmt.Sprintf("[VideoWorker] 视频处理完成: vid=%d, 可用分辨率=%v", vid, availableRes))
	
	// 更新状态为完成
	if statusUpdate != nil {
		statusUpdate(vid, VideoModel.StatusCompleted, resolution)
	}
}

/**
 * @Descripttion: 获取队列状态 - Get queue status
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:15
 * @Return: pending (int) - 待处理任务数
 */
func GetQueueStatus() int {
	if taskQueue == nil {
		return 0
	}
	return len(taskQueue)
}
