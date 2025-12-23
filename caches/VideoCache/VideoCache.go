/*
 * @Descripttion: 视频缓存区 - Video Cache Area
 * @Author: Awaffer
 * @Date: 2025/05/29 下午 05:04
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/05/29 下午 05:04
 */
package VideoCache

import (
	"context"
	"encoding/json"
	"github.com/go-redis/redis/v8"
	"strconv"
	"time"
	"videohub/models/VideoModel"
	"videohub/utils/LogUtils"
	"videohub/utils/RedisUtils"
)

var conn = RedisUtils.RedisClient
var ctx = context.Background()

/**
 * @Descripttion: 视频数据存入Redis - Video Data Save Redis
 * @Author: Awaffer
 * @Date: 2025/05/29 下午 08:48
 * @Param: VideoModel Video
 */
func VideoWriteListCache(videoData []VideoModel.VideoRe) {
	for k, v := range videoData {
		// 把go的对象转化为json字节数组
		jsonTemp, err := json.Marshal(videoData[k])
		if err != nil {
			LogUtils.Logger("[Redis操作]Json序列化失败")
		}
		conn.ZAdd(ctx, "videodata", &redis.Z{
			Score:  float64(v.Vid),
			Member: jsonTemp,
		})
	}
	// 取消key的过期时间，让其永久存在，让 Redis 中的视频列表缓存不会过期。
	conn.Persist(ctx, "videodata")
}

/**
 * @Descripttion: Redis读取视频数据 - Read Video Data From Rredis
 * @Author: Awaffer
 * @Date: 2025/05/29 下午 08:48
 * @Param: page (int)
 * @Param: size (int)
 * @Return: VideoModel VideoRe
 */
//func VideoGetListCache(page int, size int) []VideoModel.VideoRe {
//	startId := (page * size) - size
//	endId := page * size
//	count := VideoGetCount() + 1000
//
//	res2, err := conn.ZRangeByScore(ctx, "videodata", &redis.ZRangeBy{
//		Min: strconv.Itoa((count - endId)),
//		Max: strconv.Itoa((count - startId - 1)),
//	}).Result()
//	if err != nil {
//		LogUtils.Logger("[Redis操作] 获取视频数据时出现异常：" + err.Error())
//	}
//	var tempVideo []VideoModel.VideoRe
//	countArray := len(res2) - 1
//	// 倒序循环
//	for i := countArray; i >= 0; i-- {
//		v := res2[i]
//		tempdata := VideoModel.VideoRe{}
//		errd := json.Unmarshal([]byte(v), &tempdata)
//		if errd != nil {
//			LogUtils.Logger("[Redis操作] 获取视频数据时出现异常：" + err.Error())
//		}
//		tempVideo = append(tempVideo, tempdata)
//	}
//	return tempVideo
//}
func VideoGetListCache(page int, size int) []VideoModel.VideoRe {
	start := (page - 1) * size
	end := start + size - 1

	// 倒序按分数取（最新的视频在前面）
	res2, err := conn.ZRevRange(ctx, "videodata", int64(start), int64(end)).Result()
	if err != nil {
		LogUtils.Logger("[Redis操作] 获取视频数据时异常：" + err.Error())
	}

	var tempVideo []VideoModel.VideoRe
	for _, v := range res2 {
		var tempdata VideoModel.VideoRe
		err := json.Unmarshal([]byte(v), &tempdata)
		if err != nil {
			LogUtils.Logger("[Redis操作] 反序列化失败：" + err.Error())
		}
		tempVideo = append(tempVideo, tempdata)
	}

	return tempVideo
}

/**
 * @Descripttion: 存入视频总数 - Save Video Count
 * @Author: Awaffer
 * @Date: 2025/06/05 下午 01:14
 * @Param: count (int)
 */
func VideoSaveCountList(count int) {
	err := conn.Set(ctx, "videocount", count, time.Hour*2).Err()
	if err != nil {
		LogUtils.Logger("[Redis报错] 在存储视频总数时出错：" + err.Error())
	}
	conn.Persist(ctx, "videocount")
}

/**
 * @Descripttion: 从Redis获取视频总数 - Total number of videos obtained from redis
 * @Author: Awaffer
 * @Date: 2025/06/07 下午 03:21
 */
func VideoGetCount() int {
	count, err := conn.Get(ctx, "videocount").Result()
	if err != nil {
		return 0
	}
	tCount, _ := strconv.Atoi(count)
	return tCount
}

/**
 * @Descripttion: 从已经存储的Redis视频数据获取集合总数 - Total number of collections obtained from stored redis video data
 * @Author: Awaffer
 * @Date: 2025/06/07 下午 03:21
 */
func GetRedisVideoListCount() int {
	count, err := conn.ZCard(ctx, "videodata").Result()
	if err != nil {
		return -1
	}
	return int(count)
}

/**
 * @Descripttion: 存入分类视频总数 - Save Class Video Count
 * @Author: Awaffer
 * @Date: 2025/06/05 下午 01:14
 * @Param: count (int)
 */
func VideoSaveClassCountList(cid int, count int) {
	err := conn.Set(ctx, "classcount"+strconv.Itoa(cid), count, time.Hour*2).Err()
	if err != nil {
		LogUtils.Logger("[Redis报错] 在存储视频总数时出错：" + err.Error())
	}

}

/**
 * @Descripttion: 从Redis获取类型视频总数 - Total number of Class videos obtained from redis
 * @Author: Awaffer
 * @Date: 2025/06/07 下午 03:21
 */
func VideoGetClassCount(cid int) int {
	count, err := conn.Get(ctx, "classcount"+strconv.Itoa(cid)).Result()
	if err != nil {
		return 0
	}
	tCount, _ := strconv.Atoi(count)
	return tCount
}

/**
 * @Descripttion: 删除视频缓存 - Delete video cache
 * @Author: Awaffer
 * @Date: 2025/07/05 下午 10:33
 */
func VideoDeleteCaches() {
	_, err := conn.Del(ctx, "videodata", "videocount").Result()
	if err != nil {
		LogUtils.Logger("[Redis操作]删除videodata,videocount时异常：" + err.Error())
	}
}
