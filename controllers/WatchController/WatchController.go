/*
 * @Descripttion: 视频观看控制层 - Watch Controller
 * @Author: Awaffer
 * @Date: 2025/06/10 下午 02:37
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/07/20 下午 02:10
 */
package WatchController

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"videohub/caches/VideoCache"
	"videohub/caches/WatchCache"
	"videohub/models/WatchModel"
	"videohub/services/WatchServices"
	"videohub/utils/JsonUtils"
)

/**
 * @Descripttion: 查询视频详细信息 - Query video details
 * @Author: Awaffer
 * @Date: 2025/06/10 下午 02:55
 * @Param: vid (int)
 * @Return: Json
 */
func GetVideoDetail(ctx *gin.Context) {
	requestBody := WatchModel.WatchRequest{}
	err := ctx.BindJSON(&requestBody)
	if err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(600, "参数错误 - Parameter error", ""))
		return
	}
	vid := requestBody.Vid
	uid := ctx.MustGet("uid").(int)
	videoData := WatchServices.GetVideoDetail(vid)
	reId := WatchServices.IsRelation(uid, vid)
	rData := map[string]interface{}{"list": videoData, "reId": reId}
	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", rData))
}

/**
 * @Descripttion: 增加视频流量（带防刷机制）- Increase video traffic (with anti-brush)
 *                同一用户对同一视频，5分钟内只计一次播放量
 * @Author: Awaffer
 * @Date: 2025/07/20 下午 02:10
 * @Param: vid (int)
 * @Return: Json
 */
func PlusVideoWatch(ctx *gin.Context) {
	requestBody := WatchModel.WatchRequest{}
	err := ctx.BindJSON(&requestBody)
	if err != nil {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(600, "参数错误 - Parameter error", ""))
		return
	}
	vid := requestBody.Vid
	uid := ctx.MustGet("uid").(int)

	// 防刷检查：同一用户同一视频5分钟内只计一次
	if !WatchCache.CheckWatchLimit(uid, vid) {
		// 已在冷却期内，不增加播放量，但仍返回成功（前端无感知）
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", ""))
		return
	}

	result := WatchServices.PlusVideoWatch(vid)
	if result != 1 {
		ctx.JSON(http.StatusOK, JsonUtils.JsonResult(201, "增加视频流量时产生了异常 - Exception occurred while increasing video traffic", ""))
		return
	}
	VideoCache.VideoDeleteCaches()
	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(200, "200", ""))
}
