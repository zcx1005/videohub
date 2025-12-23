/*
 * @Descripttion: 无效路由拦截器 - No Route Middlewares
 * @Author: Awaffer
 * @Date: 2025/10/02 下午 04:56
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/10/02 下午 04:56
 */
package NoRouteMiddleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"videohub/utils/JsonUtils"
)

func NoRouteHttp(ctx *gin.Context) {
	//返回信息 - Return Message
	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(400, "无效访问 - Invalid access", ""))
	return
}

func NoMethodHttp(ctx *gin.Context) {
	//返回信息 - Return Message
	ctx.JSON(http.StatusOK, JsonUtils.JsonResult(400, "不允许的方法 - Method Not Allowed", ""))
	return
}
