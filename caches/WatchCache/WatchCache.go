/*
 * @Descripttion: 播放量防刷缓存 - Watch Anti-Brush Cache
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 02:00
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/20 下午 02:00
 */
package WatchCache

import (
	"context"
	"fmt"
	"time"
	"videohub/utils/LogUtils"
	"videohub/utils/RedisUtils"
)

var conn = RedisUtils.RedisClient
var ctx = context.Background()

/**
 * @Descripttion: 检查用户是否可以增加播放量（同一用户同一视频5分钟内只计一次）
 *                Check if user can increase watch count (same user same video only counts once in 5 minutes)
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 02:05
 * @Param: uid (int)
 * @Param: vid (int)
 * @Return: canWatch (bool) - true表示可以计数，false表示已在冷却中
 */
func CheckWatchLimit(uid int, vid int) bool {
	key := fmt.Sprintf("watch:limit:%d:%d", uid, vid)
	// 使用 SetNX 原子操作：如果key不存在则设置成功返回true，存在则返回false
	result, err := conn.SetNX(ctx, key, 1, 5*time.Minute).Result()
	if err != nil {
		LogUtils.Logger("[Redis操作] 检查播放量限制时异常：" + err.Error())
		return false
	}
	return result
}
