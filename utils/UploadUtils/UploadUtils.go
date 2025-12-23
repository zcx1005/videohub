/*
 * @Descripttion: Router Manager
 * @Author: Awaffer
 * @Date: 2025/10/01 下午 11:52
 * @LastEditors: Awaffer
 * @LastEditTime: 2025/10/01 下午 11:52
 */
package UploadUtils

import (
	"github.com/spf13/viper"
	"os"
	"videohub/utils/LogUtils"
)

/**
 * @Descripttion: 获取配置文件 - Get Configuration Path
 * @Author: Awaffer
 * @Date: 2025/10/01 下午 11:55
 * @Param: where (string)
 * @Return: Path (string)
 */
func GetFilePath(where string) string {
	// 读取配置文件
	path, err := os.Getwd()
	if err != nil {
		LogUtils.Logger(err.Error())
	}
	config := viper.New()
	config.AddConfigPath(path + "/configs")
	config.SetConfigName("config")
	config.SetConfigType("yaml")

	// 配置获取
	if err := config.ReadInConfig(); err != nil {
		LogUtils.Logger(err.Error())
	}

	filePath := config.GetString("files." + where)
	return filePath
}
