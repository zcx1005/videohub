/*
 * @Descripttion: 分片上传服务层 - Chunk Upload Services
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:20
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/20 下午 05:20
 */
package ChunkServices

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"videohub/models/ChunkModel"
	"videohub/models/VideoModel"
	"videohub/utils/DataBaseUtils"
	"videohub/utils/LogUtils"
	"videohub/utils/UploadUtils"

	uuid "github.com/satori/go.uuid"
)

var db = DataBaseUtils.GoDB()

/**
 * @Descripttion: 初始化分片上传任务 - Initialize chunk upload task
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:25
 * @Param: uid (int) - 用户ID
 * @Param: req (ChunkInitRequest) - 初始化请求
 * @Return: uploadId (string), vid (int), error
 */
func InitChunkUpload(uid int, req ChunkModel.ChunkInitRequest) (string, int, error) {
	// 生成唯一的上传ID
	uploadId := uuid.NewV4().String()
	
	// 先创建视频记录（状态为上传中）
	videoData := VideoModel.Video{
		Uid:         uid,
		Detail:      req.Detail,
		Cid:         req.Cid,
		Status:      VideoModel.StatusUploading,
		Create_Time: time.Now(),
		Update_Time: time.Now(),
	}
	
	// 查找可复用的已删除视频ID
	delVid := findIsdeleteVideoVid()
	if delVid != 0 {
		videoData.Vid = delVid
		videoData.Isdelete = 0
		videoData.Watch = 0
		db.Table("videodata").Save(&videoData)
	} else {
		db.Table("videodata").Create(&videoData)
	}
	
	// 创建分片上传任务记录
	chunkUpload := ChunkModel.ChunkUpload{
		UploadId:       uploadId,
		Vid:            videoData.Vid,
		Uid:            uid,
		Filename:       req.Filename,
		FileSize:       req.FileSize,
		ChunkSize:      req.ChunkSize,
		ChunkCount:     req.ChunkCount,
		UploadedChunks: "",
		Status:         ChunkModel.ChunkStatusUploading,
		Create_Time:    time.Now(),
		Update_Time:    time.Now(),
	}
	
	if err := db.Table("chunk_uploads").Create(&chunkUpload).Error; err != nil {
		LogUtils.Logger("[ChunkServices] 创建分片上传任务失败: " + err.Error())
		return "", 0, err
	}
	
	// 创建分片存储目录
	chunkDir := getChunkDir(uploadId)
	if err := os.MkdirAll(chunkDir, 0755); err != nil {
		LogUtils.Logger("[ChunkServices] 创建分片目录失败: " + err.Error())
		return "", 0, err
	}
	
	LogUtils.Logger(fmt.Sprintf("[ChunkServices] 初始化分片上传: uploadId=%s, vid=%d, chunks=%d", uploadId, videoData.Vid, req.ChunkCount))
	
	return uploadId, videoData.Vid, nil
}

/**
 * @Descripttion: 保存单个分片 - Save single chunk
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:30
 * @Param: uploadId (string) - 上传任务ID
 * @Param: chunkIndex (int) - 分片索引
 * @Param: data (io.Reader) - 分片数据
 * @Return: error
 */
func SaveChunk(uploadId string, chunkIndex int, data io.Reader) error {
	// 获取分片目录
	chunkDir := getChunkDir(uploadId)
	chunkPath := filepath.Join(chunkDir, fmt.Sprintf("chunk_%d", chunkIndex))
	
	// 创建分片文件
	file, err := os.Create(chunkPath)
	if err != nil {
		LogUtils.Logger(fmt.Sprintf("[ChunkServices] 创建分片文件失败: %s", err.Error()))
		return err
	}
	defer file.Close()
	
	// 写入数据
	_, err = io.Copy(file, data)
	if err != nil {
		LogUtils.Logger(fmt.Sprintf("[ChunkServices] 写入分片数据失败: %s", err.Error()))
		return err
	}
	
	// 更新已上传分片记录
	err = updateUploadedChunks(uploadId, chunkIndex)
	if err != nil {
		return err
	}
	
	LogUtils.Logger(fmt.Sprintf("[ChunkServices] 分片保存成功: uploadId=%s, chunk=%d", uploadId, chunkIndex))
	return nil
}

/**
 * @Descripttion: 更新已上传分片记录 - Update uploaded chunks record
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:35
 */
func updateUploadedChunks(uploadId string, chunkIndex int) error {
	var chunkUpload ChunkModel.ChunkUpload
	if err := db.Table("chunk_uploads").Where("upload_id = ?", uploadId).First(&chunkUpload).Error; err != nil {
		return err
	}
	
	// 解析已上传的分片列表
	var chunks []int
	if chunkUpload.UploadedChunks != "" {
		for _, s := range strings.Split(chunkUpload.UploadedChunks, ",") {
			if idx, err := strconv.Atoi(s); err == nil {
				chunks = append(chunks, idx)
			}
		}
	}
	
	// 检查是否已存在
	for _, c := range chunks {
		if c == chunkIndex {
			return nil // 已存在，跳过
		}
	}
	
	// 添加新分片
	chunks = append(chunks, chunkIndex)
	sort.Ints(chunks)
	
	// 转换为字符串
	var strChunks []string
	for _, c := range chunks {
		strChunks = append(strChunks, strconv.Itoa(c))
	}
	
	// 更新数据库
	return db.Table("chunk_uploads").Where("upload_id = ?", uploadId).Updates(map[string]interface{}{
		"uploaded_chunks": strings.Join(strChunks, ","),
		"update_time":     time.Now(),
	}).Error
}

/**
 * @Descripttion: 获取上传进度 - Get upload progress
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:40
 * @Param: uploadId (string)
 * @Return: ChunkProgressResponse, error
 */
func GetUploadProgress(uploadId string) (*ChunkModel.ChunkProgressResponse, error) {
	var chunkUpload ChunkModel.ChunkUpload
	if err := db.Table("chunk_uploads").Where("upload_id = ?", uploadId).First(&chunkUpload).Error; err != nil {
		return nil, err
	}
	
	// 解析已上传的分片列表
	var chunks []int
	if chunkUpload.UploadedChunks != "" {
		for _, s := range strings.Split(chunkUpload.UploadedChunks, ",") {
			if idx, err := strconv.Atoi(s); err == nil {
				chunks = append(chunks, idx)
			}
		}
	}
	
	return &ChunkModel.ChunkProgressResponse{
		UploadId:       uploadId,
		ChunkCount:     chunkUpload.ChunkCount,
		UploadedCount:  len(chunks),
		UploadedChunks: chunks,
		Status:         chunkUpload.Status,
	}, nil
}

/**
 * @Descripttion: 合并分片 - Merge chunks
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:45
 * @Param: uploadId (string)
 * @Return: vid (int), filePath (string), error
 */
func MergeChunks(uploadId string) (int, string, error) {
	// 获取上传任务信息
	var chunkUpload ChunkModel.ChunkUpload
	if err := db.Table("chunk_uploads").Where("upload_id = ?", uploadId).First(&chunkUpload).Error; err != nil {
		return 0, "", err
	}
	
	// 检查是否所有分片都已上传
	var chunks []int
	if chunkUpload.UploadedChunks != "" {
		for _, s := range strings.Split(chunkUpload.UploadedChunks, ",") {
			if idx, err := strconv.Atoi(s); err == nil {
				chunks = append(chunks, idx)
			}
		}
	}
	
	if len(chunks) != chunkUpload.ChunkCount {
		return 0, "", fmt.Errorf("分片不完整: 已上传 %d/%d", len(chunks), chunkUpload.ChunkCount)
	}
	
	// 更新状态为合并中
	db.Table("chunk_uploads").Where("upload_id = ?", uploadId).Update("status", ChunkModel.ChunkStatusMerging)
	
	// 获取输出路径
	savePath := UploadUtils.GetFilePath("video.saveFile")
	outputPath := filepath.Join(savePath, fmt.Sprintf("%d.mp4", chunkUpload.Vid))
	
	// 创建输出文件
	outputFile, err := os.Create(outputPath)
	if err != nil {
		db.Table("chunk_uploads").Where("upload_id = ?", uploadId).Update("status", ChunkModel.ChunkStatusFailed)
		return 0, "", err
	}
	defer outputFile.Close()
	
	// 按顺序合并分片
	chunkDir := getChunkDir(uploadId)
	sort.Ints(chunks)
	
	for _, idx := range chunks {
		chunkPath := filepath.Join(chunkDir, fmt.Sprintf("chunk_%d", idx))
		chunkFile, err := os.Open(chunkPath)
		if err != nil {
			db.Table("chunk_uploads").Where("upload_id = ?", uploadId).Update("status", ChunkModel.ChunkStatusFailed)
			return 0, "", err
		}
		
		_, err = io.Copy(outputFile, chunkFile)
		chunkFile.Close()
		
		if err != nil {
			db.Table("chunk_uploads").Where("upload_id = ?", uploadId).Update("status", ChunkModel.ChunkStatusFailed)
			return 0, "", err
		}
	}
	
	// 更新状态为完成
	db.Table("chunk_uploads").Where("upload_id = ?", uploadId).Update("status", ChunkModel.ChunkStatusCompleted)
	
	// 清理分片文件
	go cleanupChunks(chunkDir)
	
	LogUtils.Logger(fmt.Sprintf("[ChunkServices] 分片合并完成: uploadId=%s, vid=%d, path=%s", uploadId, chunkUpload.Vid, outputPath))
	
	return chunkUpload.Vid, outputPath, nil
}

/**
 * @Descripttion: 获取分片存储目录 - Get chunk storage directory
 */
func getChunkDir(uploadId string) string {
	basePath := UploadUtils.GetFilePath("video.chunkFile")
	return filepath.Join(basePath, uploadId)
}

/**
 * @Descripttion: 清理分片文件 - Cleanup chunk files
 */
func cleanupChunks(chunkDir string) {
	if err := os.RemoveAll(chunkDir); err != nil {
		LogUtils.Logger("[ChunkServices] 清理分片目录失败: " + err.Error())
	} else {
		LogUtils.Logger("[ChunkServices] 清理分片目录成功: " + chunkDir)
	}
}

/**
 * @Descripttion: 查询已经软删除的视频VID - Query Isdeleted Video VID
 */
func findIsdeleteVideoVid() int {
	videoData := VideoModel.Video{}
	db.Table("videodata").Where("isdelete = ?", 1).First(&videoData)
	return videoData.Vid
}

/**
 * @Descripttion: 根据上传ID获取视频ID - Get vid by uploadId
 */
func GetVidByUploadId(uploadId string) (int, error) {
	var chunkUpload ChunkModel.ChunkUpload
	if err := db.Table("chunk_uploads").Where("upload_id = ?", uploadId).First(&chunkUpload).Error; err != nil {
		return 0, err
	}
	return chunkUpload.Vid, nil
}
