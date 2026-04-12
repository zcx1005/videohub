/*
 * @Descripttion: Router Manager
 * @Author: Awaffer
 * @Date: 2025-09-20 18:50:21
 * @LastEditors: Awaffer
 * @LastEditTime: 2025-07-20 下午 07:00
 */
package router

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"os"
	"videohub/controllers/AdminController"
	"videohub/controllers/ChunkController"
	"videohub/controllers/ClassController"
	"videohub/controllers/PhotoController"
	"videohub/controllers/RelationController"
	"videohub/controllers/UserController"
	"videohub/controllers/VideoController"
	"videohub/controllers/WatchController"
	"videohub/middlewares/CorsMiddleware"
	"videohub/middlewares/JwtMiddleware"
	"videohub/middlewares/NoRouteMiddleware"
	"videohub/services/VideoServices"
	"videohub/services/VideoWorker"
	"videohub/utils/LogUtils"
	"videohub/utils/UploadUtils"
)

/**
 * @Descripttion: 路由管理 - Router Manager
 * @Author: Awaffer
 * @Date: 2025/09/23 下午 03:59
 * @Param: router(gin.Engine)
 * @Return: router
 */
func Router(router *gin.Engine) *gin.Engine {
	//读取配置文件 - Read The Configuration File
	path, err := os.Getwd()
	if err != nil {
		LogUtils.Logger(err.Error())
	}
	config := viper.New()
	config.AddConfigPath(path + "/configs")
	config.SetConfigName("config")
	config.SetConfigType("yaml")

	//尝试进行配置读取 - Try Reading Configuration
	if err := config.ReadInConfig(); err != nil {
		LogUtils.Logger(err.Error())
	}

	router.NoRoute(NoRouteMiddleware.NoRouteHttp)   //设置网页错误返回信息
	router.NoMethod(NoRouteMiddleware.NoMethodHttp) //设置网页错误返回信息

	maxSize := config.GetInt("files.maxSize")

	router.MaxMultipartMemory = int64(maxSize << 20)

	router.Use(CorsMiddleware.Cors())

	// 初始化视频处理 Worker
	VideoWorker.InitWorkerPool(VideoServices.UpdateVideoStatus)

	// 用户路由 - User Router
	routerList1 := router.Group("/user")
	{
		routerList1.POST("/login", UserController.UserLogin)       // 用户登录控制器
		routerList1.POST("/register", UserController.UserRegister) // 用户注册控制器
		//routerList1.POST("/login/admin", AdminController.AdminLogin) // 管理员用户登录控制器
	}

	// 用户信息路由 - User Information Route
	routerList2 := router.Group("/userinfo").Use(JwtMiddleware.JwtMiddleware()) // JWT中间件
	{
		routerList2.POST("/update/password", UserController.UserUpdatePassword) // 用户修改密码控制器
		routerList2.POST("/upload/avatar", UserController.UploadAvatar)         // 用户上传头像控制器
	}

	// 视频分类路由 - Video Class Route
	routerList3 := router.Group("/class").Use(JwtMiddleware.JwtMiddleware())
	{
		routerList3.POST("/list", ClassController.GetClassList) //视频控制器 - Video Controller
	}

	// 视频路由 - Video Route
	routerList4 := router.Group("/video").Use(JwtMiddleware.JwtMiddleware())
	{
		routerList4.POST("/list", VideoController.GetVideoList)                //总视频控制器 - Center Video Controller
		routerList4.POST("/class/list", VideoController.GetVideoClassList)     //视频类型控制器 - Video Class Controller
		routerList4.POST("/search/list", VideoController.SearchVideoClassList) //视频搜索控制器 - Video Search Controller
		routerList4.POST("/upload", VideoController.UploadVideo_StreamFile)    //视频上传 - Video Upload (旧版整体上传)
	}

	// 分片上传路由 - Chunk Upload Route
	routerList4_chunk := router.Group("/chunk").Use(JwtMiddleware.JwtMiddleware())
	{
		routerList4_chunk.POST("/init", ChunkController.InitChunkUpload)       // 初始化分片上传
		routerList4_chunk.POST("/upload", ChunkController.UploadChunk)         // 上传单个分片
		routerList4_chunk.POST("/progress", ChunkController.GetUploadProgress) // 获取上传进度
		routerList4_chunk.POST("/merge", ChunkController.MergeChunks)          // 合并分片并开始处理
		routerList4_chunk.GET("/status", ChunkController.GetVideoStatus)       // 获取视频处理状态
		routerList4_chunk.GET("/hls", ChunkController.GetHLSPlayInfo)          // 获取 HLS 播放信息
		routerList4_chunk.GET("/queue", ChunkController.GetQueueStatus)        // 获取处理队列状态
	}

	// 用户收藏路由 - Relation Route
	routerList5 := router.Group("/relation").Use(JwtMiddleware.JwtMiddleware()) // JWT中间件 - JWT Middleware
	{
		routerList5.POST("/list", RelationController.GetRelationList)                //总收藏控制器 - Center Relation Controller
		routerList5.POST("/class/list", RelationController.FindRelationClassList)    //搜藏类型控制器 - Relation Class Controller
		routerList5.POST("/search/list", RelationController.SearchRelationClassList) //收藏搜索控制器 - Relation Search Controller
		routerList5.POST("/add", RelationController.RelationVideo)                   //添加用户收藏 - Add User Relation
		routerList5.POST("/delete", RelationController.RemoveRelation)               //取消用户收藏 - Delete User Relation
		routerList5.POST("/is", RelationController.IsRelation)                       //检查用户是否已经收藏 - Check User Is Already Relation
	}

	// 视频观看路由 - Watch Route
	routerList6 := router.Group("/watch").Use(JwtMiddleware.JwtMiddleware())
	{
		routerList6.POST("/find", WatchController.GetVideoDetail) // 获取视频详情 - Get Video Detail
		routerList6.POST("/plus", WatchController.PlusVideoWatch) // 增加播放量 - Plus Video Watch Count
	}

	// 文件映射
	routerList7 := router.Group("/file")
	{
		routerList7.Static("/avatar", UploadUtils.GetFilePath("user.userAvatar")) //映射头像文件夹 - Map avatar folder
		routerList7.Static("/video", UploadUtils.GetFilePath("video.saveFile"))   //映射视频文件夹 - Map video folder
		routerList7.Static("/cover", UploadUtils.GetFilePath("video.coverFile"))  //映射视频封面文件夹 - Map video cover folder
		routerList7.Static("/photo", UploadUtils.GetFilePath("photo.file"))       //映射图片文件夹 - Map photo folder
		routerList7.Static("/hls", UploadUtils.GetFilePath("video.hlsFile"))      //映射HLS文件夹 - Map HLS folder
	}

	// 后台路由
	routerList8 := router.Group("/admin").Use(JwtMiddleware.JwtMiddleware())
	{
		routerList8.POST("/edit/video/information", AdminController.EditVideoInformation)           //修改视频信息 - Update video information
		routerList8.POST("/edit/group/video/information", AdminController.BatchVideoCidInformation) //批量修改视频信息 - Batch update video information
		routerList8.POST("/delete/video/information", AdminController.DeleteVideoInformation)       //删除视频信息 - Delete video information
		routerList8.POST("/delete/group/video/information", AdminController.DeleteVideoGroup)       //批量删除视频信息 - Batch delete video information

		routerList8.POST("/edit/user/information", AdminController.EditUserInformation)         //修改用户信息 - Update user information
		routerList8.POST("/delete/group/user/information", AdminController.DeleteUserGroup)     //批量删除用户信息 - Batch delete user information
		routerList8.POST("/delete/user/information", AdminController.DeleteUserInformation)     //删除用户信息 - Delete user information
		routerList8.POST("/authority/user/isadmin", AdminController.AuthorityUserIsadmin)       //修改用户管理权限 - Update user Isadmin
		routerList8.POST("/authority/user/isuploader", AdminController.AuthorityUserIsuploader) //修改用户上传权限 - Update user Isuploader
		routerList8.POST("/upload/user/avatar", AdminController.UploadAvatar)                   //修改用户头像 - Update user avatar

		routerList8.POST("/edit/class/information", AdminController.EditClassInformation)     //修改视频分类信息 - Delete video class information
		routerList8.POST("/delete/class/information", AdminController.DeleteClassInformation) //删除视频分类信息 - Delete video class information
		routerList8.POST("/delete/group/class/information", AdminController.DeleteClassGroup) //批量删除分类信息 - Batch delete class information

		routerList8.POST("/delete/group/photo/information", AdminController.DeletePhotoGroup) //批量删除图片信息 - Batch delete photo information
		routerList8.POST("/delete/photo/information", AdminController.DeletePhotoInformation) //删除图片信息 - Delete photo information

		//数据类操作
		routerList8.POST("/search/video/list", AdminController.GetVideoList)            //获取后台视频信息 - Get admin video information
		routerList8.POST("/search/video/nocid/list", AdminController.GetNoCidVideoList) //搜索未分类的视频 - Seach no cid video data
		routerList8.POST("/search/class/list", AdminController.GetClassList)            //获取后台分类信息 - Get admin class information
		routerList8.POST("/search/user/list", AdminController.GetUserList)              //获取后台用户信息 - Get admin user information

		//服务器信息操作
		routerList8.POST("/get/strong", AdminController.GetDiskStrong)              //获取后台存储空间信息 - Get back-end strong information
		routerList8.POST("/get/recode", AdminController.GetReCodeStatus)            //获取后台二次编码信息 - Get back-end recode information
		routerList8.POST("/change/recode", AdminController.ChangeReCodeStatus)      //修改后台二次编码信息 - Change back-end recode information
		routerList8.POST("/get/temp/file/list", AdminController.GetTempFileList)    //获取后台临时文件列表 - Get back-end temp file list
		routerList8.POST("/get/waste/file/list", AdminController.GetWasteFileList)  //获取后台回收站文件列表 - Get back-end recycle bin file list
		routerList8.POST("/upload/file", AdminController.UploadFileStream)          //后台临时文件列上传 - Back-end upload temp file
		routerList8.POST("/delete/temp/file", AdminController.DeleteTempFile)       //删除临时文件的文件到回收站 - Delete temp file to recycle bin
		routerList8.POST("/delete/waste/file", AdminController.DeleteWasteFile)     //删除回收站文件 - Delete recycle bin file
		routerList8.POST("/recovery/waste/file", AdminController.RecoveryWasteFile) //恢复回收站文件 - Recovery recycle bin file
		routerList8.POST("/save/video", AdminController.SaveVideoToLocal)           //后台存储视频 - Back-end save video
		routerList8.POST("/save/photo", AdminController.SavePhotoToLocal)           //后台存储图片 - Back-end save photo
		routerList8.POST("/created/class", AdminController.CreatedClassInformarion) //创建新视频分类 - Created new video class
		routerList8.POST("/clean/login/logs", AdminController.CleanLoginLogs)       //清空后台登录日志 - Clean back-end login logs
		routerList8.POST("/get/login/logs", AdminController.GetLoginLogs)           //获取管理员登录日志 - Get admin user login logs
	}

	// JWT中间件
	routerList9 := router.Group("/photo").Use(JwtMiddleware.JwtMiddleware())
	{
		routerList9.POST("/list", PhotoController.GetPhotoList) //获取图片集 - Get Photo List
	}
	return router
}
