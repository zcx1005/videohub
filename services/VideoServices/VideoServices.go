/*
 * @Descripttion: 视频服务层 - Video Services
 * @Author: Awaffer
 * @Date: 2025/05/29 下午 08:38
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/20 下午 05:50
 */
package VideoServices

import (
	"time"
	"videohub/models/VideoModel"
	"videohub/utils/DataBaseUtils"
	"videohub/utils/LogUtils"
	"videohub/utils/UploadUtils"
)

var db = DataBaseUtils.GoDB()

/**
 * @Descripttion: 数据库查找视频数据 - Sql Find Video Data
 * @Author:Awaffer
 * @Date: 2025/05/29 下午 08:46
 * @Param: size (int)
 * @Param: offset (int)
 * @Return: VideoModel Video
 */
func FindVideoList(size int, offset int) []VideoModel.VideoRe {
	var videoData []VideoModel.VideoRe
	// 返回所有未删除的视频（兼容旧版上传，不过滤 status）
	db.Select("videodata.vid, videodata.uid, videodata.detail, videodata.watch, videodata.vtime, videodata.create_time, videodata.status, userdata.username").Table("videodata").Joins("JOIN userdata ON videodata.uid = userdata.uid").Where("videodata.isdelete = ?", 0).Order("videodata.vid DESC").Limit(size).Offset(offset).Find(&videoData)
	return videoData
}

/**
 * @Descripttion: 查询视频数据总数 - Count Video List
 * @Author:Awaffer
 * @Date: 2025/06/05 下午 01:03
 * @Return: count (int)
 */
func GetCountVideoList() int {
	var count int64 //MySQL的count返回BIGINT，必须用int6接收，GORM的Count方法值接收*int64，业务层用int就足够。
	db.Select("vid").Table("videodata").Where("isdelete = ?", 0).Count(&count)
	return int(count)
}

/**
 * @Descripttion: 从数据中查找分类的视频数据 - Find classified video data from data
 * @Author:Awaffer
 * @Date: 2025/06/05 下午 06:28
 * @Param: cid (int)
 * @Param: size (int)
 * @Param: offset (int)
 * @Return: VideoModel VideoRe
 */
func FindVideoInClass(cid int, size int, offset int) []VideoModel.VideoRe {
	var videoData []VideoModel.VideoRe
	db.Select("videodata.vid,videodata.uid,videodata.detail,videodata.watch,videodata.vtime,videodata.create_time,videodata.status,userdata.username").Table("videodata").Joins("JOIN userdata ON videodata.uid = userdata.uid").Where("videodata.isdelete = ? AND videodata.cid = ? AND videodata.status = ?", 0, cid, VideoModel.StatusCompleted).Order("videodata.vid DESC").Limit(size).Offset(offset).Find(&videoData)
	return videoData
}

/**
 * @Descripttion: 查询相关类型视频数据总数 - Count Class Video List
 * @Author:Awaffer
 * @Date: 2025/06/05 下午 01:03
 * @Param: cid (int)
 * @Return: count (int)
 */
func GetCountVideoClassList(cid int) int {
	var count int64
	db.Select("vid").Table("videodata").Where("isdelete = ? and cid = ? AND status = ?", 0, cid, VideoModel.StatusCompleted).Count(&count)
	return int(count)
}

/**
 * @Descripttion: 搜索视频内容 - Search Video List
 * @Author:Awaffer
 * @Date: 2025/06/08 下午 03:58
 * @Param: cid (int)
 * @Param: key (string)
 * @Param: size (int)
 * @Param: offset (int)
 * @Return: VideoModel VideoRe
 */
func SearchVideoList_Class(cid int, key string, size int, offset int) ([]VideoModel.VideoRe, int) {
	var videoData []VideoModel.VideoRe
	var count int64
	if cid == 0 {
		db.Select("videodata.vid,videodata.uid,videodata.detail,videodata.watch,videodata.vtime,videodata.create_time,videodata.status,userdata.username").Table("videodata").Joins("JOIN userdata ON videodata.uid = userdata.uid").Where("videodata.isdelete = ? AND videodata.detail LIKE ? AND videodata.status = ?", 0, key+"%", VideoModel.StatusCompleted).Order("videodata.vid DESC").Limit(size).Offset(offset).Count(&count).Find(&videoData)
	} else {
		db.Select("videodata.vid,videodata.uid,videodata.detail,videodata.watch,videodata.vtime,videodata.create_time,videodata.status,userdata.username").Table("videodata").Joins("JOIN userdata ON videodata.uid = userdata.uid").Where("videodata.isdelete = ? AND videodata.cid = ? AND videodata.detail LIKE ? AND videodata.status = ?", 0, cid, "%"+key+"%", VideoModel.StatusCompleted).Order("videodata.vid DESC").Limit(size).Offset(offset).Count(&count).Find(&videoData)
	}
	return videoData, int(count)
}

/**
 * @Descripttion: 视频预上传存入数据库 - Video pre upload stored in database
 * @Author:Awaffer
 * @Date: 2025/06/15 下午 05:22
 * @Param: detail (string)
 * @Return: vid (int)
 */
func UploadVideo(uid int, detail string, cid int, vtime string) int {
	videoData := VideoModel.Video{}
	videoData.Uid = uid
	videoData.Detail = detail
	videoData.Cid = cid
	videoData.Vtime = vtime
	videoData.Status = VideoModel.StatusUploading // 初始状态为上传中
	videoData.Create_Time = time.Now()
	videoData.Update_Time = time.Now()
	delVid := FindIsdeleteVideoVid()
	if delVid != 0 {
		videoData.Vid = delVid
		videoData.Isdelete = 0
		videoData.Watch = 0
		db.Table("videodata").Save(&videoData)
	} else {
		db.Table("videodata").Create(&videoData)
	}
	// 返回视频vid
	return videoData.Vid
}

/**
 * @Descripttion: 查询已经软删除的视频VID - Query Isdeleted Video VID
 * @Author:Awaffer
 * @Date: 2025/06/15 下午 05:32
 * @Return: vid (int)
 */
func FindIsdeleteVideoVid() int {
	videoData := VideoModel.Video{}
	db.Table("videodata").Where("isdelete = ?", 1).Find(&videoData)
	return videoData.Vid
}

/**
 * @Descripttion: 更新视频处理状态 - Update video processing status
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 05:55
 * @Param: vid (int)
 * @Param: status (int)
 * @Param: resolution (string)
 */
func UpdateVideoStatus(vid int, status int, resolution string) {
	updates := map[string]interface{}{
		"status":      status,
		"update_time": time.Now(),
	}
	if resolution != "" {
		updates["resolution"] = resolution
	}
	
	if err := db.Table("videodata").Where("vid = ?", vid).Updates(updates).Error; err != nil {
		LogUtils.Logger("[VideoServices] 更新视频状态失败: " + err.Error())
	}
}

/**
 * @Descripttion: 更新视频时长 - Update video duration
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:00
 * @Param: vid (int)
 * @Param: vtime (string)
 */
func UpdateVideoTime(vid int, vtime string) {
	db.Table("videodata").Where("vid = ?", vid).Update("vtime", vtime)
}

/**
 * @Descripttion: 获取视频处理状态 - Get video processing status
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:05
 * @Param: vid (int)
 * @Return: status (int)
 */
func GetVideoStatus(vid int) int {
	var video VideoModel.Video
	db.Table("videodata").Select("status").Where("vid = ?", vid).First(&video)
	return video.Status
}

/**
 * @Descripttion: 获取 HLS 播放信息 - Get HLS play info
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:10
 * @Param: vid (int)
 * @Return: HLSPlayInfo
 */
func GetHLSPlayInfo(vid int) *VideoModel.HLSPlayInfo {
	var video VideoModel.VideoRe
	db.Table("videodata").Where("vid = ? AND isdelete = ?", vid, 0).First(&video)
	
	if video.Vid == 0 {
		return nil
	}
	
	// 构建 HLS 播放信息
	hlsBaseUrl := "/file/hls/" + string(rune(vid)) + "/"
	coverUrl := "/file/cover/" + string(rune(vid)) + ".png"
	
	// 检查可用的分辨率（实际应该检查文件系统）
	qualities := []string{"1080p", "720p", "480p", "360p"}
	
	return &VideoModel.HLSPlayInfo{
		Vid:       vid,
		Status:    video.Status,
		MasterUrl: hlsBaseUrl + "master.m3u8",
		Qualities: qualities,
		CoverUrl:  coverUrl,
		Duration:  video.Vtime,
	}
}

/**
 * @Descripttion: 获取视频文件路径 - Get video file path
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 06:15
 * @Param: vid (int)
 * @Return: path (string)
 */
func GetVideoFilePath(vid int) string {
	savePath := UploadUtils.GetFilePath("video.saveFile")
	return savePath + string(rune(vid)) + ".mp4"
}
