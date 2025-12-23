package main

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"os"
	"videohub/router"
	"videohub/utils/LogUtils"
)

func main() {
	//r := gin.Default()
	//r.GET("/ping", func(c *gin.Context) {
	//	c.JSON(200, gin.H{"message": "pong"})
	//})
	//r.Run() // 在 0.0.0.0:8080 启动服务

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
	port := config.GetString("http.port")

	//Gin服务启动 - Running Gin Service
	r := gin.Default()
	r.SetTrustedProxies(nil)
	r = router.Router(r)
	err = r.Run(":" + port)
	if err != nil {
		LogUtils.Logger("服务启动失败 - Service Start Fail ：" + err.Error())
	}

}
